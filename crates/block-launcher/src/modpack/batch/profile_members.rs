//! Intake of launcher profile documents, not game-file admission or source selection.
use std::io::{Read, Seek};

use anyhow::{Context as _, ensure};
use tokio_util::sync::CancellationToken;
use zip::ZipArchive;

use super::profile_evidence::{self, DecodeError, Evidence};
use crate::modpack::archive::{Entry, check_cancel, relative_path};

const LAUNCHER: &str = "launcher_profiles.json";
const STORE: &str = "launcher_profiles_microsoft_store.json";
// Row 4's per-member limit, also enforced on complete inputs by the decoder.
const MAX_MEMBER_BYTES: usize = 4 * 1024 * 1024;

/// A borrow of one admitted concrete Plain snapshot.
pub(in crate::modpack) struct Snapshot<'a, R> {
    pub(in crate::modpack) archive: &'a mut ZipArchive<R>,
    pub(in crate::modpack) entries: &'a [Entry],
    pub(in crate::modpack) root: &'a str,
}

/// Decode the two exact direct launcher profile members, if present, using
/// the snapshot, full validated index, and checked root from one admission.
///
/// # Errors
/// Rejects cancellation, non-file members, incomplete or oversized reads,
/// and invalid documents without returning any evidence.
pub(super) fn read(
    Snapshot {
        archive,
        entries,
        root,
    }: Snapshot<'_, impl Read + Seek>,
    cancel: &CancellationToken,
) -> anyhow::Result<Vec<Evidence>> {
    let (mut launcher, mut store) = (None, None);
    for entry in entries {
        check_cancel(cancel)?;
        let Some(relative) = relative_path(&entry.path, root) else {
            continue;
        };
        let (name, descendant) = relative
            .split_once('/')
            .map_or((relative, false), |(first, _)| (first, true));
        let slot = match name {
            LAUNCHER => &mut launcher,
            STORE => &mut store,
            _ => continue,
        };
        ensure!(
            !entry.directory && !descendant,
            "launcher profile member is not a file: {name}"
        );
        *slot = Some(entry);
    }

    check_cancel(cancel)?;
    let load = |archive: &mut ZipArchive<_>, entry: Option<&Entry>| {
        entry
            .map(|entry| {
                read_member(archive, entry, cancel)
                    .with_context(|| format!("reading launcher profile member {}", entry.path))
            })
            .transpose()
    };
    let launcher = load(archive, launcher)?;
    let store = load(archive, store)?;
    check_cancel(cancel)?;
    let evidence = profile_evidence::decode(launcher.as_deref(), store.as_deref());
    check_cancel(cancel)?;
    match evidence {
        Ok(evidence) => Ok(evidence),
        Err(DecodeError::TooLarge) => anyhow::bail!("launcher profile document is too large"),
        Err(DecodeError::InvalidDocument) => anyhow::bail!("invalid launcher profile document"),
    }
}

fn read_member(
    archive: &mut ZipArchive<impl Read + Seek>,
    entry: &Entry,
    cancel: &CancellationToken,
) -> anyhow::Result<Vec<u8>> {
    check_cancel(cancel)?;
    let size = usize::try_from(entry.size).context("launcher profile member is too large")?;
    ensure!(
        size <= MAX_MEMBER_BYTES,
        "launcher profile member is too large"
    );
    let mut file = archive.by_index(entry.index)?;
    let mut bytes = Vec::new();
    bytes.try_reserve_exact(size)?;
    bytes.resize(size, 0);
    for chunk in bytes.chunks_mut(32 * 1024) {
        check_cancel(cancel)?;
        file.read_exact(chunk)?;
    }
    check_cancel(cancel)?;
    // Read past the declared length: a capped reader could hide trailing data
    // or a ZIP reader error reported only when it reaches the end.
    ensure!(
        file.read(&mut [0])? == 0,
        "launcher profile member exceeds its indexed length"
    );
    check_cancel(cancel)?;
    Ok(bytes)
}
