# Row 3 — independent clean-desktop source gate

**APPROVE — exact source selection only.** The desktop selection in `task-3-clean-desktop-increment-preflight.md` is closed by committed H, the exact source-approved Row 8 navigation cut, and the exact independently source-approved Row 3 launcher cut. No source dependency requiring another byte was found. This is not materialization authority, a build or test result, native acceptance, or closure of either row.

## Independent byte proof

Read the full `task-8-clean-navigation-increment-{preflight,code-gate}.md` and `task-3-clean-launcher-increment-{preflight,code-gate}.md`. Used the recipes as selectors and published digests as comparison oracles; did not consult `st_01a221bc`, its transcript, or its results. Read git-master, programming, and its Rust and test-review guidance. All Git calls were local reads with `GIT_MASTER=1 GIT_OPTIONAL_LOCKS=0 GIT_NO_LAZY_FETCH=1`. `rev-parse` resolved `HEAD` to H `4b3b845fc7da39ed162ef666538d3b10784df395`, tree `767b29069f878653dd4a91b81ac7ac58376a841c`. `ls-tree` checked presence, `cat-file blob` supplied H bytes, and scoped `diff --cached --name-status H` was empty for the 44 paths before and after.

Parsed per-path `diff --no-ext-diff --no-textconv --no-color -U0 H -- <path>` as LF-preserving byte records. Checked declared line counts and ordered exact spans; for all 27 tracked donors across both crates, full forward replay equaled W, and full inverse at the stated W offsets recovered H. Replayed the listed Row 8 selections H→N, then the desktop selections N→D at selected-only offsets. Split `navigation.rs` #6 at its two original lines; split `actions.rs` #1 and #4 by excluding W185 and W587–589 from N and inserting them after N184 and N585 respectively. Translated the pack owner's desktop coordinates through the preceding selected navigation edits. Inverted each selected layer at its computed postimage coordinates, checking exact removed bytes; D→N→H recovered the original bytes and the five confirmed absences. All **17 individual H/N/D triples** matched the desktop preflight; all 17 W hashes matched its table/exception rule. All scoped donors matched on reread. Removing only shortcut-test W85–111 and W124–139 in memory also reproduced the 129-line pre-CJK SHA-256 `f9b5417f47d1f49a5c22feea7d208f2bd88bc9f15864b1ae8fbfc75f7716c233`; the selected file is the CJK postimage.

Independently reconstructed the **27 launcher endpoints** from H and the launcher recipe, not by taking mixed whole-file W. Verified every selected SHA-256, every range donor hash, exact inverse (15 H blobs and 12 absences), and the published endpoint and base manifests. In particular, `batch.rs`, `budget.rs`, and `source_association.rs` were inspected as selected ranges, not W; `catalog/storage.rs` contributes only #3–5. All byte comparisons were in memory.

| Scope | Layer edits | Distinct paths | Removed / inserted records |
|---|---:|---:|---:|
| H→N: Row 8 navigation | 47 | 8 | 122 / 556 |
| N→D: Row 3 desktop | 51 (46 tracked + 5 additions) | 12 | 26 / 763 |
| UI union | **98** | **17** (12 tracked + 5 additions) | 148 / 1,319 |
| Launcher on H | **130** (118 tracked + 12 additions) | **27** | 231 / 2,261 |
| Combined | **228** | **44** (27 tracked + 17 additions) | 379 / 3,580 |

The three overlapping UI paths are `games/modpack_import.rs`, `navigation/actions.rs`, and `navigation/navigation.rs`. The two `actions.rs` splits and one `navigation.rs` split each count once **per layer**; 98 is not a count of raw unique `@@` headers or a flattened H→D diff. The crates do not overlap.

| Canonical scoped SHA-256 (path-sorted `digest␠␠path` + LF, including final LF) | Digest |
|---|---|
| UI H | `283a6f684c0988a1e7c71df67cd189c6532de60d7d3c031e83eae9000a037ad0` |
| UI N | `7d85e0552bc7a5426d844e16e6ea767170f4a6bda0c9855ae0e4f652892c9890` |
| UI D | `2eb1bbea0f3082ba89d66009611a3affe0ab9746697f0a9d8627da1ecb4569ed` |
| UI W | `5d76effb2a7dbb8dad451deb3444db1f1b1b338a7a2e0743814e7d487bacb88b` |
| Launcher H | `27e6bd73ab2dd05d58abc5f22656e7ef1e58d8bc373720221f7ad8aa0ff0d980` |
| Launcher selected | `e8e36b34fddbfd776de57cb77f0b3ed78dac2ede468f7e85264958385090aa5c` |
| Combined H (44 paths) | `43b394e61dc52b5ad29b5a812bcaabb0273531a0046a27ba10d009cd43780c29` |
| Combined selected (44 paths) | `6bf78e19d116f34292452e651beb2b0110de247cf758d16a46f4517fbe5c54ad` |

These are byte manifests, not Git trees or executable identities. The composition keeps H everywhere else; this does not claim the existing checkout is clean. On the UI side, W differs from D only on the wizard, wizard tests, pack owner and engine. The ordinary fixtures and debug scenario adaptations use H's existing types; Row 7 catalog/loader/recents and test-shape changes, the separate engine pack-test module, Quick Details, DataPolicy, first-run presentation and unrelated formatting are not selected. Locale JSON adds exactly 37 preview keys and does not alter any H key.

## Dependency and behavior audit

- **Not portable to bare H.** D `runtime/engine.rs:384–418` branches on committed instance before opening `Library`: a fresh locator calls `inspect_fresh_cancellable` once, taking either the complete ordinary inspection or `Versions(Plans)`; the committed path uses cancellable descriptor-bound `Library::inspect_pack_cancellable`, preserving saved target and optional selection. Selected launcher `modpack/mod.rs`, `archive/session/review.rs`, `candidates.rs` and `library.rs` own those APIs, absent on H. `preview.rs`/`preview_copy.rs` consume the exact key (digest/root/document), `CandidateTarget`, `Plans::rows`/`selected_output`, `Plan` source/target/output, `Block`, the typed chain reasons, item totals and selection-budget errors. Their fields and match arms agree with the selected owner endpoints. The ordinary extraction/descriptor and published catalog snapshot changes belong to the launcher cut; no UI adapter, second fresh inspection, Row 4 writer or fence is needed.
- **Portable by source inspection onto H with both cuts.** H `runtime/events.rs:93–97` forwards the result unchanged. H supplies the real product-root/window and control bounds helpers, chooser, drawer and first-run entry, action generation, fixture helpers, and the lock/feature declarations (`gpui-pre`/`gpui-pre-platform` 0.3.12 and `gpui-base` 0.10.0, including UI test-support). The committed `runtime/test_support.rs::write_plain_pack` has only `options.txt`, not a concrete version document, so the retained ordinary resume control is not accidentally a fresh version offer. The selected UI test inclusion chain is pack owner → preview → tests → shortcuts with the fixture beside it; the exact worker polling-helper visibility travels with it. The non-Copy wizard key travels with the transition clone on the existing motion consumer. No new platform shim, manifest/lock change or target-specific adapter is selected. Locked harness compilation, mounting and frame delivery are still runtime gates, not facts established by this source check.
- **Back is not source return or Exit.** In the pack wizard, mounted `task-back` (chevron) dispatches `NavigationBack`; `wizard-back` (footer) dispatches `WizardBack`. D `navigation/actions.rs:175–205,583–607` resolves before interception: a preview detail with a bound list parent skips shortcut cancellation and both controls reach the one `back_pack_preview_detail` call. `preview.rs:67–131` binds an opener only from a live request-free list for the matching admission and exact key, and pops only if that key still equals the detail. The restored list has no detail; a direct singleton and a snapshot have no bound opener. In either shortcut, root list/singleton Back takes `CancelForm`: first-run restores held GameChoice; daily restores the same creation session and reopens the actual Import Games drawer (`modpack_import.rs:956–996`). Non-shortcut fallback remains ordinary wizard navigation. Game-wizard title `task-close` sends `ExitGameWizard`, not the similarly named auth control's action; it uses whole-task discard policy, restoring first-run Overview or leaving the daily task without reopening the drawer (`actions.rs:609–629,821–864`; pack owner `:999–1018`).
- **Focus is conditional, not a guarantee.** The pop retains selection and saved offset, parks focus on the shell and waits two frame callbacks. Restoration requires the same action generation, no open overlay, shell still focused, mounted opener contained in its frame, active pack wizard, same admission and request-free list, and the same exact key **and handle**. No fallback to another row. The shortcut test clicks both mounted Back controls in both contexts, checks focus, the nonzero saved scroll offset and all four selection states, and tests one interposed language drawer. It does not isolate every focus guard, measure the pre-click offset independently, or verify native timing/motion. Drawer entry dispatches Pack Open because the actual drawer has no mounted pack row; the picker, scroll reveal and frame advances are simulated.
- **OS lifecycle is separate.** H `lib.rs:215–265,612–622` connects application Quit and native close to the selected shared interceptor (`actions.rs:527–562`). Busy **and** pending creation veto game navigation and close/quit before dirty confirmation (`:719–725,921–945`); directory work does not become a blanket close/quit veto. Auth save, stale-confirmation checks, explicit Stop and the supervisor's ownership are not replaced. The clean pending-Save regression withholds delivery of the real Save result, not the write. The callback bodies and dispatch are testable headlessly; actual OS close/quit and an accepted child surviving launcher exit are not proved here.
- **No version-write authority.** D receives only while `Inspecting` and with the active UUID (`modpack_import.rs:1580–1646`). A version result keeps shortcut context but replaces ordinary install state; it carries no ordinary inspection/name/operation ID/tracker. Preview controls modify keyed evidence and read projections. Confirm requires ordinary Review, Retry explicitly rejects Preview, and the ordinary install entry requires an installable inspection/source and valid name before committing setup or allocating a UUID. Stop, suspend/Back and Close invalidate or signal live inspection as applicable; ordinary installation Stop still awaits separate settlement. Launcher fresh review reaches read-only association/projection, not staging; ordinary publication is guarded separately. No version copy, staging, capacity reservation, confirmation, fence, publication or restart route is selected.
- **CJK limits.** The drawer iteration asserts GPUI-mounted button labels for `b` and `lost` in zh-Hans and ja. It switches back to English before clicking, verifies the actual `lost` detail key, and checks the localized missing-parent status for `absent` directly from that row's formatter. A missing painted note or incorrect renderer-locale plumbing could pass; this is not native accessibility output, shaping, line breaking, or glyph visibility. The H drawer-policy shaping regression is not a ZIP-preview visual test.

## Exact selectors for a separately authorized runtime gate

On the existing checkout only, verify the selected 44-path manifest and H outside it, then tie the executed binary to that exact composition. Use locked/offline type checks for both packages including test targets, strict production and test-target lint as separate results, and native/headless evidence appropriate to each claim. For the library tests below use the exact names with `cargo test --locked --offline -p <package> --lib -- --exact …`. Record matched/pass/fail/ignored counts and terminal exits (including any summary filter); zero matched, absent summary or denial is not success. Do not route around prior denials. No historical mixed-run counts transfer; the old Quilt lint sites are omitted, not thereby cleared for the new test target.

**`block-ui`: 23 unique selectors** (11 desktop repair selectors plus 14 Row 8 selectors, with shared copy-drawer and Stop tests counted once). The first three are the direct preview regressions; the other eight in the first group are the ordinary/Exit controls.

```text
modpack_import::preview::tests::picker_versions_preserve_exact_detail_and_never_install
modpack_import::preview::tests::abandoned_inspection_cannot_settle_the_replacement
modpack_import::preview::tests::shortcuts::shortcut_step_back_restores_named_opener_unless_focus_moved
modpack_import::tests::add_game_picker_review_and_done_use_the_same_import_session
modpack_import::tests::unreadable_replacement_displays_attempted_path_and_keeps_editor_ownership
modpack_import::tests::stop_retains_the_draft_and_success_wins_the_cancellation_race
modpack_import::tests::a_resumed_instance_starts_from_its_saved_catalog_name
modpack_import::tests::retry_before_catalog_creation_inspects_the_selected_archive
modpack_import::tests::committed_plain_pack_keeps_its_saved_target_after_failure
modpack_import::tests::retrying_a_moved_archive_keeps_the_name_draft
modpack_import::tests::copy_drawer_pack_switch_returns_to_the_same_creation_session
transitions::navigation_tests::setup_choice_shares_game_title_and_keyboard_exit_retains_the_draft
game_wizard::tests::leaving_a_changed_game_confirms_discard_and_untouched_game_does_not
modpack_import::tests::back_to_sources_keeps_the_first_run_parent_protected_on_quit
modpack_import::tests::first_run_pack_shortcut_restores_the_same_custom_draft_after_cancel_and_done
modpack_import::tests::directory_import_moves_to_the_wizard_without_reopening_a_closed_drawer
game_wizard::tests::submitting_a_new_instance_saves_all_settings_without_mutating_the_selected_instance
interaction_tests::clean_setup_save_vetoes_close_and_quit_until_committed
interaction_tests::native_close_confirms_a_changed_game_draft
interaction_tests::application_quit_confirms_the_current_draft_and_ignores_a_stale_confirmation
authentication::tests::a_save_in_flight_refuses_every_exit_and_keeps_the_parent_game_draft
tests::monitoring_interruption_preserves_the_session_and_explicit_stop_is_separate
tests::reopened_ui_restores_session_and_ignores_an_old_handoff_after_exit
```

**`block-launcher`: 15 exact selectors** from its independent source gate; **38 unique package-qualified selectors** across the two crates.

```text
modpack::archive::tests::versions::repacking_changes_identity_but_not_version_mapping
modpack::archive::tests::versions::invalid_singleton_is_reviewable_but_never_a_manual_target
modpack::archive::tests::versions::standard_marker_preempts_a_plain_version_tree
modpack::archive::tests::versions::fresh::ordinary_returns_the_complete_creation_inspection
modpack::archive::tests::versions::fresh::plans_keep_exact_keys_and_the_blocked_sibling
modpack::archive::tests::versions::fresh::cancelled_fresh_offer_returns_no_result
modpack::archive::tests::versions::batch_review_keeps_admitted_profiles_after_offer_replacement
modpack::archive::tests::versions::singular_copy_rechecks_exact_bytes_not_just_the_profile_declaration
modpack::archive::tests::cancellation_after_successful_admission_leaves_no_extraction_directory
modpack::descriptor::tests::staging_publishes_schema_one_metadata_without_urls
modpack::descriptor::tests::failed_or_cancelled_staging_never_overwrites_metadata
library::pack_tests::create_pack_publishes_one_instance_and_resumes_the_same_operation
library::pack_tests::create_plain_uses_only_permitted_mod_evidence
library::pack_tests::legacy_plain_retry_uses_original_staged_bytes_only
library::pack_tests::changed_version_source_is_rejected_before_creation_or_install_effects
```

The stale-inspection UI test drives owner methods and late messages, not an async cancellation race; the no-install picker test checks dispatch, fixture bytes and temporary-root sentinel/entry counts, not an OS write trace. The launcher replacement witness exercises shared review finish, not public-entry open counts; the pre-cancel witness does not time concurrent cancellation. Separate native Linux ARM64 and Windows AMD64 evidence remains necessary at 360×720: real hit testing and keyboard focus, normal motion, actual title Exit from both preview-detail shortcut contexts (not clicked there by the GPUI test), root/singleton source returns, painted CJK and native accessibility, and OS close/quit with pending/settled Save and accepted-child survival. No platform interaction, including macOS, is certified here.

Only this note was written, via `apply_patch`. No builds, tests, lint, source changes or exports, copies/patch files, additional checkout, Git writes, remotes/lazy fetch, host actions, private data, exploit reproduction, denied-operation workaround, plan/ledger changes or child tasks.
