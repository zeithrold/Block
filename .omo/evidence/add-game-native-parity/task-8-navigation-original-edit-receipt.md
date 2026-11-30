# Row 8 original edit receipt — navigation and atomic Save

**Recovered:** 11 navigation source/test patch calls, then 2 atomic-Save source/test patch calls, all from the **repair** worker `st_01a21ec3`. Four formatter calls also wrote source. The initial escalation worker, reviewers, and concurrent Drawer executor are not sources of these edits. This is an index into the original local records, not a patch or a reconstruction of the checkout.

## Where the exact inputs and applied hunks are

Original JSONL (one-based line numbers below):

`/Users/zeithrold/.omo/agent/projects/Block-af493f4b4856/senpi-task/children/st_01a21ec3/sessions/st_01a21ec3/2026-11-27T20-48-00.689Z_7eb314b2-46aa-4f62-9247-8cad894610f0.jsonl`

Session header ID `01a21ec3-d6c2-723b-8466-e7084dacfd4b`. The SHA-256 of the first **2,104,420 bytes** (lines 1–454 inclusive, including the last LF) is `276bbb65a2e71635cda3693a0b67689df152f8d5d7a758cc80da897f93769bd0`. This fingerprints the original portion without depending on messages appended during recovery.

On each call line, select `message.content[]` where `type == "toolCall"` and `name == "apply_patch"`; **`arguments.input` is the complete original input**. The hashes below are over that JSON-decoded string as UTF-8, untrimmed, not the JSON representation. On each result line, `message.toolCallId` matches the original call's full `id`. `message.details.preview.files[]` contains `filePath` and the per-file unified `patch`; `message.details.result` identifies the files actually applied. For every listed patch: `message.isError == false`, no failures, no partial success, fuzz 0. Later compiler failures or LSP notices do not turn those disk writes into rejected patches.

## Write order and supersession

Paths below are under `crates/block-ui/src/`. Basenames are unique here: `navigation/{navigation,page_host,actions,shell,navigation_tests}.rs`, `games/{modpack_import,game_wizard_tests}.rs`, `runtime/interaction_tests.rs`.

| Call → result | Payload bytes | SHA-256 of exact input | What the application did; what superseded it |
|---|---:|---|---|
| 67 → 68 | 5688 | `da52f77c8e7809090119432f6a89495b23852801b5a11a0095562cdf02645654` | `navigation`, `page_host`, `modpack_import`, `actions`: shared Choice/Wizard page, real Choice body, shortcut return/exit and initial action routing. The two page-owner hunks stand apart from later action/pack refinements. |
| 75 → 76 | 4324 | `6423f9ca059e32eb16f048d820d2fe929dbf003efed8e9a9f15763c6625b352b` | `shell`: Back/centered title Exit and drag region. The first hover implementation added a `ShellState` field; compilation found its missing snapshot initializer. Not the final title implementation. |
| 92 → 93 | 2456 | `53b7c6cbd53d5e19b28f7f51e0061568e8d8abed9d5846508e664f5557ca8595` | `shell`: removed the field and tried a keyed closure-based title, including a transient deferred expression. Replaced at 96; not an accepted standalone implementation. |
| 96 → 97 | 2957 | `400d7ce0752b5b52d1a56f437d87343033a29a678c821ada95d8a8ce5ed1a8e4` | `shell`: `GameTitle` RenderOnce owns keyed decoration state. Its button-level hover listener was superseded at 134 after the duplicate-listener assertion. |
| 134 → 135 | 2840 | `4cf1db82c355cc041af2495cf83e6b652d82a73c7c6b2319282c09b5f981a646` | `shell`, `actions`, `modpack_import`, `game_wizard_tests`: non-focusable hover wrapper, initial common navigation lock, shortcut cleanup, label midpoint and Back/Exit regression. The lock was subsequently reworked. |
| 157 → 158 | 2737 | `c1b9773359619d64cbbe0a36c3e624a947c759a8fa1dacd2c508bfc7fe30c091` | `actions`, `shell`, `game_wizard_tests`, `modpack_import`: pack phase/back availability and pending-Save assertions. The new held-parent click sequence landed in the similarly shaped **ordinary pack** test, not its intended owner. |
| 161 → 162 | 2667 | `53572e26aaf1e0b3f4cd8631ec9a892b148818453e08b0436a8c7a0631c24430` | `modpack_import`: restored the ordinary pack test from 157 and put that sequence in the held first-run parent test. Replaced obsolete absence/Cancel assertions with actual Back/Exit clicks. |
| 184 → 185 | 3062 | `211c2250622dd8ec2df14ac60685539bd46fb7c8944ce4424bfa65d7a59d25f9` | `actions`, `modpack_import`: normal root Back → Exit; removed the obsolete wizard branch in general navigation; reset shortcut state on return; exercised source Drawer Back and dirty Exit on separate visits. |
| **189 → 192** | — | formatter, not a patch | `rustfmt --edition 2024 --config skip_children=true crates/block-ui/src/navigation/{actions,navigation,page_host,shell}.rs` |
| 208 → 209 | 1147 | `092d0d6b0ceff0f0be372d84bfb2224b05af20b592752cee3a363c09ffb742d7` | `actions`: intermediate `action_allowed`/`can_activate` delegation and `is_game_navigation`. The delegation layout is **not final**; 216 reverses which function owns the decision. |
| 216 → 217 | 3471 | `6c23299345243e668c4d5b8300ec75bff0f251a718fc83585892908e0bc3bc23` | `actions`, `shell`, `navigation_tests`: navigation-lock decision in `can_activate`, underline selector, and first-run keyboard/hover regression. This decision covered task commands, **not yet native close/quit**. |
| **218 → 221** | — | formatter | `rustfmt --edition 2024 --config skip_children=true crates/block-ui/src/navigation/{actions,navigation,page_host,shell,navigation_tests}.rs` |
| 236 → 237 | 291 | `d4644f580f67fdfbee5871653af6b0cebd156572b5ef05161e6d38fe4c47d306` | `actions`: after Back to first-run Choice, focus the live shell. Last navigation repair source write before scoped green. |
| 340 → 341 | 3243 | `a896c24f6166e805e4725116503d93971873f447fc04f0cbf56023828f9b683b` | `interaction_tests`: new clean-preset, engine-backed Save regression with result delivery withheld. Test only; no production fix yet. |
| **342 → 345** | — | formatter | `rustfmt --edition 2024 --config skip_children=true crates/block-ui/src/runtime/interaction_tests.rs`, then exact red run. |
| 368 → 369 | 761 | `c728d4bd33631bd9789d36e1d87edc204e1fa62d005efd651526179369e720fe` | `actions`: **only atomic-repair production patch**. A busy pending creation vetoes game navigation **or** `CloseWindow`/`QuitApplication`; the `import_games.running` veto remains specific to game navigation. The generic busy allow-list and callback bodies were not changed. |
| **370 → 373** | — | formatter | `rustfmt --edition 2024 --config skip_children=true crates/block-ui/src/navigation/actions.rs`, then exact green. Line 385 later used `rustfmt --check`, not another write. |

For the two atomic calls, the **result-side unified hunk** hashes (different representation from input above) are `6ab8c29e3ed5baeb8ef1ebd02d1758268fa05a8e1227e9eee13659aa09bd8114` for the test (`@@ -241,8 +241,67 @@`) and `f90726b2609fea1a45ccdedabb7fe2e8e7d5e461b4c23586a4e400c24bfb24d8` for `can_activate` (`@@ -911,12 +911,17 @@`), both **before** their respective formatter runs.

Two other successful applications in the interval wrote **reports only**: 293 → 294 (`task-8-navigation-repair.md`), 453 → 454 (`task-8-navigation-atomic-repair.md`). Neither belongs in the source sequence.

## Hash boundaries and attribution

- **Before navigation:** line 24 recorded HEAD `97f62126e1513c2399c0ab9224a63db456d20f25`, clean navigation paths, and already-modified shared files: abbreviated index pairs `dcf9fe7..a06fb64` for `modpack_import.rs` and `49a21f5..0291f11` for `game_wizard_tests.rs`. HEAD is not an image of that dirty tree. The first-run/preset, ActionRow, launcher/provider and engine changes were not authored by these calls. The pack and wizard test files have mixed ownership; use the per-call result hunks, not the entire files.
- **After navigation, before atomic:** line 269 recorded SHA-256 `7a7023ded1964c353f255c4d4218f5b86f2f847c662f8d7029ddf5f60dfea4eb` for `target/debug/deps/block_ui-af39e810bb0cc18e`. The independent gate read at line 323 reports seven-path **diff** digest `9d8e5d3c58c113ef18b2fdeef3de5cc3998083c8c81b8cacd2d50a018dcfee5d` and separately verifies the earlier row-7 digest `2d3ae201ff2a560ac45a790da412de7366f01112ef1afae9f7996997d0527d7e`. Those are the reviewer's measurements, not per-file source hashes taken by this worker.
- **Atomic discrimination:** line 357 records the exact clean Save regression red: callbacks returned `(true, true)` instead of `(false, false)`. Lines 393/399 record the same exact test green after 368 and 370; the subsequent command in the same chain failed to compile an unrelated concurrent Drawer test. Lines 386/404/416 record the green **test executable** SHA-256 `af7dadddcd7e256243d9a14ac19a95b287ec2dedf174806818d75af407dd7e93`; line 442 records 194 scoped passes on it. Drawer source, its compile error, and its separate policy-test failure are not this worker's edits. This is not a claim that the entire concurrent checkout was green.
- **Precise gap:** the original application results preserve inputs, per-file hunks, and success, but not complete before/after file hashes for each edit. The formatter calls record commands and results, not byte-level formatter deltas. No complete post-atomic source-tree digest was identified in these repair records. Neither executable hash authenticates final source bytes or separates concurrent contributors. No current checkout, Git object, or inferred whole-file postimage was substituted for that missing evidence.

Recovery was local and read-only apart from this note. No code patch materialized or applied; no source edits, Git, builds, host access or transfer.
