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

#[cfg(test)]
mod tests {
    use super::*;

    const GIB: u64 = 1 << 30;

    const fn output(bytes: u64, entries: u64) -> ProjectedOutput {
        ProjectedOutput {
            bytes: ProjectedBytes(bytes),
            entries: ProjectedEntries(entries),
        }
    }

    fn selected(projected: ProjectedOutput, copies: u64) -> SelectedOutput {
        SelectedOutput {
            item: ItemOutput::check(projected).expect("test projection must fit one item"),
            copies: NonZeroU64::new(copies).expect("test multiplicity must be positive"),
        }
    }

    #[test]
    fn item_admits_equality_and_rejects_either_one_over() {
        // 99,999 leaves plus the implicit saves directory.
        let allowed = output(2 * GIB, 100_000);
        assert!(ItemOutput::check(allowed).is_ok());

        for measured in [output(2 * GIB + 1, 100_000), output(0, 100_001)] {
            assert_eq!(
                ItemOutput::check(measured),
                Err(OverBudget { measured, allowed })
            );
        }
    }

    #[test]
    fn batch_admits_equality_and_rejects_either_one_over() {
        let allowed = output(4 * GIB, 200_000);
        assert_eq!(
            check_batch(&[selected(output(2 * GIB, 100_000), 2)]),
            Ok(allowed)
        );

        for (shared, extra, measured) in [
            (output(2 * GIB, 1), output(1, 1), output(4 * GIB + 1, 3)),
            (output(0, 100_000), output(0, 1), output(0, 200_001)),
        ] {
            assert_eq!(
                check_batch(&[selected(shared, 2), selected(extra, 1)]),
                Err(BatchBudgetError::Limit(OverBudget { measured, allowed }))
            );
        }
    }

    #[test]
    fn batch_counts_every_shared_copy_and_reports_order_independent_totals() {
        let shared = output(3 * GIB / 2, 2);
        let extra = output(1, 1);
        let expected = Err(BatchBudgetError::Limit(OverBudget {
            measured: output(9 * GIB / 2 + 1, 7),
            allowed: output(4 * GIB, 200_000),
        }));

        assert_eq!(
            check_batch(&[selected(shared, 3), selected(extra, 1)]),
            expected
        );
        assert_eq!(
            check_batch(&[selected(extra, 1), selected(shared, 3)]),
            expected
        );
    }

    #[test]
    fn batch_rejects_multiplication_and_sum_overflow_in_either_counter() {
        for twice in [output(2, 1), output(0, 2)] {
            assert_eq!(
                check_batch(&[selected(twice, u64::MAX)]),
                Err(BatchBudgetError::Overflow)
            );
        }

        for (item, copies) in [(output(2, 1), u64::MAX / 2), (output(0, 1), u64::MAX)] {
            assert_eq!(
                check_batch(&[selected(item, copies), selected(item, 1)]),
                Err(BatchBudgetError::Overflow)
            );
        }
    }
}
