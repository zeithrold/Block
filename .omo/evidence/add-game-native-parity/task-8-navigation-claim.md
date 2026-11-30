# Row 8 navigation/AppBar — blocked before product edits

`ESCALATE: deep-high`. No `DoneClaim`. Existing Block checkout, Darwin arm64,
November 27, 2026, HEAD `97f6212`, including incidental sibling worktree changes.

## Shared decision that blocks the increment

Row 8 specifies one-step Back and whole-task Exit. On the usual new-game
path they are separable, but there are two pack shortcut return contracts.
`games/modpack_import.rs::open_pack_import` (around line 795) can enter a pack
from the directory Drawer **inside an already active Add Game task** and record
`source_drawer_kind`. `return_from_pack_shortcut` (932–969) can return to that
same task and reopen the Drawer, or restore a separately held first-run draft
and its original stage. The existing title-bar exit selector in
`navigation/shell.rs::wizard_exit_action` (373–386) chooses `CancelForm` for
the source-Drawer case; both that action and first-run Back can call the
shortcut return through `navigation/actions.rs`. Reusing that close for
whole-task Exit can therefore leave Add Game open. Bypassing shortcut return
can instead discard or strand a draft owned by the pack/first-run callers.

The alternatives are (1) make the shortcut's source return the one-step Back
destination, then define whole-task Exit as returning to the browser or
setup overview with explicit draft transfer/discard semantics, or (2) retain
shortcut-specific source return as an explicit exception to whole-task Exit.
Option 1 changes the contract between navigation and
`games/modpack_import.rs`, including the first-run held-draft behavior.
Option 2 needs a product exception, not a silent alias. The ordinary
first-run exit explicitly retains its draft, while native window close
confirms loss; making both exits destructive would be an incorrect shortcut.

There is also a distinct first-run entry boundary: `setup/first_run.rs`
`handle_first_run(Action::Game)` still chooses the existing Drawer or
`enter_setup_game_choice`; `Recommended`/`Custom` enter the wizard later.
`PageSpec` already maps `Task::GameWizard` to the shared page once entered;
merely mapping `GameChoice` to that page bypasses its body and may leave the
wizard host with no instance form. Switching initial entry itself requires
the excluded caller. Do not confuse shared title/task identity with that
caller migration.

The requested title-click/underline motion is a preservation constraint,
but no such native affordance was found in this checkout's `shell.rs`:
`window-title` (513 onward) is a truncating text child in a draggable flex
slot; `task-close` is separate. The existing dashed inline action belongs to
a different control. No title-click, keyboard activation, hover-motion,
window-drag, or centering acceptance is claimed.

## Pre-edit GPUI harness evidence (before row 2 rollback)

All commands below were `cargo test --locked -p block-ui --lib <filter>`.
They ran before any product edit. These are GPUI harness results, not native
desktop captures or hardware input.

| Filter | Result | What was observed |
|---|---:|---|
| `navigation` | 29 passed | Existing navigation/route baseline. |
| `first_run` | 60 passed | Existing setup/lifecycle baseline. |
| `modpack_import` | 60 passed | Existing pack transitions, shortcut return, and dirty/native-close baseline. |
| `chrome` | 6 passed | Existing chrome-related baseline, not centered-title proof. |
| `game_wizard_tests` | 0 selected | Invalid module filter; no evidence counted. Corrected below with an exact test name. |
| `leaving_a_changed_game_confirms_discard_and_untouched_game_does_not` | 1 passed | At 360×720, rendered `task-close` is absent on Setup; real harness click on footer Back reveals it. Closing preserves the prior Instances detail route; dirty flow clicks Stay, checks actual draft name, then confirms discard. This reproduces the current split-across-pages behavior. |
| `list_to_detail_moves_one_body_and_keeps_chrome_and_native_bounds` | 1 passed | At 360×720, rendered chrome bounds remain unchanged during detail motion and detail starts at the configured 56 px chrome edge. This is unrelated browser geometry, not centered Add Game title evidence. |
| `finishing_first_run_confirms_a_changed_retained_game_draft` | 1 passed | Harness clicks setup entry, Custom and `task-close`; asserts Overview with the form retained. Continue raises dirty confirmation; Stay retains the edited form value. |

No post-implementation checks because no product change was made. Native macOS
locked-screen input/capture was not attempted or retried; no permission
workaround, substitute screenshot, remote access, or Linux ARM64/Windows
AMD64 native acceptance.

## Post-rollback scope check

At `97f6212`, `git diff --exit-code HEAD` over the launcher manifests,
lockfile, launcher game import/modpack paths, navigation, and overlays exited
0; no untracked entries were reported in launcher game import/modpack,
navigation, or overlays. Navigation has no references to the rolled-back
directory review API/status symbols. The index is empty. First-run source and
tests, `controls/action_list.rs`, and `runtime/engine.rs` still have unrelated
worktree changes; this task did not edit them. The `modpack_import.rs` sibling
diff does not touch the shortcut-return path that causes the blocker. The
blocker is an existing UI route/draft contract, not a dependency on row 2;
resolving the first-run entry caller or altering the pack return contract
would still exceed this increment's scope.

### Final locked runs on the post-rollback checkout

All used `cargo test --locked -p block-ui --lib <filter>`, Darwin arm64.
Counts can overlap. Each command and the monitor exited 0.

| Filter | Passed | Failed | Ignored | Filtered out |
|---|---:|---:|---:|---:|
| `navigation` | 29 | 0 | 0 | 607 |
| `first_run` | 60 | 0 | 0 | 576 |
| `game_wizard::tests` | 56 | 0 | 0 | 580 |
| `chrome` | 6 | 0 | 0 | 630 |
| `modpack_import` | 60 | 0 | 0 | 576 |
| `list_to_detail_moves_one_body_and_keeps_chrome_and_native_bounds` | 1 | 0 | 0 | 635 |

The wizard filter includes the 360×720 Back/close/dirty-draft click
reproduction. The final single-test filter checks rendered browser chrome
geometry at 360×720 with the 56 px content edge. These remain unchanged
GPUI harness results, not acceptance of a centered title or new routing.

## UltraQA dispositions

| Class | Disposition |
|---|---|
| `malformed_input` | Not exercised for a new AppBar. No new parsing path. |
| `prompt_injection` | N/A: native navigation and pre-existing fixtures execute no prompt. |
| `cancel_resume` | Baseline GPUI exercised dirty Stay and first-run draft retention; new Back/Exit and shortcut behavior unverified. |
| `stale_state` | First-run and pack suites passed unchanged; no new stale callback, in-flight route or atomic-submit handling exercised. |
| `dirty_worktree` | Sibling work was present. Navigation paths and index were unchanged; only this evidence file was written. |
| `hung_or_long_commands` | Monitor-wrapped tests finished with exit 0; owned `caffeinate -i` wrappers exited. No owned temp paths created or remaining. |
| `flaky_tests` | Pre- and post-rollback suite runs and deterministic focused harness reruns; no new behavior or flakiness claim. |
| `misleading_success_output` | Zero-selection filter explicitly excluded; focused harness assertions and baseline-only results above do not certify row 8. |
| `repeated_interruptions` | No new animation interruption, repeated task exit, crash, or restart claim. |

No staging, commit, push, extra checkout, clone, source copy, delegation,
or edit to another lane.
