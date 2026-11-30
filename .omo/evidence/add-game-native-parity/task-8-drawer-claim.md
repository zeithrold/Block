# Row 8 — existing Import Games DataPolicy Drawer

**Verdict: PASS for the independently deliverable DataPolicy slice in the
GPUI test harness; not a full row 8 or native-desktop acceptance claim.**
November 27, 2026; Darwin arm64; existing Block checkout only.

## Contract and result

- **Escape / ×:** before the fix, the radio action immediately wrote into the
  parent import selections. Dismissing the sheet therefore kept an unapplied
  policy. The field now stages that edit locally. Escape and the rendered
  `drawer-close` both dismiss the existing sheet, return the exact invoking
  `FocusHandle`, and discard the edit. Reopening through `open_import_games`,
  selecting `import-view-OfficialLauncher`, and inspecting `import-data-one`
  shows the last applied Shared choice after either dismissal. The Isolated
  radio was actually checked before each dismissal.
- **Back / Apply:** `import-header-back` pops the child and restores focus to the
  original `import-data-one` control. It retains a changed choice as
  *unconfirmed* for the existing source-switch workflow. The protected
  first-run test explicitly uses Select → Back → Back → switch sources and
  requires the Shared policy and its exact directory to survive. Apply
  (`import-policy-done`) resolves the current candidate/path, saves and confirms
  the selection, pops the child, and restores the same row focus; changing
  policy does not check an unchecked import candidate.
- **Normal motion:** the production layout's `import-list-content` and
  `import-policy-instance-name` show opposite movement after entry (100 ms).
  Clicking Back mid-entry reverses the child's direction (40 ms), returns
  focus to `import-data-one`, and pressing Enter there before settlement
  re-enters from the same horizontal offset (within 1 px), then moves toward
  the child at the next 40 ms frame. The settled list returns to its original
  bounds. No Drawer layer or 280 ms DrawerPages track change was needed.
- **Reduced motion:** the real rendered parent/child selectors disappear on
  switching in either direction, including immediate keyboard re-entry,
  without advancing the clock. Escape/× remove the sheet without a motion
  wait. The exact DrawerPages unit test additionally checks that enabling
  reduced motion during an in-flight reversal snaps and leaves no pending slide.

## Command evidence

Final watcher exited **0**. Each row is `cargo test --locked -p block-ui --lib`
followed by the arguments below.

| Arguments | Exact result |
| --- | --- |
| `import_games` | `ok. 12 passed; 0 failed; 0 ignored; 0 measured; 626 filtered out; finished in 0.29s` |
| `drawer::tests::import_data_mode_keeps_unchecked_selection_and_restores_focus -- --exact` | `ok. 1 passed; 0 failed; 0 ignored; 0 measured; 637 filtered out; finished in 0.13s` |
| `drawer::tests::import_policy_pages_slide_in_both_directions -- --exact` | `ok. 1 passed; 0 failed; 0 ignored; 0 measured; 637 filtered out; finished in 0.13s` |
| `drawer::tests::import_header_keyboard_back_and_close_preserve_dismissal_policy -- --exact` | `ok. 1 passed; 0 failed; 0 ignored; 0 measured; 637 filtered out; finished in 0.05s` |
| `drawer_page::tests::back_and_reentry_reverse_from_the_current_offset -- --exact` | `ok. 1 passed; 0 failed; 0 ignored; 0 measured; 637 filtered out; finished in 0.00s` |
| `first_run_tests::import_policy_choice_survives_switching_sources -- --exact` | `ok. 1 passed; 0 failed; 0 ignored; 0 measured; 637 filtered out; finished in 0.09s` |

Red proof: temporarily restoring the original immediate write in the radio
handler (leaving the same field test and all protected files untouched) made
the exact field test fail with `dismissing without Apply must preserve the last
applied policy (Escape=true)`: `FAILED. 0 passed; 1 failed; 0 ignored; 0
measured; 637 filtered out; finished in 0.13s`, exit 101. The mutation was
removed before the final run. The earlier experiment that discarded on Back
also failed the protected source-switch test, so that is not the chosen contract.
An initial exact-filter attempt ran zero tests with incorrect `overlays::`
prefixes; the table uses Cargo's registered names.

Targeted `rustfmt --edition 2024 --check --config skip_children=true` and
`GIT_MASTER=1 git diff --check` exited 0. The programming skill's
`check-test-junk.ts` reported `check-test-junk: no findings`. Cargo reported the
pre-existing unused `AppContext` import in `navigation/shell.rs`; not changed.
The Rust LSP did not return usable diagnostics; locked Cargo compiled the
actual test binary.

## Nine-class test review

| Class | Review |
| --- | --- |
| Cannot fail | Dismissal assertion went red on the owner mutation; motion tests compare independently measured successive bounds. |
| Change certificate | Assertions observe rendered motion, checked policy, reopening, and focus, not the implementation of a draft. |
| Mock echo | Seeded discovery supplies input only; actual GPUI controls and dispatch supply results. |
| Implementation mirror | New checks use painted bounds, accessible nodes, or actual `FocusHandle` identity, not the draft field. |
| Prose pin | No document checks; accessible labels are runtime policy-state outputs resolved through locale keys. |
| Copied inventory | No mirrored inventory. |
| Source grep | No source-reading assertions. |
| Duplicate contract | Existing field and motion tests were extended, not copied. Actual route/hit targets and focus cover wiring the existing track unit case cannot. |
| Layer replay | One real Import Games consumer of the track; no sibling wrappers replayed. |

Also no test-only seams, fabricated postconditions, capability flags or
action transcripts as oracles. Only `games/import_games.rs` and its existing
GPUI tests in `overlays/drawer_tests.rs` changed. The two pre-existing large
owners are 2,096 and 1,589 nonblank/non-comment lines; no structural split was
attempted because the user limited scope and asked to keep shared shell
semantics. No protected source or test hunks were edited.

## Boundaries and teardown

No quick read-only discovery/details/Java-reason/pre-import-confirmation pages
or original Tag route were implemented; their future child-Escape-pop contract
is not the current DataPolicy full-sheet Escape. No AppBar or PageSpec changes,
first-run entry or pending-pack continuation changes, name/settings field
pages, ActionRow changes, or archived row-2 APIs. No physical desktop/capture
or remote use. Linux ARM64 and Windows AMD64 native acceptance, real-rate
recording, hardware focus and full `just check` were not performed; the
macOS GPUI harness is not evidence of any of those.

No manual temporary source directory, worktree, standalone fixture, capture,
or log was created. Import owner tests use scoped `TempDir` fixtures; normal
Cargo target artifacts remain in the existing checkout. All launched test
watchers exited. Each sleep inhibitor was command-bound with `caffeinate -i`;
the final task-specific process check returned no match. No permanent power
settings or other sessions' inhibitors were touched. Nothing staged,
committed, pushed, or cleaned from the shared working tree.
