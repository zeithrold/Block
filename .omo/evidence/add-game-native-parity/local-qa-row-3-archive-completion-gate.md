**Verdict: PASS**

# Local QA — Row 3 archive completion gate

November 28, 2026 · macOS ARM64 · Scope: two exact `block-launcher` library selectors on the existing `Block-native-qa` checkout. The claim is limited to one named pass per selector, with successful exits from the pinned test executable.

- Read the full Row 3+8 byte and Row 3 ordinary-pack runtime receipts, then inspected the actual two nominated test bodies, the base version fixture, and the shared ZIP writer in the QA checkout. The immutable-review fixture uses synthetic Minecraft 1.20.1 metadata, inert text content, and an ordinary replacement ZIP; it checks that an admitted review retains its original profile and that a fresh read sees the replacement as ordinary. The cancellation fixture admits a ZIP containing only `options.txt`, cancels, and checks that no extraction directory appears. Neither fixture installs or launches a game.
- Reconstructed the pins from the launcher endpoint manifest and the desktop D column. Before and after execution, all 27 launcher and 17 UI paths matched their individual SHA-256 pins and were regular files at mode `0644`. The path-sorted manifest SHA-256 was `6bf78e19d116f34292452e651beb2b0110de247cf758d16a46f4517fbe5c54ad` both times. The prior byte gate supplies the out-of-scope inventory evidence; this runtime did not re-audit it.
- Read the installed Bun skill and verified the actual JS monitor binding. Initial monitor `mon_9C3EB4VF5NZ669CK` (`bash_1`) exited `1` on an inline sanitizer binding error before scratch creation, inhibitor acquisition, Cargo, or test execution. The corrected payload was syntax-checked and preflighted in Bun 1.4.4 before launch. Its actual sanitizer accepted one exact named pass and rejected ten cases per selector, including zero tests, missing, truncated, or failed summaries, nonzero exit, signal, wrong name, duplicate output, missing final newline, and stderr.
- Monitor `mon_SM0DZQDZGVWZK01D` (`bash_2`) stayed subscribed through terminal exit `0` and was not relaunched. It ran one `cargo test --locked --offline -p block-launcher --lib --no-run --message-format=json` with the installed `1.99.0-aarch64-apple-darwin` toolchain. Cargo exited `0` without a signal, emitting one successful terminal `build-finished` record and one matching launcher library test executable, `target/debug/deps/block_launcher-f3a119f7127d3f75`, SHA-256 `7f1b6ad8ede2c9eb6f9ec0b6b496f8150213310816c040a47d020236f75a3064`. The runner rehashed it before each selector. The build and tests used a network-denying sandbox, writes confined to scratch apart from `/dev/null`, and the existing local registry cache.

## Exact terminal results

Each selector ran once with `--exact --color never`, printed `running 1 test` and the named line below, and exited `0` without a signal or stderr.

| Exact named pass line | Libtest terminal summary |
|---|---|
| `test modpack::archive::tests::versions::batch_review_keeps_admitted_profiles_after_offer_replacement ... ok` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 296 filtered out; finished in 0.02s` |
| `test modpack::archive::tests::cancellation_after_successful_admission_leaves_no_extraction_directory ... ok` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 296 filtered out; finished in 0.00s` |

## Teardown and limits

- Task-owned PID `18965` ran `/usr/bin/caffeinate -i -t 900`. Startup `ps` and `pmset` exited `0` and confirmed its `PreventUserIdleSystemSleep` assertion. After `SIGTERM`, `caffeinate` exited `143`; `ps` exited `1` with no matching process, and `pmset` exited `0` with zero assertions from that PID.
- Removed disposable scratch `/private/tmp/block-row3-archive-awWObO`, including the build and fixtures, and verified its absence (`ENOENT`).
- No other selector ran. The denied `library::pack_tests::changed_version_source_is_rejected_before_creation_or_install_effects` and equivalent objectives remained excluded. No Git, exploit or vulnerability reproduction, network, credentials or real data, test hosts, source edits, staging, commits, new checkout, child task, or goal. Only this receipt was written in the primary checkout. This evidence is not native acceptance, Row 3 closure, or equivalent to the denied runtime.
