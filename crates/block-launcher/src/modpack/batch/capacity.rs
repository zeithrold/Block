//! Additional live allocation for serial batch materialization.

use std::collections::BTreeMap;

/// Caller-assigned identity for a resolved free-space pool. Aliases share an ID.
#[derive(Clone, Copy, Debug, PartialEq, Eq, PartialOrd, Ord)]
pub(crate) struct VolumeId(pub(crate) u64);

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub(crate) struct SpaceBytes(pub(crate) u64);

/// New allocations that coexist at the peak of one stage. The caller supplies
/// allocation estimates including overhead, not logical projection sizes.
#[derive(Clone, Copy)]
pub(crate) struct StageAllocation {
    pub(crate) volume: VolumeId,
    /// Still live at the end of this stage and for the rest of the schedule.
    pub(crate) retained: SpaceBytes,
    /// Released before the next stage starts.
    pub(crate) temporary: SpaceBytes,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub(crate) struct PeakOverflow(pub(crate) VolumeId);

#[derive(Default)]
struct LiveAllocation {
    retained: u64,
    temporary: u64,
    stage_index: usize,
    peak: u64,
}

/// Compute per-volume peaks over serial stages, summing overlapping allocations
/// on each volume within a stage. Count a newly allocated tree that is moved
/// into its final place as retained once, at allocation, not again at rename.
/// Already-allocated bytes are neither inputs nor credit against later costs.
///
/// # Errors
/// Returns the volume whose additional allocation exceeds `u64`.
pub(crate) fn additional_peaks(
    schedule: &[&[StageAllocation]],
) -> Result<BTreeMap<VolumeId, SpaceBytes>, PeakOverflow> {
    let mut volumes = BTreeMap::<VolumeId, LiveAllocation>::new();
    for (stage_index, stage) in schedule.iter().enumerate() {
        for allocation in *stage {
            let volume = allocation.volume;
            let live = volumes.entry(volume).or_default();
            if live.stage_index != stage_index {
                live.temporary = 0;
                live.stage_index = stage_index;
            }
            let overflow = PeakOverflow(volume);
            live.retained = live
                .retained
                .checked_add(allocation.retained.0)
                .ok_or(overflow)?;
            live.temporary = live
                .temporary
                .checked_add(allocation.temporary.0)
                .ok_or(overflow)?;
            let total = live.retained.checked_add(live.temporary).ok_or(overflow)?;
            live.peak = live.peak.max(total);
        }
    }
    Ok(volumes
        .into_iter()
        .map(|(volume, live)| (volume, SpaceBytes(live.peak)))
        .collect())
}

const SAFETY_MARGIN: u64 = 16 * 1024 * 1024;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub(crate) enum CapacityError {
    Overflow(VolumeId),
    Unknown(VolumeId),
    Shortage {
        volume: VolumeId,
        required: SpaceBytes,
        available: SpaceBytes,
    },
}

/// Compare each scheduled volume's peak plus 16 MiB with a supplied snapshot.
/// A missing entry means unknown, not zero. Passing does not reserve space.
///
/// # Errors
/// Returns the first affected volume (in ID order) with an unrepresentable
/// requirement, an unknown snapshot value, or insufficient available bytes.
pub(crate) fn check_snapshot(
    peaks: &BTreeMap<VolumeId, SpaceBytes>,
    available: &BTreeMap<VolumeId, SpaceBytes>,
) -> Result<(), CapacityError> {
    for (&volume, &peak) in peaks {
        let required = SpaceBytes(
            peak.0
                .checked_add(SAFETY_MARGIN)
                .ok_or(CapacityError::Overflow(volume))?,
        );
        let available = *available
            .get(&volume)
            .ok_or(CapacityError::Unknown(volume))?;
        if available.0 < required.0 {
            return Err(CapacityError::Shortage {
                volume,
                required,
                available,
            });
        }
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    const LIBRARY: VolumeId = VolumeId(1);
    const OTHER: VolumeId = VolumeId(2);

    const fn allocation(volume: VolumeId, retained: u64, temporary: u64) -> StageAllocation {
        StageAllocation {
            volume,
            retained: SpaceBytes(retained),
            temporary: SpaceBytes(temporary),
        }
    }

    #[test]
    fn two_shared_copies_retain_overrides_baselines_and_seeds_by_volume() {
        let overrides = [allocation(LIBRARY, 10, 0)];
        let baseline = [allocation(LIBRARY, 10, 0)];
        for (game_volume, expected) in [
            (LIBRARY, BTreeMap::from([(LIBRARY, SpaceBytes(60))])),
            (
                OTHER,
                BTreeMap::from([(LIBRARY, SpaceBytes(40)), (OTHER, SpaceBytes(20))]),
            ),
        ] {
            let seed = [allocation(game_volume, 10, 0)];
            let schedule: &[&[_]] = &[&overrides, &baseline, &seed, &overrides, &baseline, &seed];
            assert_eq!(additional_peaks(schedule), Ok(expected));
        }
    }

    #[test]
    fn overlapping_temporary_allocations_peak_early_without_carrying_forward() {
        let first_sibling = [allocation(LIBRARY, 10, 0)];
        let control_and_cache = [allocation(LIBRARY, 1, 45), allocation(LIBRARY, 2, 42)];
        let later_seed = [allocation(LIBRARY, 50, 4)];
        let schedule: &[&[_]] = &[&first_sibling, &control_and_cache, &later_seed];

        assert_eq!(
            additional_peaks(schedule),
            Ok(BTreeMap::from([(LIBRARY, SpaceBytes(100))]))
        );
    }

    #[test]
    fn snapshot_distinguishes_exact_capacity_shortage_and_unknown_per_volume() {
        let peaks = BTreeMap::from([(LIBRARY, SpaceBytes(40)), (OTHER, SpaceBytes(20))]);
        for (game_available, expected) in [
            (Some(SpaceBytes(16_777_236)), Ok(())),
            (
                Some(SpaceBytes(16_777_235)),
                Err(CapacityError::Shortage {
                    volume: OTHER,
                    required: SpaceBytes(16_777_236),
                    available: SpaceBytes(16_777_235),
                }),
            ),
            (None, Err(CapacityError::Unknown(OTHER))),
        ] {
            let mut available = BTreeMap::from([(LIBRARY, SpaceBytes(16_777_256))]);
            available.extend(game_available.map(|bytes| (OTHER, bytes)));
            assert_eq!(check_snapshot(&peaks, &available), expected);
        }
    }

    #[test]
    fn peak_reports_overflow_of_retained_temporary_or_combined_allocation() {
        for (first, second) in [
            (allocation(OTHER, u64::MAX, 0), allocation(OTHER, 1, 0)),
            (allocation(OTHER, 0, u64::MAX), allocation(OTHER, 0, 1)),
            (allocation(OTHER, u64::MAX, 0), allocation(OTHER, 0, 1)),
        ] {
            assert_eq!(
                additional_peaks(&[&[first, second]]),
                Err(PeakOverflow(OTHER))
            );
        }
    }

    #[test]
    fn snapshot_reports_margin_overflow_even_with_maximum_available_space() {
        let peaks = BTreeMap::from([(OTHER, SpaceBytes(u64::MAX - 16_777_215))]);
        let available = BTreeMap::from([(OTHER, SpaceBytes(u64::MAX))]);
        assert_eq!(
            check_snapshot(&peaks, &available),
            Err(CapacityError::Overflow(OTHER))
        );
    }
}
