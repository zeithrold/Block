**Verdict: PASS**

# Local QA — Row 3 launcher admission runtime gate

November 28, 2026. The claim is limited to six named launcher unit tests on the source-approved Row 3+8 composition, built and run locally on macOS ARM64. This receipt is separate from implementation, source approval, and the desktop GPUI runtime gate.

## Source and build identity

- The runner required `/Users/zeithrold/Documents/Develop/Native/Block-native-qa` as both its literal working directory and the resolved checkout path. Before and after the run, filesystem reads verified all 44 selected regular files (27 launcher and 17 UI), each at mode `0644` and matching its approved SHA-256. Both path-sorted manifests were `6bf78e19d116f34292452e651beb2b0110de247cf758d16a46f4517fbe5c54ad`. The prior `local-qa-row-3-8-byte-gate.md` supplies the base and out-of-selection proof; this run did not repeat those Git checks.
- The original JS command monitor `mon_Z2PVNWFX5520P3BN` (`bash_1`) stayed live through terminal and exited `0`; the runner exited `0`. No relaunch or fallback.
- The sole build, `cargo test --locked --offline -p block-launcher --lib --no-run --message-format=json`, exited `0` with no signal, one successful Cargo `build-finished` record, and exactly one matching `block-launcher` library test executable. Cargo reported `13.56s` to finish the test profile.
- The only test executable was `target/debug/deps/block_launcher-f3a119f7127d3f75` under the private disposable root. Its SHA-256 was `d9ea3b72b2431898145e62009908dd6e637b93a9bcac9f824b9f8e867de30bb3`, checked again before each invocation.
- macOS `27.0.1`; host `aarch64-apple-darwin`; Cargo `1.99.0 (5f94df478 2026-08-27)`; rustc `1.99.0` (`b940084d7eb6a299eb4bfeb8e34901bc051e7ac4`, September 28, 2026), LLVM `23.1.1`. Each identity query exited `0`.

## Exact test outcomes

The selectors were cross-checked against the source gate and actual test bodies. The same executable ran once with `--exact` for each row. Every invocation printed `running 1 test`, its exact named `test … ... ok` line, and one complete terminal summary. Each exited `0` with no signal and empty stderr.

| Exact selector | Terminal libtest summary |
|---|---|
| `modpack::archive::tests::versions::repacking_changes_identity_but_not_version_mapping` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 296 filtered out; finished in 0.02s` |
| `modpack::archive::tests::versions::invalid_singleton_is_reviewable_but_never_a_manual_target` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 296 filtered out; finished in 0.00s` |
| `modpack::archive::tests::versions::standard_marker_preempts_a_plain_version_tree` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 296 filtered out; finished in 0.00s` |
| `modpack::archive::tests::versions::fresh::ordinary_returns_the_complete_creation_inspection` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 296 filtered out; finished in 0.00s` |
| `modpack::archive::tests::versions::fresh::plans_keep_exact_keys_and_the_blocked_sibling` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 296 filtered out; finished in 0.00s` |
| `modpack::archive::tests::versions::fresh::cancelled_fresh_offer_returns_no_result` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 296 filtered out; finished in 0.00s` |

The same output sanitizer accepted a named one-test pass in preflight and rejected a failure, zero matches, missing or truncated summaries, a missing final newline, a nonzero exit, a wrong name, and a duplicate summary. The six fixture outcomes establish the listed inspection and projection behavior only. Ordinary inspection compares two launcher entry points; it is not an independent oracle for all inspection fields. The cancellation fixture uses a pre-cancelled token, not a concurrent race. Fixture-byte and directory counts are not a system-call write audit.

## Cleanup and exclusions

- Task-owned PID `12203` ran `/usr/bin/caffeinate -i -t 1800`. Startup `ps` and `pmset` each exited `0` and identified the process and its `PreventUserIdleSystemSleep` assertion. After SIGTERM, `caffeinate` exited `143`, `ps` exited `1` with no matching process, and `pmset` exited `0` without the PID's assertion.
- The runner removed `/private/tmp/block-row3-launcher-SO3iEI` and verified it was absent. It held the build outputs, isolated home and fixture storage; Cargo resolved dependencies offline using the existing local registry cache.
- No other selectors ran, including the nine other launcher selectors in the source gate, the previously denied archive check, or any exploit/reproduction checks. No UI or native acceptance, full `just check`, separate lint or type-check gate, network or remote test-host access, real profile or credential work, Git operations, source edits, staging/commit, or plan/ledger edits. Only this receipt was written in the primary checkout. This does not close Row 3 or Row 8.
