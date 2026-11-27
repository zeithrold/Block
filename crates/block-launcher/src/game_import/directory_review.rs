//! Directory references have source facts, but no install overlay or file selection.
use crate::catalog::LoaderKind as TargetLoader;
use crate::modpack::{
    ImportReview, ImportReviewSource, ImportReviewStatus, PublicationIdentity, ResourceCounts,
    ReviewFact,
};

use super::{GameCandidate, GameDataEvidence, LoaderKind, LocalVersion};

#[cfg(unix)]
mod inventory;
#[cfg(unix)]
use inventory::scan;
#[cfg(test)]
mod tests;

type Inventory = (ReviewFact<usize>, ReviewFact<ResourceCounts>);
const UNKNOWN: Inventory = (ReviewFact::Unknown, ReviewFact::Unknown);

/// Inspect an existing discovery offer, not an editable data-policy destination.
/// For unknown game data, the source identifies the installation root; no data
/// counts are inferred there. Registration still verifies its own receipt.
#[must_use]
pub fn inspect_directory(candidate: &GameCandidate) -> ImportReview {
    let data = match &candidate.data {
        GameDataEvidence::Shared { directory } | GameDataEvidence::Isolated { directory } => {
            Some(directory.as_path())
        }
        GameDataEvidence::Unknown => None,
    }
    .and_then(|path| scan(path).map(|counts| (path, counts)));
    let (directory, (client_mods, resources), isolation) = match data {
        Some((path, counts)) => (path, counts, ReviewFact::Known(candidate.data.clone())),
        None => (
            candidate.resource_directory.as_path(),
            UNKNOWN,
            ReviewFact::Unknown,
        ),
    };
    let loader = candidate.loader.as_ref().map_or(ReviewFact::Unknown, |l| {
        let kind = match l.kind {
            LoaderKind::Vanilla => return ReviewFact::Known(None),
            LoaderKind::Fabric => TargetLoader::Fabric,
            LoaderKind::Quilt => TargetLoader::Quilt,
            LoaderKind::Forge => TargetLoader::Forge,
            LoaderKind::NeoForge => TargetLoader::NeoForge,
        };
        ReviewFact::Known(Some((kind, l.version.clone())))
    });
    ImportReview {
        source: ImportReviewSource::Directory {
            game_directory: directory.into(),
        },
        name: candidate.name.clone(),
        source_version: candidate.version_id.as_deref().map(str::to_owned),
        minecraft_version: candidate
            .minecraft_version
            .clone()
            .map_or(ReviewFact::Unknown, ReviewFact::Known),
        loader,
        client_mods,
        resources,
        overlays: ReviewFact::NotApplicable,
        isolation,
        status: status(candidate),
        dependencies: Vec::new(),
        publication: PublicationIdentity::Unknown,
    }
}

fn status(candidate: &GameCandidate) -> ImportReviewStatus {
    let unsupported = |reason| ImportReviewStatus::Unsupported { reason };
    if !candidate.importable {
        return unsupported(
            candidate
                .unsupported_reason
                .clone()
                .unwrap_or_else(|| "Unresolved installation".into()),
        );
    }
    match &candidate.version_id {
        Some(version @ LocalVersion::Reviewed(_)) => {
            match candidate.verify_review(&candidate.resource_directory, version) {
                Ok(()) => ImportReviewStatus::Ready,
                Err(error) => unsupported(format!("Rescan required: {error}")),
            }
        }
        Some(LocalVersion::Invalid { error, .. }) => unsupported(error.to_string()),
        Some(LocalVersion::Direct(_)) | None => {
            unsupported("Rescan required: no reviewed version".into())
        }
    }
}

#[cfg(not(unix))]
fn scan(path: &std::path::Path) -> Option<Inventory> {
    // Presence only; do not re-open a validated path for enumeration.
    std::fs::symlink_metadata(path)
        .is_ok_and(|m| m.is_dir())
        .then_some(UNKNOWN)
}
