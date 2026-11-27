//! Inventory names and file types only. Never open a regular file.
use super::{Inventory, ResourceCounts, ReviewFact};
use crate::game_import::{ComponentKey, Exclusion, GameCategory};
use rustix::{
    fd::OwnedFd,
    fs::{AtFlags, CWD, Dir, FileType, Mode, OFlags, openat, statat},
    io::Errno,
};
use std::{
    collections::BTreeSet,
    ffi::OsStr,
    os::unix::ffi::OsStrExt as _,
    path::{Component, Path},
};

const MAX_ENTRIES: usize = 16_384;
const MAX_DEPTH: usize = 16;
const FLAGS: OFlags = OFlags::RDONLY
    .union(OFlags::DIRECTORY)
    .union(OFlags::NOFOLLOW)
    .union(OFlags::CLOEXEC);

fn source_root(path: &Path) -> rustix::io::Result<OwnedFd> {
    let mut components = path.components();
    if components.next() != Some(Component::RootDir) {
        return Err(Errno::INVAL);
    }
    let mut dir = openat(CWD, "/", FLAGS, Mode::empty())?;
    for part in components {
        let Component::Normal(name) = part else {
            return Err(Errno::INVAL);
        };
        dir = openat(&dir, name, FLAGS, Mode::empty())?;
    }
    Ok(dir)
}

pub(super) fn scan(path: &Path) -> Option<Inventory> {
    let root = source_root(path).ok()?;
    let mut remaining = MAX_ENTRIES;
    let mut count = |category: GameCategory| -> Option<usize> {
        match openat(&root, category.name(), FLAGS, Mode::empty()) {
            Ok(fd) => files(fd, &mut remaining, 1).ok(),
            Err(Errno::NOENT) => Some(0),
            Err(_) => None,
        }
    };
    let mods = match count(GameCategory::Mods) {
        Some(0) => ReviewFact::Known(0),
        Some(_) | None => ReviewFact::Unknown,
    };
    let resources = (|| {
        Some(ResourceCounts {
            configs: count(GameCategory::Configs)?,
            resource_packs: count(GameCategory::ResourcePacks)?,
            shader_packs: count(GameCategory::ShaderPacks)?,
            saves: count(GameCategory::Saves)?,
        })
    })()
    .map_or(ReviewFact::Unknown, ReviewFact::Known);
    Some((mods, resources))
}

fn files(fd: OwnedFd, remaining: &mut usize, depth: usize) -> rustix::io::Result<usize> {
    let mut entries = Dir::new(fd)?;
    let mut seen = BTreeSet::new();
    let mut total = 0;
    while let Some(entry) = entries.read() {
        let entry = entry?;
        let name = OsStr::from_bytes(entry.file_name().to_bytes());
        if name == "." || name == ".." {
            continue;
        }
        *remaining = remaining.checked_sub(1).ok_or(Errno::TOOBIG)?;
        let text = name.to_str().ok_or(Errno::ILSEQ)?;
        // Apply both exclusions before stat/open, including credential subtrees
        // nested inside an otherwise permitted category.
        let key = ComponentKey::new(text);
        if Exclusion::Inventory.excludes(&key) {
            continue;
        }
        if !seen.insert(key) {
            return Err(Errno::INVAL);
        }
        let parent = entries.fd()?;
        let stat = statat(parent, name, AtFlags::SYMLINK_NOFOLLOW)?;
        match FileType::from_raw_mode(stat.st_mode) {
            FileType::RegularFile => total += 1,
            FileType::Directory if depth < MAX_DEPTH => {
                let child = openat(parent, name, FLAGS, Mode::empty())?;
                total += files(child, remaining, depth + 1)?;
            }
            // No count can be proved for a linked, special or over-depth entry.
            _ => return Err(Errno::INVAL),
        }
    }
    Ok(total)
}
