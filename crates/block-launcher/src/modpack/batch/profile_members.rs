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

#[cfg(test)]
mod tests {
    use std::io::{Cursor, Write as _};

    use anyhow::Context as _;
    use zip::{ZipWriter, write::SimpleFileOptions};

    use super::{CancellationToken, Entry, Evidence, Snapshot, ZipArchive, read};
    use crate::modpack::batch::profile_evidence::Field;

    const FIRST: &[u8] = br#"{"profiles":{"garden":{"lastVersionId":"A","gameDir":"."}}}"#;
    const SECOND: &[u8] =
        br#"{"profiles":{"garden":{"lastVersionId":"B","gameDir":"versions/B"}}}"#;

    fn intake(
        members: &[(&str, Option<&[u8]>)],
        cancel: &CancellationToken,
    ) -> anyhow::Result<Vec<Evidence>> {
        let mut writer = ZipWriter::new(Cursor::new(Vec::new()));
        let options = SimpleFileOptions::default();
        for (name, bytes) in members {
            match bytes {
                Some(bytes) => {
                    writer.start_file(*name, options)?;
                    writer.write_all(bytes)?;
                }
                None => writer.add_directory(*name, options)?,
            }
        }
        let mut archive = ZipArchive::new(writer.finish()?)?;
        let entries = (0..archive.len())
            .map(|index| {
                let file = archive.by_index(index)?;
                Ok(Entry {
                    index,
                    path: file.name().trim_end_matches('/').to_owned(),
                    directory: file.is_dir(),
                    size: file.size(),
                })
            })
            .collect::<anyhow::Result<Vec<_>>>()?;
        read(
            Snapshot {
                archive: &mut archive,
                entries: &entries,
                root: "Game",
            },
            cancel,
        )
    }

    #[test]
    fn decodes_only_the_two_exact_direct_members_in_slot_order() -> anyhow::Result<()> {
        let evidence = intake(
            &[
                ("Game/launcher_profiles_microsoft_store.json", Some(SECOND)),
                ("Game/nested/launcher_profiles.json", Some(b"ignored")),
                ("GameOther/launcher_profiles.json", Some(b"ignored")),
                ("launcher_profiles_microsoft_store.json", Some(b"ignored")),
                ("Game/launcher_profiles.json.bak", Some(b"ignored")),
                ("Game/launcher_profiles.json", Some(FIRST)),
            ],
            &CancellationToken::new(),
        )?;
        assert!(matches!(&evidence[..], [Evidence::ReusedKeyConflict(a, b)]
            if a.version == Field::text("A") && a.directory == Field::text(".")
            && b.version == Field::text("B") && b.directory == Field::text("versions/B")));
        Ok(())
    }

    #[test]
    fn accepts_proven_absence_but_rejects_either_kind_of_directory() -> anyhow::Result<()> {
        let cancel = CancellationToken::new();
        let first = ("Game/launcher_profiles.json", Some(FIRST));
        let absent = intake(
            &[
                first,
                (
                    "Game/Launcher_profiles_microsoft_store.json",
                    Some(b"ignored"),
                ),
                (
                    "GameOther/launcher_profiles_microsoft_store.json",
                    Some(b"ignored"),
                ),
                (
                    "Game/nested/launcher_profiles_microsoft_store.json",
                    Some(b"ignored"),
                ),
            ],
            &cancel,
        )?;
        assert!(matches!(&absent[..], [Evidence::Record(f)]
            if f.version == Field::text("A") && f.directory == Field::text(".")));

        for directory in [
            ("Game/launcher_profiles_microsoft_store.json/", None),
            (
                "Game/launcher_profiles_microsoft_store.json/notes.txt",
                Some(b"notes".as_slice()),
            ),
        ] {
            let error = intake(&[first, directory], &cancel)
                .err()
                .context("accepted directory")?;
            assert!(error.to_string().contains("not a file"));
        }
        Ok(())
    }

    #[test]
    fn enforces_the_inclusive_four_mib_member_bound() -> anyhow::Result<()> {
        let mut bytes = FIRST.to_vec();
        bytes.resize(4 * 1024 * 1024, b' ');
        let cancel = CancellationToken::new();
        let evidence = intake(&[("Game/launcher_profiles.json", Some(&bytes))], &cancel)?;
        assert!(matches!(&evidence[..], [Evidence::Record(f)] if f.version == Field::text("A")));

        bytes.push(b' ');
        let error = intake(&[("Game/launcher_profiles.json", Some(&bytes))], &cancel)
            .err()
            .context("accepted oversized member")?;
        assert!(format!("{error:#}").contains("member is too large"));
        Ok(())
    }

    #[test]
    fn cancelled_intake_does_not_return_evidence() -> anyhow::Result<()> {
        let cancel = CancellationToken::new();
        cancel.cancel();
        let error = intake(&[("Game/launcher_profiles.json", Some(FIRST))], &cancel)
            .err()
            .context("returned evidence after cancellation")?;
        assert!(error.to_string().contains("cancelled"));
        Ok(())
    }
}
