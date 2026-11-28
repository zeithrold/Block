use std::path::{Path, PathBuf};

use tokio_util::sync::CancellationToken;

use super::{Entry, Offer, PackInspection, Session, batch, check_cancel, overlay_review};
use crate::modpack::FreshInspection;

/// Inspect a fresh offer without opening a library or preparing an import.
/// Even a single concrete version yields plans, never an ordinary inspection.
///
/// # Errors
/// Cancellation, an invalid archive, or incomplete source evidence discards the result.
/// Attributable failures remain in the version plans.
pub fn inspect_fresh_cancellable(
    path: &Path,
    cancel: &CancellationToken,
) -> anyhow::Result<FreshInspection> {
    Session::fresh(path, Offer::fresh(path, None), cancel)?.finish_review(
        cancel,
        |inspection, _| FreshInspection::Ordinary(Box::new(inspection)),
        FreshInspection::Versions,
    )
}

/// Inspect one offer without creating an operation or opening a library.
///
/// # Errors
/// Cancellation, an invalid archive, or incomplete source evidence discards the review.
/// Attributable source and output limits remain local to individual version rows.
pub fn inspect_batch(
    path: &Path,
    cancel: &CancellationToken,
) -> anyhow::Result<batch::BatchReview> {
    check_cancel(cancel)?;
    let source = path.canonicalize()?;
    Session::fresh(&source, Offer::fresh(path, None), cancel)?.batch_review(source, cancel)
}

impl Session {
    pub(in crate::modpack::archive) fn batch_review(
        self,
        source: PathBuf,
        cancel: &CancellationToken,
    ) -> anyhow::Result<batch::BatchReview> {
        use batch::BatchReview;
        self.finish_review(
            cancel,
            |inspection, entries| {
                BatchReview::Ordinary(Box::new(overlay_review::review(
                    source,
                    &inspection,
                    entries,
                )))
            },
            BatchReview::Versions,
        )
    }

    fn finish_review<R>(
        mut self,
        cancel: &CancellationToken,
        ordinary: impl FnOnce(PackInspection, &[Entry]) -> R,
        versions: impl FnOnce(batch::Plans) -> R,
    ) -> anyhow::Result<R> {
        let result = match self.version_plans(cancel)? {
            Some(plans) => versions(plans),
            None => {
                self.inspection.require_ordinary()?;
                ordinary(self.inspection, &self.entries)
            }
        };
        check_cancel(cancel)?;
        Ok(result)
    }
}
