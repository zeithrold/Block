# Row 3 desktop repair — ready for independent re-review

November 28, 2026 · Darwin arm64 · existing mixed checkout. Limited to the three blockers in `task-3-readonly-desktop-review-code-review.md`. This is an implementation receipt, not an independent verdict, native acceptance or full Row 3 acceptance.

1. **Step Back versus Exit.** The shared Back resolver now excludes a pushed preview detail from the shortcut-to-`CancelForm` rewrite before interception. Footer `WizardBack` and chrome `NavigationBack` both pop to the version list. For a singleton, root list or ordinary pack there is no pushed detail; outer Back retains its prior meaning. No change to `ExitGameWizard`, discard logic, first-run setup, the drawer, the worker, or the writer.
2. **Details button name.** Retained the compact visible button and its separate checkbox. Its accessible name interpolates the exact `CandidateKey.document` in en, zh-Hans and ja; a disabled checkbox does not disable the details button. No new path operands or diagnostics.
3. **Return-focus ownership.** Back retains the selection and saved offset, parks focus on the shell, then waits for the list to paint before attempting to focus the opener. The callback requires the same action generation, a closed overlay stack, the shell still focused, the exact opener handle mounted in that shell, the live pack wizard/list/admission, and equality of both bound handle and key. A later action or focus move wins. No fallback to another row.

## Executed regression

Headless GPUI in both real shortcut contexts: first-run `GameChoice` → mounted pack control, and creation → mounted copy-games drawer → existing `PackImport(Open)` action (the drawer has no pack row). Both use a simulated chooser, the real worker and delivered message; preview interactions run at 360×720. The test deselects the base, checks the **mounted English accessible names** of `a`, `b`, and blocked `lost`, clicks the mounted `b` and `lost` buttons, checks the live detail's exact document and takes footer Back and chrome Back respectively. It reads the mounted opener's focused property, exact scroll offset, and the four checked states after each return. On another real return it opens the language drawer before the callback and verifies that focus remains in that drawer. A further root Back returns to GameChoice or the original Import Games drawer. Separate existing controls cover the actual task-close/discard path, ordinary pack behavior, stale results, and no writer. This is not a native screen-reader or glyph/pixel observation; non-English names were not driven in the UI. The detail-document assertion is a live route assertion, not a screenshot or a rendered diagnostic-text assertion.

## Terminal receipts

All Cargo commands locked and offline; subscribed monitors, task-private TMPDIR and disposable test data. No formatter, broad first_run lane, denied-command retry, native session, network, remote or Git operation.

- `mon_W43QRK3GPRHY64QF`, terminal exit **0**: `cargo check --locked --offline -p block-ui --tests`, `cargo clippy --locked --offline -p block-ui --lib -- -D warnings`, then `cargo test --locked --offline -p block-ui --lib -- --exact` with these names:

- `modpack_import::preview::tests::shortcuts::shortcut_step_back_restores_named_opener_unless_focus_moved`
- `modpack_import::preview::tests::picker_versions_preserve_exact_detail_and_never_install`
- `modpack_import::tests::add_game_picker_review_and_done_use_the_same_import_session`
- `modpack_import::tests::unreadable_replacement_displays_attempted_path_and_keeps_editor_ownership`
- `modpack_import::tests::stop_retains_the_draft_and_success_wins_the_cancellation_race`
- `modpack_import::tests::a_resumed_instance_starts_from_its_saved_catalog_name`
- `modpack_import::tests::retry_before_catalog_creation_inspects_the_selected_archive`
- `modpack_import::tests::committed_plain_pack_keeps_its_saved_target_after_failure`
- `modpack_import::tests::retrying_a_moved_archive_keeps_the_name_draft`
- `modpack_import::preview::tests::abandoned_inspection_cannot_settle_the_replacement`
- `modpack_import::tests::copy_drawer_pack_switch_returns_to_the_same_creation_session`

  **11 passed; 0 failed; 0 ignored; 0 measured; 633 filtered out** (0.57 s).
- `mon_FTX0T601DASV9PFY`: strict `cargo clippy --locked --offline -p block-ui --lib --tests -- -D warnings` exited **101** on exactly the three unchanged Quilt-test `clippy::panic` findings in `games/game_wizard_tests.rs:2864,2885,2909`. No change or suppression there. Automatic LSP diagnostics timed out; no tooling installs.
- Early exact-test runs `mon_9ZF3JYTZQWY5WXVH` and `mon_3X89WSV0DSSMHYTD` each had **0 passed / 1 failed / 643 filtered**: draining the test executor or refreshing did not deliver the queued display-frame callbacks. The headless test now drives the two actual `simulate_next_frame` ticks with paint between them, without relaxing the mounted-focus assertion. `mon_8F3VT2C2BWBKBJ16`: **1 passed / 0 failed / 643 filtered**. Temporary diagnostic removed before final verification. No launcher rerun; no launcher source changed.

## Mixed-checkout inverse and source identity

`task-3-readonly-desktop-review-repair.inverse.patch` SHA-256 `ea7d9cbe4e66066951ef6325c177167000f14eeca486848e52711f17f9bfec1f`. This is already the **inverse** (repair → previous mixed bytes), not the original preview patch. `/usr/bin/patch --dry-run -F 0 -p1` on this inverse matched all five paths; no edit was reverted. Use only against the listed repaired digests. The following are the only changed paths against the captured `crates/block-ui` baseline. The one new test file is removed by the inverse.

| Path | Pre-repair SHA-256 | Repaired SHA-256 |
|---|---|---|
| `crates/block-ui/locales/modpack.json` | `c26a38015687f7e64c927dec905a553cbe0681fb8cb27acd323f5ff9ea4f93f1` | `ab53fe7c63c11aef7e6135388c67ef6ce2061b52eb1848b5c824a38a13e2c568` |
| `crates/block-ui/src/games/modpack_import/preview.rs` | `4fd8d12f170a27833b433078647c9cc0b17f4fa87ac79bea6bb8f6b41721c00c` | `8d6994e31843ce86a57304128e0058c37f8bb9dfb233c55d0d271dd8cbb0f880` |
| `crates/block-ui/src/games/modpack_import/preview_shortcut_tests.rs` | `absent` | `f9b5417f47d1f49a5c22feea7d208f2bd88bc9f15864b1ae8fbfc75f7716c233` |
| `crates/block-ui/src/games/modpack_import/preview_tests.rs` | `cc06a4ffbae12e2b909b229dcdaf2e57d47dcc3fa2124e789471382d7d5b81a6` | `3eb22bf9ff4593023fb6ada0fc7273937c8fbac699aaafb35215574294feb7a1` |
| `crates/block-ui/src/navigation/actions.rs` | `fbd5cba1ee8591122da4fb97acbc1c49bfb072dd53f3195f60a388d9232bdadd` | `0e4eb883b3cb6cbd0326679259a4ef39a8992575cf9fbc375604804727374219` |

All six launcher digests matched `task-3-single-admission-core-final-gate.md` at entry and after the repairs:

- `archive.rs`: `c576ab8fd279bc8afae606b0a924674d5bd6ee1e5865a44b0753d178ffd51100`
- `archive/session.rs`: `56bc6d38f06a161f8f36c50fd7208bf4785b67b38e5f0d050c35127e770fed67`
- `mod.rs`: `1ae3f32db1e0e3ba0af9938bf17f24a6f185e81a02493c8cba9df40dfaa94b6f`
- `archive/tests/versions.rs`: `b3dba419d5d6aff92a5c4bd5dee771252ed7f3a8cb3f3ce6065e93d894fbf2e9`
- `archive/tests/versions/fresh.rs`: `fed8873e769e44c6b3db5735cf40f41f198113026937a3ba8c40c6bba8347d0f`
- `archive/session/review.rs`: `cd6e84160060f33682f8c6d75b34dba88a59a53303e2e7f1629f733e1070d8b4`

Cleanup: `/private/tmp/block-preview-repair-xh3k73hr` was empty after testing, removed and confirmed absent. Task-owned `caffeinate -i -t 1800` PID 75153 terminated; `ps -p 75153` exit 1; `pmset -g assertions` had zero matching assertions. Shared Cargo build cache retained. No credentials, added checkout, staging, commit, native interaction or Row 4 work.
