//! Read-only source and output review; no operation is created by this API.
use super::{CandidateKey, CandidateTarget};
use budget::SelectedOutput;
use serde::{Deserialize, Serialize};
use std::{
    collections::{BTreeMap, BTreeSet},
    num::NonZeroU64,
    sync::Arc,
};

mod budget;
#[cfg(test)]
pub(super) mod copy;
#[cfg(test)]
pub(crate) mod operation;
mod profile_evidence;
mod profile_members;
mod projection;
mod source_association;

pub use super::archive::{Entry, inspect_batch as inspect};
pub use budget::{
    BatchBudgetError, ItemOutput, OverBudget, ProjectedBytes, ProjectedEntries, ProjectedOutput,
};
pub(super) use profile_members::Snapshot;
pub use projection::Inventory;
pub use source_association::Block;

#[derive(Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum GameSource {
    SharedRoot,
    VersionDirectory,
    VersionMinecraftDirectory,
}

#[derive(Debug)]
pub enum BatchReview {
    Ordinary(Box<super::ImportReview>),
    /// Keys identify the exact document and root in the admitted archive.
    Versions(Plans),
}

pub(super) fn plan(
    snapshot: Snapshot<'_, impl std::io::Read + std::io::Seek>,
    rows: &[super::PlainCandidate],
    cancel: &tokio_util::sync::CancellationToken,
) -> anyhow::Result<Plans> {
    let entries = snapshot.entries;
    let evidence = profile_members::read(snapshot, cancel)?;
    let projection = projection::Projection::scan(rows, entries, cancel)?;
    projection
        .associate(Ok(evidence))
        .map_err(|error| anyhow::anyhow!("incomplete candidate source inventory: {error:?}"))
}

#[derive(Debug)]
pub struct Plan {
    /// A reviewed chain, not a confirmed target or permission to publish.
    pub target: CandidateTarget,
    pub inventory: Arc<Inventory>,
    pub source: GameSource,
    /// An over-limit row stays visible, but cannot enter a selection.
    pub output: Result<ItemOutput, OverBudget>,
}

#[derive(Debug)]
pub struct Plans(BTreeMap<CandidateKey, Result<Plan, Block>>);

#[derive(Debug)]
pub enum SelectionError {
    Empty,
    Unavailable,
    Item(OverBudget),
    Batch(BatchBudgetError),
}

impl Plans {
    #[must_use]
    pub fn rows(&self) -> &BTreeMap<CandidateKey, Result<Plan, Block>> {
        &self.0
    }

    /// Count independent copies, even when several keys use the same inventory.
    ///
    /// # Errors
    /// Rejects empty, unknown or blocked selections, and item or batch excess.
    pub fn selected_output(
        &self,
        keys: &BTreeSet<&CandidateKey>,
    ) -> Result<ProjectedOutput, SelectionError> {
        if keys.is_empty() {
            return Err(SelectionError::Empty);
        }
        let mut selected = Vec::with_capacity(keys.len().min(self.0.len()));
        for key in keys {
            let plan = self
                .0
                .get(key)
                .and_then(|plan| plan.as_ref().ok())
                .ok_or(SelectionError::Unavailable)?;
            selected.push(SelectedOutput {
                item: plan.output.map_err(SelectionError::Item)?,
                copies: NonZeroU64::MIN,
            });
        }
        budget::check_batch(&selected).map_err(SelectionError::Batch)
    }
}

#[cfg(test)]
mod projection_tests;
