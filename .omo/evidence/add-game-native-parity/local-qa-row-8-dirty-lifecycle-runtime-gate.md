# Local QA — Row 8 dirty lifecycle runtime gate

**Verdict: PASS**

On November 28, 2026, the authorized composition built once and passed all four exact GPUI library regressions on macOS 27.0.1 ARM64. The decision rule required a successful Cargo build, one named passing test per selector, separate zero exits for each test process, the runner and the terminal watcher, matching pre/post endpoint bytes and modes, and verified teardown.

## Provenance and build

- Read `local-qa-row-3-8-byte-gate.md`, `local-qa-row-8-navigation-save-runtime-gate.md`, `task-3-clean-desktop-increment-code-gate.md`, the applicable `AGENTS.md` and `justfile`, the installed Bun skill, and the four exact test bodies in the QA checkout. Prior build and test results were not reused.
- Reconstructed the expected manifest from 27 launcher endpoints and 17 desktop UI D endpoints in the companion preflights. Before and after the run, the literal and resolved working directory were both `/Users/zeithrold/Documents/Develop/Native/Block-native-qa`. All 44 individual SHA-256 values matched; each endpoint resolved to its expected path and was a regular file with mode `0644`. The actual path-sorted `sha256␠␠path` manifest with final LF hashed both times to `6bf78e19d116f34292452e651beb2b0110de247cf758d16a46f4517fbe5c54ad`. The earlier independent byte gate, not this run, establishes Git identity and the inventory outside those endpoints.
- The original terminal subscription `mon_260Y6X2GADM1GY2H` (`bash_1`) stayed attached from launch to terminal exit **0**; the runner also reported status **0**. No relaunch or alternate lane.
- The only build command, `cargo test --locked --offline -p block-ui --lib --no-run --message-format=json`, exited **0** without a signal. Cargo emitted one terminal `build-finished` record with `success: true` and identified one newly built `block_ui` library test artifact, `target/debug/deps/block_ui-e12c7a730b88cfd7` under the disposable root. Its SHA-256 was `da779ef89df3185b7524b2447611ee0127136de68b2212f77974768e72d031a1`, rechecked before each invocation. Cargo and rustc were both `1.99.0`; rustc reported host `aarch64-apple-darwin`. The three platform/toolchain queries all exited **0**. The runner used Bun `1.4.4`.

## Exact results

The runner was syntax-checked, and the sanitizer preflight exited **0**. It accepted a complete exact one-test pass and rejected nine counterexamples: zero matches, missing summary, truncated summary, failed test, wrong name, nonzero exit, signal, missing final newline, and duplicate summary. Each selector ran once with `--exact` on the identified binary. The sanitizer required `running 1 test`, the exact `test <name> ... ok` line, and a single complete terminal summary.

| Exact selector | Terminal libtest summary | Process exit |
|---|---|---:|
| `game_wizard::tests::leaving_a_changed_game_confirms_discard_and_untouched_game_does_not` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 638 filtered out; finished in 0.19s` | 0 |
| `interaction_tests::native_close_confirms_a_changed_game_draft` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 638 filtered out; finished in 0.04s` | 0 |
| `interaction_tests::application_quit_confirms_the_current_draft_and_ignores_a_stale_confirmation` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 638 filtered out; finished in 0.09s` | 0 |
| `modpack_import::tests::stop_retains_the_draft_and_success_wins_the_cancellation_race` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 638 filtered out; finished in 0.05s` | 0 |

No test process terminated by signal. The wizard test distinguishes untouched Exit from changed Exit, verifies Stay retains the edit, and checks that confirmed discard returns to the original record. The close test simulates the callback and verifies the veto and retained draft after Stay. The quit test dispatches `cmd-q` in the harness, checks Stay and stale confirmation against a replacement draft, and exercises confirmation for the current draft. The Stop test uses an isolated pack fixture, clicks the mounted Stop, checks cancellation and draft retention, and injects completion to test settlement ordering; it does not run a concurrent installer.

## Teardown and limits

Task-owned PID `21750` ran `/usr/bin/caffeinate -i -t 1800`. Startup `ps` and `pmset` both exited **0**, verifying its identity and `PreventUserIdleSystemSleep` assertion. The runner sent `SIGTERM` only to that PID; it exited **143**. The post-cleanup `ps` exited **1** with no process, and `pmset` exited **0** with no assertion for that PID. The external scratch root `/private/tmp/block-row8-dirty-KhHwkE` held build outputs, the isolated test home, and temporary fixtures; it was removed and verified absent.

Only this receipt was written in the primary checkout. No other selectors, broad `first_run`, `just check`, launcher effects check, native OS operations, source edits, Git, network, test hosts, additional checkout, or real player files or credentials were used. The result is limited to these GPUI harness paths; it does not establish OS-delivered close or quit, accepted-child survival, native Linux ARM64 or Windows AMD64 acceptance, or closure of Row 3 or Row 8.
