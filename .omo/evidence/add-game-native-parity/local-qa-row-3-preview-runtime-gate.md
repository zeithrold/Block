# Local QA — Row 3 focused preview runtime gate

**Verdict: PASS** — one locked/offline `block-ui` library test build and three exact GPUI preview regressions on macOS ARM64, November 28, 2026. Not native desktop acceptance and not Row 3 or Row 8 closure.

## Source and executable identity

The existing authorized checkout was `/Users/zeithrold/Documents/Develop/Native/Block-native-qa`. The runner asserted both the literal and resolved working directory and verified all 44 selected regular files (mode `0644`, expected SHA-256 per path) before and after the run using filesystem reads only. Both path-sorted selected manifests were `6bf78e19d116f34292452e651beb2b0110de247cf758d16a46f4517fbe5c54ad`. The independent `local-qa-row-3-8-byte-gate.md` supplies detached identity and the proof for H outside the selection; this runtime gate did not repeat those Git or out-of-selection checks.

- Original JS command monitor `mon_EKKDXMFGVT1RVTTM` (`bash_1`) reached terminal exit **0**; its runner also exited **0**. No relaunch, alternate lane, or fallback test run.
- The sole build, `cargo test --locked --offline -p block-ui --lib --no-run --message-format=json`, exited **0**, no signal, with one Cargo `build-finished` record reporting `success: true`.
- The runner selected the sole `block_ui` library test executable from Cargo's artifact records: `target/debug/deps/block_ui-1fe09623da226e98` under the disposable root. SHA-256 `9fbd6eab54cbf7330c13ef74ffb0f780c5e1932d29dfeea6749d4cbc25f5a5b5` was checked again before each invocation.
- macOS `27.0.1`; rustc host `aarch64-apple-darwin`; Cargo `1.99.0 (5f94df478 2026-08-27)`; rustc `1.99.0` (`b940084d7eb6a299eb4bfeb8e34901bc051e7ac4`, 2026-09-28), LLVM `23.1.1`. All toolchain queries exited **0**.

## Exact GPUI results

The names came from `task-3-clean-desktop-increment-code-gate.md` and were verified against the `lib.rs` → `modpack_import` → `preview` → `tests` → `shortcuts` declarations. The same executable ran once per selector with `--exact`. Every invocation reported `running 1 test`, the exact named `test … ... ok` line, and one complete `test result:` line.

| Exact selector | Terminal libtest summary | Process exit |
|---|---|---:|
| `modpack_import::preview::tests::picker_versions_preserve_exact_detail_and_never_install` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 638 filtered out; finished in 0.12s` | 0 |
| `modpack_import::preview::tests::abandoned_inspection_cannot_settle_the_replacement` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 638 filtered out; finished in 0.02s` | 0 |
| `modpack_import::preview::tests::shortcuts::shortcut_step_back_restores_named_opener_unless_focus_moved` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 638 filtered out; finished in 0.24s` | 0 |

Each process matched one test and had no terminating signal. Before launch, the same output sanitizer accepted a standard named one-test pass and rejected zero matches, a failed test, absent or truncated summaries, a missing terminal newline, a wrong name, a nonzero exit, and a duplicate summary. Rejecting any of the three real invocations would have made the runner exit nonzero.

The picker test checks preview detail and absence of install effects in the fixture, not an OS write trace. The abandoned-inspection test drives the owner and late messages, not a timed cancellation race. The shortcut test includes the current Simplified Chinese and Japanese mounted GPUI button labels and a localized missing-parent formatter check; it does not establish painted glyphs, wrapping, or native accessibility. Focus and Back evidence is from simulated GPUI input and frames, not native timing or native hit testing.

## Cleanup and exclusions

Task-owned PID `7064` ran `/usr/bin/caffeinate -i -t 1800`: startup `ps` and `pmset` exited **0** and identified its `PreventUserIdleSystemSleep` assertion. After releasing it, `ps` exited **1** with no process and `pmset` exited **0** without that PID's assertion. The runner removed its external `block-row3-preview-u0KpJp` root and verified it was absent. That root held the build outputs, isolated home, and temporary fixtures.

No other source-gate selectors ran, including broad `first_run` and the prior denied archive library selector. No full `just check`, formatting, separate type-check/lint gate, launcher test run, native input or test-host work, network access, real profile work, source edits, Git operations by this gate, or staging/commit. Native Linux ARM64 and Windows AMD64 acceptance, native macOS behavior, actual title Exit and source returns, native focus/motion/CJK/accessibility, and OS close/quit and child survival remain unverified by this run. Only this receipt was written in the primary checkout.
