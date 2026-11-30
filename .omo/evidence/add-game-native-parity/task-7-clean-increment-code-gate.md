# Row 7 — independent clean-increment source gate

**APPROVE — source only** for the exact **56 hunks in 14 tracked paths** on H `4b3b845fc7da39ed162ef666538d3b10784df395` (*Define import review data and source identity*, tree `767b29069f878653dd4a91b81ac7ac58376a841c`). **Block the H-only ZIP extension**: the extra hunk and test file apply cleanly, but the test imports a launcher API absent from H. **Approve that test-only extension at source scope with the exact independently approved Row 3 launcher selection**; Row 3 desktop and Row 8 navigation are not prerequisites. This neither closes Row 7 nor constitutes permission to materialize a selection, compile, test, or access a QA host.

## Independent byte proof

Read the full Row 7 preflight and used its coordinates and hashes as recipe and comparison oracle, not as proof. Did not consult `st_01a22221`, its transcript or its results. Read H blobs with `cat-file`, checked modes with `ls-tree`, and parsed local `diff --no-color --no-ext-diff --no-textconv --full-index -U3 H -- <path>`. For every selected hunk both declared line counts matched, the complete old image matched at exactly one whole-line offset at the specified H coordinate, and selected old intervals did not overlap. Recomputed postimage offsets on the selected-only stream, then checked and reversed each replacement in descending order. **56/56 forward and inverse; 14/14 endpoint hashes matched; 14/14 entire H blobs restored.** All 14 entries remain `100644`. The selected H2702 Quilt insertion, including its separator, independently matches lint-gate postimage `32389a44b474a0cdb86f377effeebf8ba94a062266893c98204730e479e5aec5`.

Canonical digests below hash path-sorted LF-terminated `digest␠␠checkout-relative path` records; they are not Git trees, artifacts, or executable identities.

| Scoped endpoint | Paths | SHA-256 |
|---|---:|---|
| H witness on the Row 7 paths | 14 | `90f79687a9b17a1b1bf065c870c860583ad3564a6798ad1eb23db82bd99f6cd6` |
| Standalone Row 7 | 14 | `2fef181b947c3ab26802ee827fbabc246c3bbd67c7d338bf582cdbfd0c1a68d5` |
| Row 7 including ZIP test/wiring, **not closed alone** | 15 | `b69f3f14f46dda1947740449fd76c6cb4ba5d42615db7844cc8aa0f2ef6c2565` |
| Row 7 including ZIP test/wiring plus approved Row 3 **launcher** | 42 | `cbd9f4cdfc6ffb86c8162e2a1931d3f83b6c1a8c0fb031d92106bfac80b3a2b3` |

## Ownership and regression boundaries

- **Provider/catalog:** Vanilla bypasses loader fetching. The selected Fabric v2 and Quilt v3 paths retain per-game routing and provider-side ordering; `Some(true)`, `Some(false)`, and `None` remain distinct. Forge reads compatible official Maven builds and resolves separate promotions to an exact compatible build, with only the narrow historical branch aliases. No absent promoted final is replaced by a lone prerelease; equal bases rank final ahead of numeric prereleases. NeoForge retains Maven and the historical 1.20.1 artifact. `Engine::wizard_forge_catalog` makes promotions optional without dropping the build list. Wizard acceptance checks the current request/game/loader; only explicit stable builds auto-select, a delisted pin is not silently retained, and filtering neither recomputes Latest/Recommended nor substitutes a badge on the last visible item. The component checkpoint restores builds and evidence together. `VersionEntry.release_time` already comes separately from update `time` at H; the selected Version page reads the release date. The mounted date test distinguishes the two dates; its name is not evidence of additional count assertions.
- **Shared contract:** H `grep` audited the `LoaderVersion`/`LoaderCatalog` literal owners: the three provider files, wizard and its tests, pack owner and fixture literals, selector fixture and runtime scenarios. The selection covers them, including the non-primary scenario literals. Pack preview labeling uses only explicit false, never unknown, and H's ordinary `LoaderVersions` routing remains pack-first. The wizard-specific Forge result does not require the typed pack worker, a `runtime/events.rs` edit, locale changes, manifest changes, or manifest/lock updates.
- **Preset:** First-run Recommended label and fresh action share fixed Vanilla `26.3`. Existing open drafts are kept; loading, eligible alternatives, failed and snapshots-only catalog evidence cannot choose the preset. This does not bypass availability, validation, architecture, or installation checks. First-run Quick Import destination/presentation, discovery/overview, Quick Details copy and fixture reflow do not belong.
- **Recents:** Serde-defaulted `[preferences].recent_minecraft_versions` is preserved on other preference saves. `record_created_version` moves the pin to the front, deduplicates and keeps three. Only completed successful setup-save or ordinary managed-game installation invokes it, not early `Created`, browsing, cancel or either import worker. The setup regression reloads disk after the fourth successful save and a duplicate, then checks pre-cancel and invalid-save controls. The mixed registration regression uses H's real reviewed discovery candidate and checks two actual registrations, two rejections, and unchanged ordered history after reload; H already supplies the reviewed-registration contract and fixture. `engine.rs` H3053 is fixture formatting only, not a dependency. Neither registration result proves successful ZIP behavior.

## ZIP error witness and launcher prerequisite

Independently replayed the approved Row 3 launcher recipe (`task-3-clean-launcher-increment-{preflight,code-gate}.md`): 118 zero-context tracked edits on 15 paths and 12 checked addition windows. Each endpoint, the 15 reversed H blobs and 12 absent base paths, and the selected/base aggregate hashes matched (`e8e36b34fddbfd776de57cb77f0b3ed78dac2ede468f7e85264958385090aa5c` / `27e6bd73ab2dd05d58abc5f22656e7ef1e58d8bc373720221f7ad8aa0ff0d980`). The added Row 7 module `crates/block-ui/src/runtime/engine_pack_tests.rs` is absent at H and untracked in the index; its entire donor hash is `da80288b375812e2a21118743ea65a7bf9ccab82d5eb48e04c2ee07cd88f1a79`. It travels with `engine.rs` H2179 only (U0 #13, test-only module declaration); all eight selected engine hunks with that wiring reverse to H and the selected engine hashes to `b280454c5c1a8d4827da0df7ee3ab6bc158e94f00386fe4a728f6b90bb927433`.

The test calls `inspect_for_creation` before it constructs the engine fixture. H has no launcher definition or export (`git grep` at H returned no match). The independently reconstructed launcher endpoint exports it in `modpack/mod.rs:25`, resolves it in `archive.rs:422–437` via the admitted session and `inspect_existing`, and checks `PackInspection::require_ordinary` at `modpack/mod.rs:141–148`. The marked CurseForge offer uses the ordinary route (`candidate: None`); combining only a wrapper or changing the test to H's `inspect` would not preserve the tested admission contract. The selected Library revalidates the staged descriptor and takes the required-ID error before preparation/target installation (`library.rs:265–304`). H-based Row 7 supplies `Engine::install_pack`, `tests::fixture_engine`, ordinary request types, and the preferences writer/reader. The test drives that real engine directly and asserts a single matching `PackCreated`, exact terminal error, staged override and descriptor evidence, Pending pack / Failed target and unchanged disk order. No typed `PackInspected`, preview or navigation path is used.

The old H `library::pack_tests::curseforge_without_selected_ids_completes_the_real_install_offline` (`library/pack_tests.rs:1286`) is not a new Row 7 edit. Its separate launcher-only receipt reaches Ready through a private offline transport; it does not instantiate the desktop engine or read desktop recents. **Actual successful ordinary desktop ZIP installation with unchanged ordered recents remains unverified, not failed.**

## Exact overlap with the previously reviewed 44 paths

The intersection is **four paths**, all in `crates/block-ui/src`; none in the launcher cut. Independently mapped each H-relative U3 selection to U0 ordinals, reconstructed the existing approved endpoint on each shared path and matched its digest, then replayed the de-duplicated union and reversed it to H. U0 ordinals are one-based in H→donor order.

| UI path | Row 7 | Previously reviewed | Exact shared edit |
|---|---|---|---|
| `games/game_wizard.rs` | #1–9, #11–16 | Row 3 desktop #10 (Preview rail) | None |
| `games/game_wizard_tests.rs` | #1, #7–9, #11–13 | Row 8 #1–6, #10 (navigation / pending Save) | **#1 only**: `use anyhow::Context as _;` inserted after H line 2 (U3 old start 1). Both the current Quilt witness and navigation tests use it; compose once. |
| `games/modpack_import.rs` | #21, #26–27, #34–35 | Row 8 #11–12, #30–33; Row 3 desktop #1–10, #13–20, #22–25, #28–29, #36–41 | None |
| `runtime/engine.rs` | #8–12, #15–18 | Row 3 desktop #1–7 | None; ZIP wiring #13 is also disjoint. Exclude #14 fixture formatting even if wiring is included. |

No second import overlap. Four-path union digest `75b5089a2ea1cc981412c0e699ab74db31adb39aa5662d4ce9e51c8daeea1695`; this is an overlap proof, not broad runtime or source-materialization approval for the previously reviewed 44. The union has 54 distinct paths with standalone Row 7 (55 including ZIP module). Do not replace shared files wholesale.

## Eventual verification — not run

For a separately authorized exact composition, verify the chosen manifest, H everywhere else, and the resulting executable identity. Run locked/offline checks for both packages including test targets, plus strict production/test-target Clippy, then exact library tests (`cargo test --locked --offline -p <package> --lib -- <selector> --exact`) with terminal exits and matched/pass/fail/ignored counts. No mixed-tree pass, zero matches, filtered-away terminal summary, or denied run counts. The focused selectors below are the standalone Row 7 run; the previous Row 3 and Row 8 gates retain their own selectors if their desktop/navigation scope is being verified, not as dependencies of Row 7.

**`block-launcher` — provider and compatibility witnesses**

```text
install::fabric::tests::matching_loader_list_keeps_stable_and_prerelease_builds
install::fabric::tests::catalog_distinguishes_unreported_stability_from_an_explicit_preview
install::fabric::tests::unordered_quilt_catalog_ranks_prereleases_without_inventing_stability
install::forge::tests::version_coordinates_preserve_legacy_branch_suffixes_and_bind_exact_game
install::forge::tests::catalog_filters_sorts_deduplicates_and_replays_offline_without_changing_coordinates
install::forge::tests::promotions_resolve_only_existing_exact_game_coordinates
install::forge::tests::absent_promoted_final_is_not_replaced_by_a_lone_preview
install::forge::tests::equal_forge_bases_rank_final_then_numeric_prereleases
install::neoforge::tests::official_version_numbers_bind_releases_snapshots_and_historical_builds_to_the_right_game
install::neoforge::tests::catalog_filters_numeric_builds_game_patches_snapshots_and_historical_artifacts
```

**`block-ui` — direct witnesses and touched shared consumers**

```text
first_run_tests::quick_preset_is_available_while_the_catalog_loads
first_run_tests::recommended_game_prefills_the_same_fixed_version_after_any_catalog_result
first_run_tests::recommended_setup_prefills_without_replacing_an_open_draft
game_wizard::tests::exact_version_metadata_and_filtered_result_count_never_guess_a_release_type
game_wizard::tests::forge_badges_keep_their_full_catalog_meaning_under_search
game_wizard::tests::quilt_setup_labels_explicit_preview_but_keeps_an_unknown_build_unqualified
game_wizard::tests::component_cancel_restores_values_and_done_only_commits_the_local_draft
game_wizard::tests::changing_minecraft_keeps_the_loader_but_cancels_old_mappings_and_rejects_late_results
game_wizard::tests::loader_empty_error_retry_and_delisted_build_states_cannot_be_committed_as_vanilla
engine::tests::game_wizard_reloads_only_the_three_most_recent_successful_setup_versions
engine::tests::game_wizard_imports_commit_independently_without_changing_recent_versions
appearance::tests::preferences_survive_replacement_and_reject_corruption
appearance::tests::legacy_settings_gain_defaults_and_invalid_drafts_preserve_saved_preferences
modpack_import::tests::a_modded_target_requires_an_explicit_build
modpack_import::tests::a_version_or_loader_change_drops_the_previous_build
modpack_import::tests::a_stale_loader_response_is_ignored
select::tests::catalogs::long_loader_build_list_scrolls_and_chooses_its_last_build
scenarios::tests::loader_fixtures_keep_empty_catalog_separate_from_search_empty
```

**ZIP extension only:** add `block-ui` selector `engine::pack_tests::ordinary_zip_admission_preserves_recents_when_required_file_is_unavailable` to the exact Row 7 + launcher composition. Use the Row 3 launcher gate's 15 selectors for any fresh validation of that prerequisite; keep the existing launcher Ready selector a separately labeled positive control, not a recents pass.

**Native acceptance is separate.** Source, prior mounted GPUI and historical Linux preset evidence do not establish populated-catalog native behavior on the clean composition. Verify affected UI on Linux ARM64 and Windows AMD64: fixed preset with loading/refresh/unavailable catalogs, draft preservation, real release date, and full-catalog badge meanings after filtering, stale results and cancel. For the outstanding ZIP success claim, under separate authorization use the ordinary picker → review → Start → Complete → Done, an owned disposable root with three distinct persisted recents, and a supported target absent from the original array. Require matching genuine terminal success, durable attachment and target Ready for the saved instance, and a fresh disk read of the exact original ordered array; neither injected completion nor the private Library transport substitutes for that observation. No runtime acceptance is carried forward to these exact bytes.

## Isolation and teardown

All Git commands were local, read-only, with `GIT_MASTER=1`, `GIT_NO_LAZY_FETCH=1`, `GIT_OPTIONAL_LOCKS=0`, `GIT_NO_REPLACE_OBJECTS=1` and `core.fsmonitor=false`; transport protocols were disabled. HEAD matched H, staged paths were empty, and the locally measured mixed tracked binary-diff digest `c2293327a6f2ab16e7e4adec057454f82b25a27cee66f5a8f9c06784b9307925` stayed unchanged across this gate. That whole-tree diagnostic is not the preflight's global digest or an approval of unrelated dirty bytes; selected hashes, overlap hashes and ZIP donor were checked separately.

Task-owned `/usr/bin/caffeinate -i -t 600` PID `2505` (parent `2504`) was terminated and reaped with status `-15`. `ps` returned 1 with no PID row; `pmset -g assertions` returned 0 with no owned assertion. Only this receipt was authored, via `apply_patch`; no build, test, lint, checkout, Git write, patch/source export, host access, bypass, private data access, exploit work, goal, child, or plan/ledger edit.
