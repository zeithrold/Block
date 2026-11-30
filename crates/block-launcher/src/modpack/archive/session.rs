//! The open input and validated index travel together through review and copy.
use std::io::Cursor;

use super::*;
use crate::modpack::{
    CandidateTarget, FreshPackReview, ImportReviewStatus, PlainCandidate, batch, candidates,
};

mod review;
pub use review::{inspect_batch, inspect_fresh_cancellable};
#[cfg(test)]
mod staging;

trait Source: Read + Seek {}
impl<T: Read + Seek> Source for T {}
type Reader = Box<dyn Source>;
const SNAPSHOT_BYTES: u64 = 256 * 1024 * 1024;

pub(super) struct Session {
    archive: ZipArchive<Reader>,
    pub(super) entries: Vec<Entry>,
    pub(super) inspection: PackInspection,
    rows: Vec<PlainCandidate>,
}

impl Session {
    fn parse(reader: Reader, offer: Offer<'_>, cancel: &CancellationToken) -> anyhow::Result<Self> {
        let mut archive = open_archive(reader, cancel)?;
        let entries = entries(&mut archive, cancel)?;
        let inspection = parse(&mut archive, &entries, offer, cancel)?;
        Ok(Self {
            archive,
            entries,
            inspection,
            rows: Vec::new(),
        })
    }

    pub(super) fn fresh(
        path: &Path,
        offer: Offer<'_>,
        cancel: &CancellationToken,
    ) -> anyhow::Result<Self> {
        check_cancel(cancel)?;
        let file = File::open(path)?;
        ensure!(file.metadata()?.is_file(), "archive must be a regular file");
        let mut session = Self::parse(Box::new(file), offer, cancel)?;
        if offer.legacy_root.is_none()
            && let PackContent::Plain { root } = &session.inspection.content
            && session
                .entries
                .iter()
                .any(|entry| plain::is_profile(entry, root))
        {
            // Only concrete-version offers pay for a compressed snapshot. The
            // live index is a format probe; never apply its offsets to the copy.
            let mut reader = session.archive.into_inner();
            ensure!(
                reader.seek(SeekFrom::End(0))? <= SNAPSHOT_BYTES,
                "Plain version archive exceeds 256 MiB"
            );
            reader.rewind()?;
            let mut bytes = Vec::new();
            let (size, digest) =
                intake::hash_copy(reader.take(SNAPSHOT_BYTES + 1), &mut bytes, cancel)?;
            ensure!(
                size <= SNAPSHOT_BYTES,
                "Plain version archive exceeds 256 MiB"
            );
            session = Self::parse(Box::new(Cursor::new(bytes)), offer, cancel)?;
            let PackContent::Plain { root } = &session.inspection.content else {
                anyhow::bail!("archive changed while opening its version tree");
            };
            let profiles = plain::launch_metadata(&session.entries, root);
            ensure!(
                !profiles.is_empty(),
                "archive changed while opening its version tree"
            );
            session.rows = candidates::enumerate(
                &mut session.archive,
                &profiles,
                root,
                digest,
                session.inspection.has_mods,
                cancel,
            )?;
            if let [row] = &session.rows[..] {
                session.inspection.candidate = Some(row.key.clone());
                match &row.target {
                    CandidateTarget::Ready { minecraft, loader } => {
                        session.inspection.minecraft_version = Some(minecraft.clone());
                        session.inspection.loader.clone_from(loader);
                        session.inspection.target_evidence = TargetEvidence::Detected {
                            source: profiles[0].path.clone(),
                        };
                    }
                    CandidateTarget::NeedsTarget { minecraft } => {
                        session.inspection.minecraft_version = Some(minecraft.clone());
                    }
                    CandidateTarget::Blocked(_) => {}
                }
            }
        }
        validate_content_paths(&session.entries, &session.inspection)?;
        session.inspection.content_entries = overlay_review::content_entries(
            &mut session.archive,
            &session.entries,
            &session.inspection,
            cancel,
        )?;
        check_cancel(cancel)?;
        Ok(session)
    }

    pub(super) fn singular(self) -> anyhow::Result<Self> {
        match &self.rows[..] {
            [] => Ok(self),
            [row] => match &row.target {
                CandidateTarget::Blocked(error) => Err(error.clone().into()),
                CandidateTarget::Ready { .. } | CandidateTarget::NeedsTarget { .. } => Ok(self),
            },
            _ => anyhow::bail!(
                "Plain archive contains multiple versions; candidate selection required"
            ),
        }
    }
}

/// Inspect a fresh offer without opening a Library or writing application data.
///
/// # Errors
/// Rejects invalid containers, ambiguous roots and incomplete inventories.
/// A well-formed archive may contain individual blocked version rows.
pub fn inspect_routes(path: &Path) -> anyhow::Result<FreshPackReview> {
    inspect_routes_cancellable(path, &CancellationToken::new())
}

/// Return a complete fresh review or discard it on cancellation.
///
/// # Errors
/// Returns cancellation or the same inspection errors as [`inspect_routes`].
pub fn inspect_routes_cancellable(
    path: &Path,
    cancel: &CancellationToken,
) -> anyhow::Result<FreshPackReview> {
    check_cancel(cancel)?;
    let source = path.canonicalize()?;
    let mut session = Session::fresh(&source, Offer::fresh(path, None), cancel)?;
    let mut review = overlay_review::review(source, &session.inspection, &session.entries);
    check_cancel(cancel)?;
    match session.rows.len() {
        0 => Ok(FreshPackReview::Ordinary(review)),
        1 => {
            let candidate = session.rows.pop().context("missing version row")?;
            if let CandidateTarget::Blocked(error) = &candidate.target {
                review.status = ImportReviewStatus::Unsupported {
                    reason: error.to_string(),
                };
            }
            Ok(FreshPackReview::SingleVersion { review, candidate })
        }
        _ => Ok(FreshPackReview::MultipleVersions {
            common: review,
            candidates: session.rows,
        }),
    }
}

pub(crate) struct Admitted(Session);

impl Session {
    fn version_plans(
        &mut self,
        cancel: &CancellationToken,
    ) -> anyhow::Result<Option<batch::Plans>> {
        let Some(first) = self.rows.first() else {
            return Ok(None);
        };
        let snapshot = batch::Snapshot {
            archive: &mut self.archive,
            entries: &self.entries,
            root: &first.key.root,
        };
        batch::plan(snapshot, &self.rows, cancel).map(Some)
    }
}

impl Admitted {
    pub(crate) fn new(
        path: &Path,
        inspected: &PackInspection,
        cancel: &CancellationToken,
    ) -> anyhow::Result<Self> {
        let offer = Offer {
            name: inspected.source_name()?,
            mrpack_extension: inspected.format == PackFormat::Modrinth,
            legacy_root: None,
        };
        let mut session = Session::fresh(path, offer, cancel)?.singular()?;
        let current = &mut session.inspection;
        if current.format == PackFormat::Plain
            && inspected.target_evidence == TargetEvidence::UserSelected
        {
            current.select_target(
                inspected
                    .minecraft_version
                    .clone()
                    .context("missing selected target")?,
                inspected.loader.clone(),
            )?;
        }
        ensure!(
            current == inspected,
            "pack metadata changed; inspect it again (manifest or overlay content differs)"
        );
        Ok(Self(session))
    }

    pub(crate) fn extract(
        mut self,
        destination: &Path,
        cancel: &CancellationToken,
    ) -> anyhow::Result<()> {
        extract(
            &mut self.0.archive,
            &self.0.entries,
            &self.0.inspection,
            destination,
            cancel,
        )
    }
}
