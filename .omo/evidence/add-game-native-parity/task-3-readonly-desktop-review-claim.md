# Row 3 — read-only desktop integration claim

November 28, 2026 · Darwin arm64 · existing mixed Block checkout. **Implemented and locally exercised; not a native or full Row 3 acceptance.** Authority: plan Row 3, `task-3-readonly-desktop-review-contract.md` and `task-3-single-admission-core-final-gate.md`. All six approved launcher source hashes still match the latter gate. No launcher, storage, diagnostics, first-run, discovery Quick Details, drop, prototype, dependency, or Git changes.

## Decision and boundary

Only the fresh-file worker calls `inspect_fresh_cancellable`; its ordinary arm carries the full `PackInspection` plus default selection. A committed instance still uses `Library::inspect_pack_cancellable` and its saved choices. There is no classify-then-reopen step or conversion of read-only facts to an installable pack. Failed whole-offer inspection stays distinct from a known but blocked row.

A result can settle only Inspecting with its active request UUID. Picker dismissal retains the old draft, Back/Stop revoke inspection identity and signal cancellation, and installation settlement stays separate. Successful version admission replaces ordinary transient state, including any pre-creation operation ID and editor, while taking over the same first-run return and source-drawer context. Neither Confirm nor Retry starts anything in preview. Snapshotting shares immutable plans, not live focus handles or a writer. Exact row/detail actions carry the admission UUID and the full `CandidateKey`; a display ID, list position, or two identical target pins cannot identify a row.

Layout: existing wizard body is the sole page scroller, with existing header, rail, step Back, and footer. One identified version opens detail directly, even if blocked. More than one opens the ordered list with independent preview checkboxes and detail buttons. Back in a multiple-version detail restores selection, list offset, and the detail opener; the queued focus request checks the active review. There is no name field, target editor, submit button, install Retry, or automatic fallback here. `Ready` and individually in-budget rows are prechecked; selection is an estimate of independent copies, not a commitment or free-space check. Errors use typed reasons, measured budgets and the failing ID where supplied. No inferred conflict paths, private profile data, or invented blocked-row inventory.

## Reversibility / exact source scope

`task-3-readonly-desktop-review.patch` (SHA-256 `b9c22093448c635a3cbd86f50daf8edf95ded16dc668b5daa67e2d5b0a714370`) contains *only* the eleven paths below, against bytes captured before this task, **not HEAD**. `/usr/bin/patch --dry-run -R -F 0 -p1` succeeded on all eleven postimages. No reverse edit was executed. Use the pre/post hashes and patch together; do not revert a whole mixed file or apply this patch to a different preimage. The receipt and companion patch are evidence, not included in the product patch.

| Path | Preimage SHA-256 | Postimage SHA-256 |
|---|---|---|
| `crates/block-ui/locales/modpack.json` | `7e7624e7305ba158c9f040e54e76c5fcb095ba9ca38a8d2af4143c5b0d764e93` | `c26a38015687f7e64c927dec905a553cbe0681fb8cb27acd323f5ff9ea4f93f1` |
| `crates/block-ui/src/games/game_wizard.rs` | `069108daf9072b35af25b92c2aa2d0e0e576ae632cee74429dd84207fa770a6b` | `ee2b987308b33adbfdbc949853091a9b52833b63f1bb99f3a69edb499d2b7f61` |
| `crates/block-ui/src/games/modpack_import/preview-fixtures.hex` | `absent` | `e665a7d255e1b3bf08ab80a6c75db4ee1f0f7aef0c5d60453e8f9c52742bbaa3` |
| `crates/block-ui/src/games/modpack_import/preview.rs` | `absent` | `4fd8d12f170a27833b433078647c9cc0b17f4fa87ac79bea6bb8f6b41721c00c` |
| `crates/block-ui/src/games/modpack_import/preview_copy.rs` | `absent` | `c4632b5d6bc31e32595fb5dcaac23ca63b57da0346bfecd68cca00823add58e6` |
| `crates/block-ui/src/games/modpack_import/preview_tests.rs` | `absent` | `cc06a4ffbae12e2b909b229dcdaf2e57d47dcc3fa2124e789471382d7d5b81a6` |
| `crates/block-ui/src/games/modpack_import.rs` | `86555ffb2415a1023be6fcb4eded22622d7cfe50623c31ddbbdbeb184bc28109` | `9c7720a2f22a29268d5895e0ff2a1c9ee78d72090190272cb04006cd730b1cd1` |
| `crates/block-ui/src/navigation/actions.rs` | `fa8687a6ae2f79fcb360c59ccc2f7dde553658de1b8e17822905c826386c5e7f` | `fbd5cba1ee8591122da4fb97acbc1c49bfb072dd53f3195f60a388d9232bdadd` |
| `crates/block-ui/src/navigation/navigation.rs` | `d8aa085290cfdda8aa60c00e44a94c5a5004b1cf58740746fa596c779e56247d` | `25c15ba5903c1a3c0766e2b5cf9735f219666e7aed88489eefd490bd30845b9f` |
| `crates/block-ui/src/navigation/transitions.rs` | `a777993c74233e993f7664c353f1dbd508aac5598ea96b6fd776e7bf01861170` | `4ad50ecac6fba4fcf57da0be299abdf154847cbe6259a71c57e0e2e48e640950` |
| `crates/block-ui/src/runtime/engine.rs` | `f7cdbbf6cf3680552b1fbd2a5de71121a671f6142b47efce7d00427e1363a1a5` | `d42af6f55bb3fa26f8654194a3fe8f3ba1b64ea802dd230fb605f198e75392c1` |

Hunks by owner: engine typed envelope and fresh/resume dispatch; game wizard review rail; navigation step Back and exact `PageSpec`/motion key; pack state, action receipt, cancellation, body/footer and mechanical scenario/ordinary test adaptations (including putting synthetic results into the live Inspecting step); preview state/view, localized projections and three-language catalog; owner-local GPUI tests and six inert ZIP fixtures encoded as hex. Ordinary fixture assertions and pre-existing installer/discovery hunks are not removed. Oversized pre-existing hosts were not split: broad file moves would disturb protected work. New source modules stay below 250 nonblank, noncomment LOC.

## Terminal evidence

Commands used subscribed monitors, locked/offline Cargo in this checkout, and `TMPDIR` under the owned scratch path below. Desktop tests also used `BLOCK_DATA_DIR` there. GPUI test runtime with a simulated picker, real engine worker and poll path; not OS picker input or a launched native application.

- `cargo check --locked --offline -p block-ui --tests` and `cargo clippy --locked --offline -p block-ui --lib -- -D warnings`: both completed, monitor `mon_1QCH0VMF022KWY03`, exit 0. No formatter or first_run lane attempted.
- Final UI command: `cargo test --locked --offline -p block-ui --lib -- --exact` followed by the exact names below. `mon_EMMS42SKP9PGV53Q`: **9 passed; 0 failed; 0 ignored; 0 measured; 634 filtered out**, exit 0.

- `modpack_import::preview::tests::picker_versions_preserve_exact_detail_and_never_install`
- `modpack_import::tests::add_game_picker_review_and_done_use_the_same_import_session`
- `modpack_import::tests::unreadable_replacement_displays_attempted_path_and_keeps_editor_ownership`
- `modpack_import::tests::stop_retains_the_draft_and_success_wins_the_cancellation_race`
- `modpack_import::tests::a_resumed_instance_starts_from_its_saved_catalog_name`
- `modpack_import::tests::retry_before_catalog_creation_inspects_the_selected_archive`
- `modpack_import::tests::committed_plain_pack_keeps_its_saved_target_after_failure`
- `modpack_import::tests::retrying_a_moved_archive_keeps_the_name_draft`
- `modpack_import::preview::tests::abandoned_inspection_cannot_settle_the_replacement`

The 360×720 regression drives choose/inspect/poll for six real benign archives at one locator. It checks 4 documents / 3 prechecked, sibling detail discrimination, blocked child with failing ID `absent` in all three locales, foreign-key rejection, deselect + Back, direct ready/unresolved/blocked singleton details, 1-good/1-bad and all-bad lists, stale failure and attempted Confirm/Retry. The engine already creates its root at startup. Compared with that baseline, the root retained exactly its one unchanged sentinel; each offered file's bytes were unchanged, no extra source-tree entry, tracker or operation ID appeared. The second regression checks stale ordinary success and failure against a newer live request, with Back, Stop and Close cancellation. The tests exercise the action handler for row selection/detail/Back; they do not prove physical keyboard focus, native scrolling or theme/shaping quality. The 36 preview locale keys have identical operand sets across en/zh-Hans/ja.

- `cargo test --locked --offline -p block-launcher --lib <filter>`, monitor `mon_9QG6HBJBS3GBAXJ7`, terminal exit 0. In order: `modpack::archive::tests::versions::fresh::` **3/349**; `modpack::batch::projection_tests::` **2/350**; `modpack::batch::budget::tests::` **4/348**; `modpack::archive::tests::versions::repacking_changes_identity_but_not_version_mapping` **1/351** (passed/filtered; 0 failed, ignored or measured in every lane). Source association, item/batch excess and repacking are core controls, not desktop-rendered stress-case evidence.
- `cargo clippy --locked --offline -p block-ui --lib --tests -- -D warnings`: **exit 101**. Final test-target lint run `mon_PZPP8HVSQEXRY235` reported only three `clippy::panic` errors in unchanged `games/game_wizard_tests.rs:2864,2885,2909` (Quilt controls; file matches the pre-edit hash). Left untouched; no lint suppression. This run preceded the final cancellation regression. Automatic Rust LSP unavailable/timeouts, JSON LSP not installed; no installation or policy changes.
- Earlier failures retained: initial module path check exit 101 (corrected explicit paths); `mon_F1K9GWA4ND60MXGC` 4 passed/1 failed due to asserting the engine startup root was absent (corrected to compare contents against the opened baseline); `mon_JMEWZFKS1GDMBVG2` 7 passed/1 failed because the expected Vanilla label omitted its existing “(no mod loader)” suffix. An early test-target Clippy also found test unwraps; those were replaced with diagnostic errors. Final passing counts above are not sums of retries.

## Limits and teardown

No physical chooser, screenshot, native Linux ARM64, Windows AMD64 or macOS UI acceptance; no native localization, focus or motion verdict. No executable hash or GUI claims. No separate checkout, Git commands, remote, credentials, Row 4 writes/restart, catalog migration, broad `first_run`, formatter, or workspace check. No assertion that this completes the full Row 3 validation matrix.

The task-owned `caffeinate -i -t 2400` (PID 72324) was terminated; `ps -p 72324` exited 1 and matching `pmset -g assertions` count was 0. Disposable `/private/tmp/block-row3-desktop-ul6rq7rx` was empty after the runs, removed, and confirmed absent. Existing Cargo target/cache retained.
