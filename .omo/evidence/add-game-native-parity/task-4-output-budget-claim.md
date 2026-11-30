# Row 4 projected-output budget — standalone readiness

**Ready for integration review; explicitly unintegrated.** The new
`crates/block-launcher/src/modpack/batch/budget.rs` is standard-library-only and
has no callers or module declaration. This does not change Block's current
import behavior or clear the Row 3 local commit gate.

- The item gate admits up to 2 GiB and 100,000 projected entries inclusive.
  The batch gate accepts only item-checked projections and counts each
  independent destination via a positive multiplicity. It admits up to 4 GiB
  and 200,000 projected entries inclusive. Checked multiplication and addition
  reject overflow; representable excess reports the measured and allowed
  totals for both counters, independent of selection order.
- The projection layer still owns each destination's unique file and directory
  counts (including implicit ancestors and empty directories, excluding the
  synthetic root) and regular payload bytes. This unit does not implement
  projection, volume space or reservation, streamed extraction, or publication.

## Verification

- Local Darwin ARM64, rustc 1.99.0: compiled the real source in place with
  `rustc --test --edition 2024 -D warnings crates/block-launcher/src/modpack/batch/budget.rs -o "$tmp/budget-tests"`.
  The binary passed 4/4 tests: exact and one-over byte/entry limits, repeated
  logical copies and reordered selection, and checked multiplication and
  addition overflow for both counters. Inputs were synthetic counts only.
- `rustfmt --edition 2024 --check crates/block-launcher/src/modpack/batch/budget.rs`
  passed. Each test also failed against a targeted accounting mutation compiled
  from stdin; the checkout source was not mutated.
- The Row 3 reviewed manifest and all 22 paths it lists were byte-identical
  before and after the source work. No existing sources, module declarations,
  dependencies, or Git state were changed.
- Temporary test directories were removed. Task-owned `caffeinate -i -t 900`
  (PID 71224) was terminated and reaped; `ps` found no process and `pmset -g assertions`
  showed no assertion for that PID.

No workspace Cargo, archive integration, extraction, capacity, GUI, or remote
checks ran. The editor diagnostics daemon timed out; the direct compiler and
formatter checks above completed.
