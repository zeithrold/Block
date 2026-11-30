# Row 7 — catalog render witness · November 28, 2026

**Source verdict: both requested discriminators already exist in the owning mounted GPUI suite.** No test added and no product bytes changed. This is a source review in the active existing checkout, not a fresh test result, native acceptance, or Row 7 closure.

## Mounted witnesses

`crates/block-ui/src/runtime/test_support.rs:142–150` resolves `control_bounds` from the settled live GPUI test window. These assertions check mounted nodes, not just the catalog structures supplied to the fixture.

| Criterion | Exact existing test | What would fail |
|---|---|---|
| **DATE — release vs update** | `game_wizard::tests::exact_version_metadata_and_filtered_result_count_never_guess_a_release_type` (`game_wizard_tests.rs:1938–2006`) | The opened Version page expects a mounted `wizard-release-date-2024-04-29` only for selected `1.20.6`, and never `wizard-release-date-2026-11-27`. The fixture gives `release_time` the former day and `time` the latter. `wizard_version` mounts `wizard_version_metadata`; its exact-ID match feeds the date from `release_time` to both the visible `note` and its selector (`game_wizard.rs:3022,3117–3171`). Switching to `time`, dropping the date node, or showing the fixture release date for every selection breaks the assertions. The test does not assert result-count or source-string copy despite its name. |
| **FILTERED — Forge Latest and Recommended** | `game_wizard::tests::forge_badges_keep_their_full_catalog_meaning_under_search` (`game_wizard_tests.rs:1608–1705`) | Full catalog: `.9` mounts Latest and `.5` mounts Recommended. Search for `.5`: Recommended stays and Latest does not move to `.5`. Search for `.1`: its build row mounts but neither promotion does. Wrong badge roles on `.9`/`.5` are also checked. The test cancels a forced refresh, reopens, and delivers a distinct obsolete `.99` response before querying. Accepting it or losing restored promotions breaks the positive checks. The production row renderer reads Forge promotion coordinates before filtering, then mounts the corresponding badge on each exact match (`game_wizard.rs:3585–3681`). The selectors assert badge role and build association, not literal localized captions or native pixels. |

The programming/test authoring check does not justify a second test: both credible regressions already have an owner, use actual rendered nodes, and require no new production seam. No ownership overlap or fixture reconstruction was needed because no edit was warranted.

## Preset and evidence boundaries

- **Fixed preset:** `setup/first_run.rs:123,407–438,601–610` uses `QUICK_SETUP_VERSION` for both the Recommended description and fresh Vanilla draft. Existing `quick_preset_is_available_while_the_catalog_loads` and `recommended_game_prefills_the_same_fixed_version_after_any_catalog_result` check the mounted description, simulate the click, and check the draft against loading, a different eligible release, failure, and snapshots-only fixtures. `recommended_setup_prefills_without_replacing_an_open_draft` checks preservation of the named draft and its entity (`setup/first_run_tests.rs:1763–1918`). Historical exact preset passes are recorded in `task-7-gate-attempt-2.md`; the later `task-8-current-first-run-regression.md` stopped on access denial with no aggregate result. It was not retried.
- **Formatter/data/lint only:** timestamp splitting, `VersionEntry`'s `releaseTime`/`time` mapping, and the historical manifest timestamp comparison are formatting/data-path evidence without the mounted DATE test. Forge exact-coordinate and missing-final/preview provider tests (`forge_tests.rs:126–184`) check the catalog input, not its rendered assignment under search. The scoped Clippy result in `task-7-quilt-lint-gate.md` is lint only; that receipt's separate one-test pass is mounted Quilt coverage, not DATE or FILTERED coverage. The workspace formatter attempt stopped on access denial and gives no formatting or full-workspace verdict.
- **Existing runtime receipts:** `task-7-add-game-native-parity.txt:230–252` records both mounted witnesses passing on an earlier snapshot. `task-7-current-wizard-regression{,-gate}.md` records the 64-pass grouped run on its own hashes. Its wizard renderer and owning test-file hashes differ from today's inspected pair; `task-7-quilt-lint-gate.md` records today's pair but did not run these two witnesses. No full-group rerun or new exact-test result is claimed here.
- **Native still open:** the Linux ARM64 preset and unsaved-draft disk gates establish the unavailable-catalog draft (with Tab observed in the preset run and canonical disk readback in the separate disk run). Neither establishes the populated-catalog preset when the first eligible release is not 26.3, native DATE with distinct timestamps, or native Forge captions/filtering/cancel-reopen on a matching build. Windows AMD64 desktop readiness was blocked; current macOS native QA stopped before launch because the approved driver daemon was unreachable. Native save with isolated persistence/relaunch and recents after a genuinely successful ZIP installation are not established by these receipts; the ZIP admission gate only covers the expected failure after admission.

## Unchanged source provenance

Raw-byte SHA-256, before = after this checkpoint:

| Path under `crates/block-ui/src/` | SHA-256 |
|---|---|
| `games/game_wizard.rs` | `ee2b987308b33adbfdbc949853091a9b52833b63f1bb99f3a69edb499d2b7f61` |
| `games/game_wizard_tests.rs` | `48cd34445c4ceabaab17e90d77e75d40dfd03ab3d91150e64354e2d978f3dea4` |
| `setup/first_run.rs` | `8007875eb5ce05d46f37e38a68874a6f5282f8d44205aa22886f1009bf47e87d` |
| `setup/first_run_tests.rs` | `ee1f84781aba3a1d8bdb23ddb6a92794ef863198807a5735d7084ed36b61dd3b` |

This note is the only write. No build, test, lint, formatter, host/network access, Git invocation, checkout, credential or player-data access, child, or plan/todo/ledger edit. Only short local reads and hashes were performed; no long-running workload or sleep inhibitor was started, so no owned process or power assertion needed teardown.
