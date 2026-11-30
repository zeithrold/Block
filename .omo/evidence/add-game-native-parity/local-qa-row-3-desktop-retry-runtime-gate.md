**Verdict: PASS**

# Local QA — Row 3 desktop retry runtime gate

November 28, 2026 · macOS 27.0.1 ARM64. The claim is limited to the three named GPUI retry fixtures on the authorized `Block-native-qa` composition.

## Source and execution identity

- Read the independent Row 3+8 byte gate, preview and ordinary-pack runtime receipts, the complete selected test functions, the applicable `AGENTS.md` and `justfile`, and the installed Bun skill before launch. Checked the local fixture helpers and the no-instance retry dispatch: the first fixture exercises fresh ordinary archive inspection, the second feeds synthetic completion and failure messages, and the third exercises the draft across a second inspection. None invokes the prior denied archive Library-effects selector.
- Verified the literal and resolved working directory `/Users/zeithrold/Documents/Develop/Native/Block-native-qa`. Before and after the run, all 27 launcher endpoints and 17 composed UI endpoints (desktop D where applicable) matched their individual SHA-256 pins and were regular files at mode `0644`. Both actual path-sorted manifests hashed to `6bf78e19d116f34292452e651beb2b0110de247cf758d16a46f4517fbe5c54ad`. The independent byte gate supplies verification outside those 44 paths; this run did not repeat it.
- Preflight verified the actual JS monitor binding and syntax-checked the inline runner. The same sanitizer accepted an exact named one-test pass for each of the three selectors and rejected all 30 negative cases: zero tests, missing or truncated summaries, failure summaries, nonzero exits, signals, wrong names, duplicates, missing terminal newlines, and unexpected stderr.
- Original monitor `mon_JCX096N6EV8XRHK4` (`bash_1`) stayed subscribed through runner and watcher exit `0`. No relaunch or fallback. Bun `1.4.4` invoked one `cargo test --locked --offline -p block-ui --lib --no-run --message-format=json` using Cargo and rustc `1.99.0` (`aarch64-apple-darwin`). Cargo exited `0` without a signal, with exactly one terminal `build-finished` reporting `success: true`.
- Cargo identified the sole `block_ui` library test executable as `target/debug/deps/block_ui-1fe09623da226e98` in scratch (mode `0755`, 217,624,824 bytes). Its SHA-256 was `f4ee0c3578b338623efcc704ffe62970c746d5ed3a9bcd41770882aad01d9a31`, verified again before each invocation. Build and tests used a private `HOME`, temporary directories, and Cargo home with the installed registry cache read-only through the sandbox. The sandbox denied network access and limited writes to scratch and `/dev/null`.

## Exact terminal results

Each selector ran once on the same executable with `--exact --color never`. The sanitizer required `running 1 test`, the exact named `test … ... ok` line, and one complete terminal summary. Each process exited without a signal or stderr.

| Exact selector | Exit | Libtest terminal summary |
| --- | ---: | --- |
| `modpack_import::tests::retry_before_catalog_creation_inspects_the_selected_archive` | 0 | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 638 filtered out; finished in 0.07s` |
| `modpack_import::tests::committed_plain_pack_keeps_its_saved_target_after_failure` | 0 | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 638 filtered out; finished in 0.02s` |
| `modpack_import::tests::retrying_a_moved_archive_keeps_the_name_draft` | 0 | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 638 filtered out; finished in 0.02s` |

The first fixture simulates Recheck on a synthetic ordinary `.mrpack` and observes the engine inspection result before a catalog instance exists, including preservation of the operation ID, optional-file selection, and name. It does not install the pack. The second checks that the view retains the saved Minecraft `1.20.1` Vanilla target after a simulated commit and failure; it does not prove an actual catalog write or disk recovery. The third checks that another inspection preserves the editor entity and the user's name draft; it does not physically move an archive or drive a native picker.

## Teardown and limits

- Task-owned PID `17054` ran `/usr/bin/caffeinate -i -t 1800`. Startup `ps` and `pmset` exited `0` and identified its `PreventUserIdleSystemSleep` assertion. After release, `caffeinate` exited `143` (`SIGTERM`), `ps` exited `1` with no matching process, and `pmset` exited `0` with no assertion from that PID.
- The runner removed `/private/tmp/block-row3-desktop-retry-uyOekR` and verified its absence (`ENOENT`), including the disposable home, Cargo home, target directory, and fixture storage.
- No other checks or selectors ran, including `first_run`, `just check`, or the denied archive Library-effects fixture. No Git, actual network or remote hosts, player data, source edits, other checkout, staging, commit, additional child, or goal. Only this primary-checkout receipt was written via `apply_patch`. This is not native macOS, Linux ARM64, or Windows AMD64 acceptance, an end-to-end install or game-launch check, or Row 3 closure.
