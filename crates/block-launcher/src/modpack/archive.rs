use std::{
    fs::{self, File},
    io::{Read, Seek, SeekFrom, Write as _},
    path::Path,
};

use anyhow::{Context as _, ensure};
use tokio_util::sync::CancellationToken;
use zip::ZipArchive;

use super::{
    PackContent, PackFormat, PackInspection, TargetEvidence, curseforge, mrpack, plain, prism,
    review::ImportReview,
};

mod intake;
mod overlay_review;
mod session;
pub(crate) use session::Admitted;
pub use session::{inspect_batch, inspect_fresh_cancellable};
pub use session::{inspect_routes, inspect_routes_cancellable};
mod paths;
use crate::game_import::{ComponentKey, Exclusion};
pub(super) use paths::{PortablePaths, validate_pack_path};

const MAX_METADATA_BYTES: u64 = 8 * 1024 * 1024;
const MAX_ARCHIVE_ENTRIES: usize = 100_000;
const CENTRAL_ENTRY_SIGNATURE: [u8; 4] = *b"PK\x01\x02";

// `ZipArchive` indexes entries by name and otherwise silently replaces a
// duplicate. Count the central-directory records before using that index so a
// duplicate can never disappear from validation.
pub(super) fn check_cancel(cancel: &CancellationToken) -> anyhow::Result<()> {
    ensure!(!cancel.is_cancelled(), "pack import cancelled");
    Ok(())
}

fn open_archive<R: Read + Seek>(
    reader: R,
    cancel: &CancellationToken,
) -> anyhow::Result<ZipArchive<R>> {
    let archive = ZipArchive::new(reader)?;
    let expected = archive.len();
    let start = archive.central_directory_start();
    let mut file = archive.into_inner();
    file.seek(SeekFrom::Start(start))?;
    let mut count = 0_usize;
    loop {
        check_cancel(cancel)?;
        let mut signature = [0_u8; 4];
        file.read_exact(&mut signature)?;
        if signature != CENTRAL_ENTRY_SIGNATURE {
            break;
        }
        let mut header = [0_u8; 42];
        file.read_exact(&mut header)?;
        let name = u16::from_le_bytes([header[24], header[25]]);
        let extra = u16::from_le_bytes([header[26], header[27]]);
        let comment = u16::from_le_bytes([header[28], header[29]]);
        file.seek(SeekFrom::Current(
            i64::from(name) + i64::from(extra) + i64::from(comment),
        ))?;
        count += 1;
        ensure!(count <= MAX_ARCHIVE_ENTRIES, "pack has too many entries");
    }
    ensure!(count == expected, "pack has duplicate archive entries");
    file.rewind()?;
    Ok(ZipArchive::new(file)?)
}

#[derive(Clone, Debug)]
pub struct Entry {
    pub index: usize,
    pub path: String,
    pub directory: bool,
    pub size: u64,
}

fn entries(
    archive: &mut ZipArchive<impl Read + Seek>,
    cancel: &CancellationToken,
) -> anyhow::Result<Vec<Entry>> {
    ensure!(
        archive.len() <= MAX_ARCHIVE_ENTRIES,
        "pack has too many entries"
    );
    let mut result = Vec::with_capacity(archive.len());
    let mut paths = PortablePaths::default();
    for index in 0..archive.len() {
        check_cancel(cancel)?;
        let file = archive.by_index(index)?;
        let name = std::str::from_utf8(file.name_raw()).context("pack filename is not UTF-8")?;
        let directory = file.is_dir();
        let path = if directory {
            name.strip_suffix('/').context("invalid pack directory")?
        } else {
            name
        };
        paths.entry(path, directory)?;
        if let Some(mode) = file.unix_mode() {
            let kind = mode & 0o170_000;
            ensure!(
                matches!(kind, 0 | 0o100_000 | 0o040_000),
                "pack contains a link or special file"
            );
            ensure!(
                kind == 0 || (kind == 0o040_000) == directory,
                "pack entry type conflicts with its name"
            );
        }
        result.push(Entry {
            index,
            path: path.to_owned(),
            directory,
            size: file.size(),
        });
    }
    Ok(result)
}

pub(super) fn metadata(
    archive: &mut ZipArchive<impl Read + Seek>,
    entry: &Entry,
) -> anyhow::Result<Vec<u8>> {
    ensure!(!entry.directory, "pack metadata is a directory");
    let mut file = archive.by_index(entry.index)?;
    ensure!(
        file.size() <= MAX_METADATA_BYTES,
        "pack metadata is too large"
    );
    let mut bytes = Vec::new();
    file.read_to_end(&mut bytes)?;
    Ok(bytes)
}

fn find<'a>(entries: &'a [Entry], path: &str) -> Option<&'a Entry> {
    entries.iter().find(|entry| entry.path == path)
}

fn prism_game_root(entries: &[Entry], prefix: &str) -> anyhow::Result<String> {
    let roots = [".minecraft", "minecraft"]
        .into_iter()
        .map(|name| format!("{prefix}{name}"))
        .filter(|root| {
            entries.iter().any(|entry| {
                (entry.path == *root && entry.directory)
                    || entry.path.starts_with(&format!("{root}/"))
            })
        })
        .collect::<Vec<_>>();
    ensure!(
        roots.len() == 1,
        "Prism pack needs exactly one game content directory"
    );
    for entry in entries {
        let relative = entry.path.strip_prefix(prefix).unwrap_or_default();
        let component = relative.split('/').next().unwrap_or_default();
        ensure!(
            !matches!(ComponentKey::new(component).as_str(), "patches" | "jarmods"),
            "Prism custom patches and jar mods are not supported"
        );
        if let Some(relative) = relative_path(&entry.path, &roots[0]) {
            let component = relative.split('/').next().unwrap_or_default();
            ensure!(
                ComponentKey::new(component).as_str() != "jarmods",
                "Prism custom patches and jar mods are not supported"
            );
        }
    }
    Ok(roots[0].clone())
}

#[derive(Clone, Copy)]
pub(super) struct Offer<'a> {
    pub(super) name: &'a str,
    pub(super) mrpack_extension: bool,
    pub(super) legacy_root: Option<&'a str>,
}

impl<'a> Offer<'a> {
    pub(super) fn fresh(path: &'a Path, legacy_root: Option<&'a str>) -> Self {
        Self {
            name: archive_name(path),
            mrpack_extension: is_mrpack(path),
            legacy_root,
        }
    }
}

fn parse(
    archive: &mut ZipArchive<impl Read + Seek>,
    entries: &[Entry],
    offer: Offer<'_>,
    cancel: &CancellationToken,
) -> anyhow::Result<PackInspection> {
    let mut candidates = Vec::new();
    for entry in entries {
        check_cancel(cancel)?;
        let (prefix, name) = entry
            .path
            .rsplit_once('/')
            .map_or(("", entry.path.as_str()), |(parent, name)| (parent, name));
        if prefix.contains('/') {
            continue;
        }
        let prefix = if prefix.is_empty() {
            String::new()
        } else {
            format!("{prefix}/")
        };
        let key = ComponentKey::new(name);
        let normalized = key.as_str();
        match normalized {
            "mcbbs.packmeta" | "modpack.json" | "ftb.json" => {
                anyhow::bail!("this launcher-specific pack format is not supported");
            }
            "modrinth.index.json" | "manifest.json" | "mmc-pack.json" => {
                ensure!(
                    name == normalized,
                    "pack metadata filename has unexpected case"
                );
                let format = match name {
                    "modrinth.index.json" => PackFormat::Modrinth,
                    "manifest.json" => PackFormat::CurseForge,
                    _ => PackFormat::Prism,
                };
                candidates.push((format, entry, prefix));
            }
            "instance.cfg" => {
                ensure!(
                    name == normalized
                        && find(entries, &format!("{prefix}mmc-pack.json")).is_some(),
                    "Prism mmc-pack.json is missing"
                );
            }
            _ => {}
        }
    }
    ensure!(candidates.len() <= 1, "pack format is ambiguous");
    if offer.mrpack_extension {
        ensure!(
            candidates
                .first()
                .is_some_and(|(format, _, _)| *format == PackFormat::Modrinth),
            "Modrinth pack metadata is missing"
        );
    }
    if let Some((format, entry, prefix)) = candidates.first() {
        let bytes = metadata(archive, entry)?;
        let mut inspection = match format {
            PackFormat::Modrinth => mrpack::parse(&bytes)?,
            PackFormat::CurseForge => curseforge::parse(&bytes)?,
            PackFormat::Prism => {
                let cfg = find(entries, &format!("{prefix}instance.cfg"))
                    .context("Prism instance.cfg is missing")?;
                let game_root = prism_game_root(entries, prefix)?;
                prism::parse(&bytes, &metadata(archive, cfg)?, &game_root)?
            }
            PackFormat::Plain => anyhow::bail!("plain packs have no format marker"),
        };
        inspection.archive_prefix.clone_from(prefix);
        Ok(inspection)
    } else if offer.legacy_root.is_some() {
        plain::parse(archive, entries, &offer, cancel)
    } else {
        plain::base_inspection(entries, plain::game_root(entries, None)?, offer.name)
    }
}

fn archive_name(path: &Path) -> &str {
    path.file_stem()
        .and_then(|name| name.to_str())
        .filter(|name| !name.trim().is_empty())
        .unwrap_or("Imported game")
}

fn is_mrpack(path: &Path) -> bool {
    path.extension()
        .and_then(|extension| extension.to_str())
        .is_some_and(|extension| ComponentKey::new(extension).as_str() == "mrpack")
}

pub(super) fn relative_path<'a>(path: &'a str, root: &str) -> Option<&'a str> {
    if root.is_empty() {
        Some(path)
    } else {
        path.strip_prefix(root)?.strip_prefix('/')
    }
}

pub(super) struct Projected<'a> {
    pub(super) entry: &'a Entry,
    pub(super) destination: &'a str,
}

pub(super) fn projection<'a>(
    entries: &'a [Entry],
    content: &PackContent,
    prefix: &str,
) -> impl Iterator<Item = Projected<'a>> + use<'a> {
    let (base, client) = match content {
        PackContent::Modrinth => (
            format!("{prefix}overrides"),
            Some(format!("{prefix}client-overrides")),
        ),
        PackContent::CurseForge { overrides } => (format!("{prefix}{overrides}"), None),
        PackContent::Prism { root } | PackContent::Plain { root } => (root.clone(), None),
    };
    let plain = matches!(content, PackContent::Plain { .. });
    std::iter::once(base).chain(client).flat_map(move |root| {
        entries
            .iter()
            .filter_map(move |entry| project_entry(entry, &root, plain))
    })
}

pub(super) fn project_plain<'a>(entry: &'a Entry, root: &str) -> Option<Projected<'a>> {
    project_entry(entry, root, true)
}

fn project_entry<'a>(entry: &'a Entry, root: &str, plain: bool) -> Option<Projected<'a>> {
    let destination = relative_path(&entry.path, root)?;
    (!excluded_for(destination, entry.directory, plain)).then_some(Projected { entry, destination })
}

fn excluded(path: &str, directory: bool) -> bool {
    let mut components = path.split('/').enumerate().peekable();
    while let Some((index, component)) = components.next() {
        let key = ComponentKey::new(component);
        let root = index == 0;
        if (root && matches!(key.as_str(), "logs" | "crash-reports"))
            || (Exclusion::Archive {
                directory: components.peek().is_some() || directory,
                root,
            })
            .excludes(&key)
        {
            return true;
        }
    }
    false
}

fn excluded_for(path: &str, directory: bool, plain: bool) -> bool {
    if excluded(path, directory) {
        return true;
    }
    if !plain {
        return false;
    }
    let first = ComponentKey::new(path.split('/').next().unwrap_or_default());
    let first = first.as_str();
    if matches!(
        first,
        "versions" | "libraries" | "assets" | "runtime" | "runtimes" | "jre" | "java"
    ) || launcher_private(first)
    {
        return true;
    }
    !directory && !path.contains('/') && (first.ends_with(".jar") || script_or_executable(first))
}

pub(super) fn launcher_private(name: &str) -> bool {
    name.starts_with("launcher_") || name.starts_with(".block-")
}

pub(super) fn script_or_executable(name: &str) -> bool {
    [".exe", ".bat", ".cmd", ".ps1", ".sh"]
        .iter()
        .any(|extension| name.ends_with(extension))
}

fn validate_content_paths(entries: &[Entry], inspection: &PackInspection) -> anyhow::Result<()> {
    let mut paths = PortablePaths::default();
    for file in &inspection.files {
        paths.declaration(&file.path)?;
    }
    for record in projection(entries, &inspection.content, &inspection.archive_prefix) {
        paths.overlay(record.destination, record.entry.directory)?;
    }
    Ok(())
}

/// Inspect a local archive without writing any game or launcher data.
///
/// # Errors
/// Rejects unsupported, ambiguous, malformed or unsafe packs.
pub fn inspect(path: &Path) -> anyhow::Result<PackInspection> {
    inspect_existing(path, None, &CancellationToken::new())
}

/// Inspect a local archive and return a URL-free snapshot of its source facts.
///
/// # Errors
/// Rejects unsupported, ambiguous, malformed or unsafe packs.
pub fn inspect_with_review(path: &Path) -> anyhow::Result<(PackInspection, ImportReview)> {
    let source = path.canonicalize()?;
    let session =
        session::Session::fresh(&source, Offer::fresh(path, None), &CancellationToken::new())?
            .singular()?;
    let review = overlay_review::review(source, &session.inspection, &session.entries);
    Ok((session.inspection, review))
}

pub(super) fn inspect_existing(
    path: &Path,
    legacy_root: Option<&str>,
    cancel: &CancellationToken,
) -> anyhow::Result<PackInspection> {
    Ok(
        session::Session::fresh(path, Offer::fresh(path, legacy_root), cancel)?
            .singular()?
            .inspection,
    )
}

/// Inspect for a consumer that can publish only an ordinary schema-1 pack.
///
/// # Errors
/// Concrete version candidates need a candidate-aware writer; use
/// [`inspect_routes`] for their read-only review.
pub fn inspect_for_creation(path: &Path) -> anyhow::Result<PackInspection> {
    inspect_for_creation_cancellable(path, &CancellationToken::new())
}

/// Inspect an ordinary pack for a caller that can abandon the source scan.
///
/// # Errors
/// Returns cancellation or the same admission errors as [`inspect_for_creation`].
pub fn inspect_for_creation_cancellable(
    path: &Path,
    cancel: &CancellationToken,
) -> anyhow::Result<PackInspection> {
    let inspection = inspect_existing(path, None, cancel)?;
    inspection.require_ordinary()?;
    Ok(inspection)
}

/// Copy only the approved local content into a new empty private directory.
///
/// The source is opened and its manifest and entries revalidated against the
/// inspection before copying. Client overrides are applied after overrides.
///
/// # Errors
/// Rejects changed metadata, unsafe entries, existing destination content,
/// cancellation, and I/O failures.
pub fn extract_overrides(
    path: &Path,
    inspected: &PackInspection,
    destination: &Path,
    cancel: &CancellationToken,
) -> anyhow::Result<()> {
    ensure!(!cancel.is_cancelled(), "pack import cancelled");
    Admitted::new(path, inspected, cancel)?.extract(destination, cancel)
}

fn extract(
    archive: &mut ZipArchive<impl Read + Seek>,
    records: &[Entry],
    current: &PackInspection,
    destination: &Path,
    cancel: &CancellationToken,
) -> anyhow::Result<()> {
    ensure!(!cancel.is_cancelled(), "pack import cancelled");
    fs::create_dir(destination)?;
    for Projected {
        entry,
        destination: path,
    } in projection(records, &current.content, &current.archive_prefix)
    {
        ensure!(!cancel.is_cancelled(), "pack import cancelled");
        let target = destination.join(path);
        if entry.directory {
            fs::create_dir_all(target)?;
        } else {
            fs::create_dir_all(target.parent().context("pack file has no parent")?)?;
            let mut input = archive.by_index(entry.index)?;
            let mut output = File::create(target)?;
            let mut buffer = [0_u8; 64 * 1024];
            loop {
                ensure!(!cancel.is_cancelled(), "pack import cancelled");
                let count = input.read(&mut buffer)?;
                if count == 0 {
                    break;
                }
                output.write_all(&buffer[..count])?;
            }
        }
    }
    Ok(())
}

#[cfg(test)]
mod tests;
