# Local QA — Row 8 navigation and Save runtime gate

**Verdict: PASS**

On November 28, 2026, the authorized 44-path composition built once and passed all three named GPUI regressions on macOS 27.0.1 ARM64. The decision rule required one exact named pass per selector, separate zero exits for Cargo, each test invocation, the runner and the monitor, matching pre/post manifests, and verified teardown. This is a GPUI harness result, not native acceptance or Row 8 closure.

## Provenance and launch

- Read the independent `local-qa-row-3-8-byte-gate.md`, `local-qa-row-3-preview-runtime-gate.md`, `task-3-clean-desktop-increment-code-gate.md`, and `task-8-clean-navigation-increment-code-gate.md`, plus the QA `AGENTS.md`, `justfile`, and fixed Bun skill. Read each exact test body and checked its module path in the QA checkout. The preview receipt provided a precedent, not a build or test result for this gate.
- Rebuilt the expected manifest from the 27 launcher endpoint records and 17 desktop UI D endpoint records. Before and after execution the runner checked both literal and resolved working directory `/Users/zeithrold/Documents/Develop/Native/Block-native-qa` and verified each endpoint's resolved path, regular-file mode `0644`, and SHA-256. Both path-sorted `sha256␠␠path` manifests, with final LF, hashed to `6bf78e19d116f34292452e651beb2b0110de247cf758d16a46f4517fbe5c54ad`. Baseline identity and outside-selection inventory are evidence from the independent byte gate, not fresh Git checks.
- The verified `tool.monitor` command subscription `mon_QPA3XYBCAVGAEW5B` (`bash_1`) stayed on the original run from launch through terminal exit **0**. Runner exit **0** was reported separately. No restart, rerun, or alternate lane.
- The sole command, `cargo test --locked --offline -p block-ui --lib --no-run --message-format=json`, exited **0**, without a signal, with one Cargo `build-finished` record of `success: true`. Cargo identified one matching `block_ui` library test executable, `target/debug/deps/block_ui-1fe09623da226e98` under the disposable root. Its SHA-256 was `e1332addd9ebce277e210f763e0c0ee7463fcc067c9aca3873a65a123f9237bd`, rechecked before each invocation. Cargo and rustc were both `1.99.0`; rustc reported host `aarch64-apple-darwin`. All three platform/toolchain queries exited **0**.

## Exact results

Preflight used the same sanitizer as the runner: it accepted a complete named one-test pass and rejected zero matches, a missing or truncated summary, a failed test, a wrong name, a nonzero process exit, a signal, a missing final newline, and a duplicate summary. Each invocation used the identified binary once with `--exact`; the sanitizer verified `running 1 test`, the exact `test <name> ... ok` line, and a single complete terminal summary.

| Exact selector | Terminal libtest summary | Process exit |
|---|---|---:|
| `modpack_import::tests::copy_drawer_pack_switch_returns_to_the_same_creation_session` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 638 filtered out; finished in 0.15s` | 0 |
| `transitions::navigation_tests::setup_choice_shares_game_title_and_keyboard_exit_retains_the_draft` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 638 filtered out; finished in 0.08s` | 0 |
| `interaction_tests::clean_setup_save_vetoes_close_and_quit_until_committed` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 638 filtered out; finished in 0.07s` | 0 |

No test process terminated by signal. The drawer test preserves the draft entity and text on return, checks drawer restoration via mounted Back, and exercises mounted title Exit and discard. It directly dispatches pack entry with the drawer open because the drawer has no mounted pack row, and simulates picker cancellation. The 360×720 setup test checks shared title centering, intermediate and final underline widths, Tab/Enter Exit, and retained draft identity in simulated GPUI frames. The Save test starts with a clean preset, withholds delivery of the real engine result (not the write), exercises the close/quit callbacks and dispatched commands while pending, then reopens the isolated catalog and verifies one saved instance and permission to close/quit after settlement.

## Teardown and limits

Owned PID `13275` ran `/usr/bin/caffeinate -i -t 1800`. Startup `ps` and `pmset` both exited **0** and identified its `PreventUserIdleSystemSleep` assertion. The runner sent `SIGTERM` to that process only; it exited **143**, then `ps` exited **1** with no matching process and `pmset` exited **0** with no assertion for the PID. The external `block-row8-nav-save-8meTQC` root containing build outputs, isolated home, and temporary fixtures was removed and verified absent.

Only this receipt was written in the primary checkout. No broad `first_run`, `just check`, other checks or selectors, source edits, Git operations, staging or commits, network or remote-host access, or real player files or credentials were used. The harness does not establish OS-delivered window close/quit, native hit testing, keyboard focus or visible motion, or accepted-child survival. Native Linux ARM64 and Windows AMD64 acceptance remains separate; Row 8 stays open.
