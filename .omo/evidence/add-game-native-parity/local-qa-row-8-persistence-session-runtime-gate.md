# Local QA: Rows 3/8 persistence and session runtime gate

**Verdict: PASS**

On November 28, 2026, the approved composition passed one locked/offline build and all five named GPUI library regressions on macOS 27.0.1 ARM64. None of the five was skipped. This result is limited to the fixture and message paths described below.

## Source and invocation

- Read the independent byte gate (`local-qa-row-3-8-byte-gate.md`), clean desktop code gate (`task-3-clean-desktop-increment-code-gate.md`), prior dirty lifecycle runtime gate, applicable repository instructions and justfile, installed Bun skill, and selected test bodies and effect paths. No earlier runtime results were counted.
- Reconstructed the expected manifest from the 27 launcher and 17 desktop UI D endpoints in the companion preflights. Before and after execution, the literal, process, and resolved cwd all equaled `/Users/zeithrold/Documents/Develop/Native/Block-native-qa`. All 44 individual SHA-256 pins matched at both boundaries; each endpoint resolved to its expected path and was a regular file with mode `0644`. The canonical path-sorted `sha256␠␠path` manifest with final LF hashed both times to `6bf78e19d116f34292452e651beb2b0110de247cf758d16a46f4517fbe5c54ad`. The independent byte gate establishes checkout identity and inventory outside those endpoints; this run did not re-audit that inventory or invoke Git.
- The original JS monitor `mon_NZDYP7D07CAG8BWD` (`bash_1`) was registered at launch and stayed subscribed through watcher exit **0**. The runner reported **0**. There was no relaunch or alternate lane. Bash syntax checking and JavaScript parsing completed before launch. The Bun parser preflight exited **0**, accepting a complete exact named one-test pass and rejecting zero-match, failed, missing, truncated, wrong-name, nonzero-exit, signalled, missing-final-newline and duplicate-summary cases.
- The sole build, `cargo test --locked --offline -p block-ui --lib --no-run --message-format=json`, exited **0** without a signal. Cargo emitted one successful terminal `build-finished` record and one newly built `block_ui` library test executable at `target/debug/deps/block_ui-1fe09623da226e98` within the disposable root. Its SHA-256 was `d0e9150a944681cd7dae212f5c7a80c175d7ce067f158b297c870171341fcd92`, checked again before each selector. The platform/toolchain queries all exited **0**: Cargo and rustc `1.99.0`, rustc host `aarch64-apple-darwin`; the runner used Bun `1.4.4`.

## Exact results

Each selector ran once with `--exact` on that executable. The parser required `running 1 test`, the exact named `test … ... ok` line, and one complete terminal summary. Each test process exited without a signal.

| Exact selector | Terminal libtest summary | Exit |
|---|---|---:|
| `modpack_import::tests::directory_import_moves_to_the_wizard_without_reopening_a_closed_drawer` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 638 filtered out; finished in 0.13s` | 0 |
| `game_wizard::tests::submitting_a_new_instance_saves_all_settings_without_mutating_the_selected_instance` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 638 filtered out; finished in 0.07s` | 0 |
| `authentication::tests::a_save_in_flight_refuses_every_exit_and_keeps_the_parent_game_draft` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 638 filtered out; finished in 0.04s` | 0 |
| `tests::monitoring_interruption_preserves_the_session_and_explicit_stop_is_separate` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 638 filtered out; finished in 0.02s` | 0 |
| `tests::reopened_ui_restores_session_and_ignores_an_old_handoff_after_exit` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 638 filtered out; finished in 0.02s` | 0 |

## What the fixtures establish

- **Drawer routing:** GPUI clicks exercise the daily and two onboarding entry contexts. Exiting the pack wizard leaves the previously closed drawer closed and returns to the expected tab. The test view has no discovery engine; it performs no directory scan, import, archive inspection or installation.
- **Catalog persistence:** The real setup-save worker writes to a temporary catalog. Duplicate Save produces one new record; Back and Exit do not leave the pending wizard. The test reads back the asserted name, memory, dimensions, icon, server address and empty game arguments, and compares the original selected record unchanged. The synthetic server address is stored, not contacted; the test does not check every field, including persistence of the set color.
- **Auth save guard:** A synthetic account, `Saving` state and injected completion messages exercise the exit veto, preservation of the parent game draft, and resumed close/quit after settlement. This is not a real account save or credential-backend check. Close and `cmd-q` are GPUI simulations, not OS delivery.
- **Session state:** Injected records keep the view busy and the run active after monitoring interruption. Explicit Stop cancels the play-stop token and leaves the general cancellation token untouched; no engine Stop RPC is sent. A fresh test view accepts a synthetic running record and rejects the older record after a higher-revision finish. This is not disk or IPC session recovery, a live supervisor test, or evidence that an accepted Java child survives launcher exit.

## Teardown and exclusions

The private scratch root `/private/tmp/block-row8-persistence-nhpz0R` had mode `0700` and held the build outputs and isolated fixture home and temp directories. The runner removed it and verified it absent. Startup `ps` and `pmset` both exited **0** and verified task-owned PID `23900`, parent `23899`, command `/usr/bin/caffeinate -i -t 1800`, and its `PreventUserIdleSystemSleep` assertion. The runner sent `SIGTERM` to that inhibitor only; it exited **143**. Post-cleanup `ps` exited **1** with no process, and `pmset` exited **0** with no assertion for that PID.

Only this receipt was written in the primary checkout. No source or QA edits, other selectors (including broad `first_run` or the separately named first-run pack tests), denied library-effects checks, `just check`, Git, credential access, real player data, real accounts, Java launches, network, native desktop operations, or test-host access. This does not establish native Linux ARM64 or Windows AMD64 acceptance or close either row.
