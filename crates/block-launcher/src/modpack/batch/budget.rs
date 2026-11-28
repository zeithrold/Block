//! Projected output limits for concrete Plain candidate imports.

use std::num::NonZeroU64;

#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub struct ProjectedBytes(pub u64);

#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub struct ProjectedEntries(pub u64);

/// One destination tree: regular payload bytes and unique files/directories,
/// including implicit ancestors and empty directories but not the synthetic root.
/// The projection supplies these counts; this module never inspects paths.
#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub struct ProjectedOutput {
    pub bytes: ProjectedBytes,
    pub entries: ProjectedEntries,
}

const ITEM_LIMIT: ProjectedOutput = ProjectedOutput {
    bytes: ProjectedBytes(2 * 1024 * 1024 * 1024),
    entries: ProjectedEntries(100_000),
};
const BATCH_LIMIT: ProjectedOutput = ProjectedOutput {
    bytes: ProjectedBytes(4 * 1024 * 1024 * 1024),
    entries: ProjectedEntries(200_000),
};

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct OverBudget {
    pub measured: ProjectedOutput,
    pub allowed: ProjectedOutput,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum BatchBudgetError {
    Overflow,
    Limit(OverBudget),
}

impl ProjectedOutput {
    fn within(self, allowed: Self) -> Result<Self, OverBudget> {
        if self.bytes.0 > allowed.bytes.0 || self.entries.0 > allowed.entries.0 {
            return Err(OverBudget {
                measured: self,
                allowed,
            });
        }
        Ok(self)
    }
}

/// A projection that passed the per-item gate independently of selection.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct ItemOutput(ProjectedOutput);

impl ItemOutput {
    #[must_use]
    pub const fn totals(self) -> ProjectedOutput {
        self.0
    }

    pub(crate) fn check(projected: ProjectedOutput) -> Result<Self, OverBudget> {
        projected.within(ITEM_LIMIT).map(Self)
    }
}

/// The number of independent destinations using one validated projection.
pub(crate) struct SelectedOutput {
    pub(crate) item: ItemOutput,
    pub(crate) copies: NonZeroU64,
}

/// Check the full selection without expanding shared plans into individual copies.
/// Report the full measured totals, not the prefix that first exceeded a limit.
pub(crate) fn check_batch(
    selection: &[SelectedOutput],
) -> Result<ProjectedOutput, BatchBudgetError> {
    let mut total = ProjectedOutput::default();
    for selected in selection {
        let item = selected.item.0;
        let copies = selected.copies.get();
        total.bytes.0 = item
            .bytes
            .0
            .checked_mul(copies)
            .and_then(|bytes| total.bytes.0.checked_add(bytes))
            .ok_or(BatchBudgetError::Overflow)?;
        total.entries.0 = item
            .entries
            .0
            .checked_mul(copies)
            .and_then(|entries| total.entries.0.checked_add(entries))
            .ok_or(BatchBudgetError::Overflow)?;
    }
    total.within(BATCH_LIMIT).map_err(BatchBudgetError::Limit)
}
