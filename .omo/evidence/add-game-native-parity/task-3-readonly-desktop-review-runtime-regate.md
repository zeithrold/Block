# Row 3 desktop preview — focused runtime re-gate

**Recommendation: APPROVE `DESKTOP-RUNTIME`. Blockers: none within this gate.** November 28, 2026 · Darwin arm64. The previous gate withheld approval solely because it lacked independent execution. Root supplied that execution; I verified that the current reviewed files still match. I did not rerun Cargo. The prior decision remains intact in `task-3-readonly-desktop-review-runtime-gate.md` (SHA-256 `131df9ae42bbf4500e172732d956cb5dc70179527221e38e183950c224c129ea`).

## Deciding execution receipt

Source: root session `01a21e4f-fbe5-739d-a762-d7ef1235a74e`, monitor `mon_ZJMVM620HBR7E88V`, terminal `bash_3`. Root confirmed the results from both the monitor event and `bash_output`; watcher exit **0**. The first wrapper attempt failed to capture status and is **excluded**. These are root's command results, not a second run by this reviewer.

| Locked, offline command | `cargo_exit` | `summary_exit` | Result |
|---|---:|---:|---|
| `cargo check --locked --offline -p block-ui --tests` | 0 | 0 | Test targets type-checked. |
| `cargo clippy --locked --offline -p block-ui --lib -- -D warnings` | 0 | 0 | Production library Clippy passed; test targets were not linted. |
| `cargo test --locked --offline -p block-ui --lib -- --exact` with all and only the 11 selectors in `task-3-readonly-desktop-review-repair.md:19–29` | 0 | 0 | One run: **11 passed, 0 failed, 0 ignored, 0 measured, 633 filtered out; 0.32 s**. |

Root verified teardown of the task-owned inhibitor: PID **77085** absent, **zero** matching assertions. Scratch `/private/tmp/block-row3-runtime.mXJEhZqZ` was absent. No independent runtime evidence gap remains for these three commands.

## Byte continuity and scope

I rehashed the actual files: all **12 desktop** paths match the original claim overlaid by the five repair postimages (`task-3-readonly-desktop-review-{claim,repair}.md`); all **six launcher** paths match `task-3-single-admission-core-final-gate.md`. Both patch hashes still match: original `b9c22093448c635a3cbd86f50daf8edf95ded16dc668b5daa67e2d5b0a714370`, repair inverse `ea7d9cbe4e66066951ef6325c177167000f14eeca486848e52711f17f9bfec1f`. The earlier gate's exact in-memory inverse checks and source findings therefore apply to these bytes. The repair receipt contains 11 distinct exact selectors.

**User outcome:** On the reviewed bytes, root's focused headless run corroborates both shortcut Back routes, preserved checkbox selection and opener focus, protection of newer drawer focus, ordinary pack regression controls, and no creation authority in version preview. The accessible-name witness is mounted English GPUI metadata, **not** a native screen-reader announcement. The source, test-strength and evidence limits are documented in the preserved runtime gate and `task-3-readonly-desktop-review-repair-code-review.md`.

**Still open:** Native Linux ARM64, native Windows AMD64 and full Row 3 acceptance. The three known test-target `clippy::panic` findings at `crates/block-ui/src/games/game_wizard_tests.rs:2864,2885,2909` remain unresolved; its hash still matches `83307c6b4edc7572af046217d0e170d9ae72cc90081a189fbaf531f59e846092`. No broad, first_run, native or test-target Clippy rerun; no product or prior report edits.
