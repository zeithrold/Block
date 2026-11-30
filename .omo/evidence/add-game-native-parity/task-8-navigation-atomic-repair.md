# Row 8 attempt 2: 8-ATOMIC-EXIT

**Scoped result:** fixed and reproduced red/green in the existing Darwin arm64
checkout at HEAD `97f62126e1513c2399c0ab9224a63db456d20f25`. The broader
checkout was not green (two separate Drawer-lane observations below).

`navigation/actions.rs::can_activate` now vetoes `CloseWindow` and
`QuitApplication` during the same busy, pending creation that already blocks
game navigation. The lifecycle veto depends on the pending write, not the
visible route or whether the user edited a field. Both native callbacks and
the dispatched commands already pass through the common action interceptor.
This does not ban close during unrelated busy operations, change pack Stop,
or transfer ownership of an accepted game to the launcher.

## Red/green

Same test source and command before and after the single production hunk:

```sh
CARGO_NET_OFFLINE=true caffeinate -i cargo test --locked -p block-ui --lib interaction_tests::clean_setup_save_vetoes_close_and_quit_until_committed -- --exact
```

| Run | Callback result during Save (close, quit) | Test result |
|---|---|---|
| Before | `(true, true)`, expected `(false, false)` | 0 passed, 1 failed, 637 filtered; exit 101 |
| After | `(false, false)`; after settlement both returned `true` | 1 passed, 0 failed, 637 filtered; exit 0 |

`runtime/interaction_tests.rs` drives Recommended with a valid 26.3 catalog
entry, an isolated temporary launcher root and its own game library. No
prefilled form fields are edited. It verifies the draft is clean, dispatches
Save to a real engine, and withholds result delivery. It calls
`allow_native_window_close` and `allow_application_quit`, then dispatches
both corresponding UI actions. The task stays live, no dialog opens and the
original operation token is not cancelled. The test forwards the real engine
messages through `Block::poll` with a five-second deadline, not a fixed
sleep. It reopens the catalog: exactly one 26.3 instance, selected by its
saved ID; setup at Overview, no form or pending creation. The same token
remains uncancelled and both callbacks permit exit without a dialog. These
are GPUI lifecycle calls, not physical desktop closes.

## Adjacent probes and verification limits

The exact-green Cargo-built test executable was
`target/debug/deps/block_ui-af39e810bb0cc18e`, SHA-256
`af7dadddcd7e256243d9a14ac19a95b287ec2dedf174806818d75af407dd7e93`.
The scoped union on that executable passed **194/194** (444 filtered):

```sh
bin=target/debug/deps/block_ui-af39e810bb0cc18e
caffeinate -i "$bin" interaction_tests game_wizard modpack_import authentication editor_exit navigation tests::monitoring_interruption_preserves_the_session_and_explicit_stop_is_separate tests::reopened_ui_restores_session_and_ignores_an_old_handoff_after_exit
```

This includes normal dirty native close, stale quit confirmation, cancellable
pack Stop/Stay, auth save, editor exit, the existing Back/Exit Save barrier,
and both supervisor message/state probes. No real Java child or OS termination
claim. A broader run with `first_run` added recorded **243 passed, 1 failed,
394 filtered**: `first_run_tests::import_policy_choice_survives_switching_sources`
at `setup/first_run_tests.rs:290` saw `Isolated`, expected `Shared`.
This is not the new lifecycle regression, and was not changed or skipped to
declare a green first-run suite.

After the green exact run, `CARGO_NET_OFFLINE=true caffeinate -i cargo test
--locked -p block-ui --lib interaction_tests` and a subsequent Cargo run
with `--` and the scoped union above both failed **at compilation**, E0425
in concurrent `overlays/drawer_tests.rs:919` (`window` not found). The first
failure stopped the planned per-filter command chain. The binary runs above
are identified separately; they are not a rebuild of the later Drawer edits.
There was also an existing unused `AppContext` warning in `navigation/shell.rs`.

## Scope and cleanup

- Only the lifecycle policy, its directly owned interaction regression, and
  this evidence were edited. No Drawer/import, row 7, auth, editor or
  supervisor owner edits. No workspace-wide or other-host acceptance.
- `rustfmt --check --edition 2024 --config skip_children=true crates/block-ui/src/{runtime/interaction_tests.rs,navigation/actions.rs}` and
  `GIT_MASTER=1 git diff --check HEAD -- crates/block-ui/src/{runtime/interaction_tests.rs,navigation/actions.rs}` passed. `GIT_MASTER=1 git diff --cached --stat` was empty.
  Editor LSP was unavailable (toolchain lacks rust-analyzer); the exact
  Cargo runs compiled both modified files. Existing large file owners were
  retained to avoid an unrelated split (1,483 / 417 nonblank, noncomment
  lines under the skill filter, actions / interaction tests).
- No parser, untrusted instruction or new persistence path. Repeated pending
  exit attempts and the post-settlement transition are covered; no physical
  interruption, forced crash, or statistical timing/flakiness claim.
- Test-owned storage uses `TempDir`; test processes, monitors and their
  `caffeinate -i` wrappers exited. Shared Cargo cache retained. No extra
  checkout, source copy, desktop access, capture workaround, permission
  change, staging, commit or push.
