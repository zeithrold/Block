# Row 8 — scoped navigation repair, 2026-11-27

**DoneClaim: shared Add Game route, AppBar and draft-return increment only.**
Darwin arm64, existing Block checkout, `main`, HEAD
`97f62126e1513c2399c0ab9224a63db456d20f25`. Not full row 8 or native acceptance.

## Decision and scope

The setup choice route now presents the GameWizard PageSpec and wizard layout;
the page host renders the existing choice body even without an instance form.
Overview remains FirstRun. The existing first-run entry caller already chooses
the import Drawer only on a positive game count at click time; no scan, preset,
ActionRow, or setup source/test hunk needed changing. Recommended, Custom,
import pack and import games remain real controls. A retained form is not a
reason to display its editor instead of the choice page.

The left chevron steps back. The centered title and down chevron form one
native button for leaving the task. Exit does not dispatch source-return.
From an in-task pack shortcut Back reopens the actual source Drawer; Exit
leaves Add Game. From a shortcut borrowing the first-run draft, Back restores
the source and Exit restores the original form and wizard to Overview.
Ordinary first-run Exit retains the live game draft. Discarding a changed
shortcut pack review is distinct from retaining its parent. Existing completed
pack selection, native-close/quit confirmation and interruptible pack Stop
are not treated as atomic game creation. No change to authentication or
supervisor ownership, downloads permissions or persistence. No task-11 page,
row-2 API, new import UI, source scanning or field-Drawer redesign.

## Discriminating observations

- Reused the **post-rollback** baseline in `task-8-navigation-claim.md`: previously
  the 360×720 wizard had to go back to Sources to expose Exit. The revised
  `leaving_a_changed_game_confirms_discard_and_untouched_game_does_not` clicks
  Back on Setup, observes Sources within the same task, re-enters Setup and
  clicks Exit directly. Clean and explicitly confirmed dirty exits restore the
  exact invoking Instances detail entry. Stay preserves the edited name.
- That test measures the rendered text label, not the available flex slot:
  center **x=180 px**, window chrome **56 px**. The new
  `setup_choice_shares_game_title_and_keyboard_exit_retains_the_draft` also
  gets x=180 on the asymmetric first-run layout. With normal harness motion,
  the underline has intermediate width after 150 ms and reaches the text
  width; Tab reaches the title button and Enter returns to Overview with the
  same form entity. This is not a recording or physical drag test.
- `copy_drawer_pack_switch_returns_to_the_same_creation_session` opens the
  directory Drawer, dispatches the production pack Open action (the current
  sheet has no pack row), then clicks the actual Back and Exit controls in
  separate visits. Back restores the same form in its Drawer; dirty Exit →
  Stay leaves the pack active; Exit → Discard leaves neither form nor Drawer.
  `back_to_sources_keeps_the_first_run_parent_protected_on_quit` observes
  the held parent; Back returns to Choice, Exit on re-entry returns to
  Overview with that same entity. Quit still confirms. Existing tests exercise
  completed pack, native-close, pending picker, and late discovery paths.
- `submitting_a_new_instance_saves_all_settings_without_mutating_the_selected_instance`
  dispatches a real engine-backed setup Save, observes a busy pending creation,
  then dispatches both commands before result delivery. Neither leaves Setup nor
  opens a dialog; the existing catalog assertions still check the saved result.

## Commands and artifact

Pre-edit inspection included `GIT_MASTER=1 git status --short --branch`,
`GIT_MASTER=1 git rev-parse HEAD`, and
`GIT_MASTER=1 git diff -U1 HEAD -- crates/block-ui/src/{navigation,setup/first_run*,games/modpack_import.rs,games/game_wizard_tests.rs,controls/action_list.rs}`.
Compared with `task-7-gate-attempt-2.md`. Protected pack hunks at HEAD lines
1456, 2388–2395, 5472 and 5487 and wizard-test catalog/loader fixtures are
outside the changes. No user-hunk collision was found. Only the four named
navigation owners, navigation tests, pack shortcut owner/tests, and two wizard
tests were edited. Formatting was limited to initially clean navigation files:
`rustfmt --edition 2024 --config skip_children=true crates/block-ui/src/navigation/{actions,navigation,page_host,shell,navigation_tests}.rs`.

Final monitor command (exit 0; all Cargo runs exit 0):

```sh
rc=0; for f in navigation first_run game_wizard modpack_import chrome authentication import_games list_to_detail_moves_one_body_and_keeps_chrome_and_native_bounds submitting_a_new_instance_saves_all_settings_without_mutating_the_selected_instance; do CARGO_NET_OFFLINE=true caffeinate -i cargo test --locked -p block-ui --lib "$f" || rc=1; done; exit "$rc"
```

| Filter (in command order) | Passed | Filtered |
|---|---:|---:|
| navigation | 30 | 607 |
| first_run | 60 | 577 |
| game_wizard | 63 | 574 |
| modpack_import | 60 | 577 |
| chrome | 6 | 631 |
| authentication | 32 | 605 |
| import_games | 12 | 625 |
| list_to_detail… | 1 | 636 |
| submitting_a_new_instance… | 1 | 636 |

No failures or ignored tests in these final runs. Filters overlap.
`shasum -a 256 target/debug/deps/block_ui-af39e810bb0cc18e`:
`7a7023ded1964c353f255c4d4218f5b86f2f847c662f8d7029ddf5f60dfea4eb`
(test executable, **not** a launched product binary).
`GIT_MASTER=1 git diff --check HEAD -- crates/block-ui/src/{navigation,games/modpack_import.rs,games/game_wizard_tests.rs}` passed;
`GIT_MASTER=1 git diff --cached --stat` empty.

During iteration the same Cargo command prefix ran filters `navigation`,
`first_run`, `modpack_import`, `game_wizard`, `leaving_a_changed_game`,
`copy_drawer_pack_switch_returns_to_the_same_creation_session` and
`setup_choice_shares_game_title`. Initial compile caught a missing snapshot
field; keyed component state removed that dependency. A debug assertion caught
a second hover listener on a native button; its non-focusable wrapper now owns
decoration hover. Earlier pack expectations conflated Cancel/Back/Exit;
the changed tests assert the actual destinations. A spurious Stop/focus
change from a non-actionable WizardBack was fixed. The first-run keyboard
test failed until Back explicitly restored focus to the live shell.
Editor LSP timed out on some edits; final compiling Cargo tests, not LSP
messages, supply the type/build result. No `just check` or workspace-wide lint claim.

## Nine dispositions

| Class | Disposition |
|---|---|
| malformed_input | No new parser. Existing invalid draft/pack tests ran; no new archive validation claim. |
| prompt_injection | N/A: typed native actions, no prompt execution. |
| cancel_resume | Dirty Stay and explicit Discard, shortcut source return, retained setup draft, held parent entity and terminal pack completion exercised. |
| stale_state | Pending creation rejects both dispatches; existing pack request/late picker and first-run late-discovery suites passed. No new restart or persistent resume path. |
| dirty_worktree | Shared siblings compared against HEAD and row 7 gate; no setup, ActionRow, engine, launcher, locale, manifest, or lockfile edit. Index untouched. |
| hung_or_long_commands | Cargo monitors terminated; `caffeinate -i` lifetime bounded by each child. No task-owned temp root, running app, or persistent process. Shared Cargo cache retained. |
| flaky_tests | Focus failure reproduced on the actual key path and fixed by restoring focus. Focused checks and final suites passed; no flake-rate claim. |
| misleading_success_output | Nonzero test counts and actual geometry/actions reported; no screenshot, desktop, supervisor lifecycle or full row acceptance inferred. |
| repeated_interruptions | Repeated pack entry, Back/re-entry/Exit/Stay/Exit/Discard, duplicate Save and blocked navigation exercised; not OS process kill/restart evidence. |

**Boundaries:** no native macOS, Linux ARM64 or Windows AMD64 input, capture,
or physical window-drag evidence. No alternate tool/host, permission change,
delegation, additional checkout, staging, commit or push. The plan’s remaining
Drawer, later-page and desktop requirements remain open. Kept existing large
file owners rather than splitting protected modules: nonblank/non-comment
counts under the skill’s filter are actions 1476, navigation 527, shell 1817,
navigation tests 440, pack 5794 and wizard tests 3151. Page host is 205;
split by layout ownership if it grows further.
