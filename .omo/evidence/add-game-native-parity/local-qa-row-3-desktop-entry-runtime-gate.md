**Verdict: PASS**

# Local QA — Row 3 desktop entry runtime gate

November 28, 2026 · macOS 27.0.1 ARM64. The claim is limited to one named pass for each of the three exact GPUI harness selectors below on the authorized `Block-native-qa` composition.

## Source and execution identity

- Read the exact desktop source gate, desktop retry runtime receipt, independent Row 3+8 byte gate, and all three test bodies in the QA checkout. The shared fixture is a synthetic 431-byte `.mrpack` containing only a Modrinth index. Its optional-mod URL is inert metadata here: the tests do not fetch it or start a host. The Add Game fixture does stage a pack descriptor and publish a disposable catalog instance via `Library::create_pack`, then injects completion; it does not call `Library::install_pack`, launch a game, or exercise the denied changed-version-source rejection objective.
- On `/Users/zeithrold/Documents/Develop/Native/Block-native-qa`, the runner matched each of the 27 launcher and 17 composed UI pins before and after execution, using desktop D where applicable. All 44 were regular files at mode `0644` both times. Both actual path-sorted manifests hashed to `6bf78e19d116f34292452e651beb2b0110de247cf758d16a46f4517fbe5c54ad`. The existing independent byte gate supplies the out-of-scope inventory evidence; this run did not repeat that audit.
- Read the fixed installed Bun skill and verified the JS monitor binding. The inline payload (SHA-256 `a85e0577f9166c3e6a0651776b778f8f82938615cac29602d2ed5ae82c1a7c79`) was syntax-checked in Bun `1.4.4` in preflight-only mode. Its embedded sanitizer accepted three named passes and rejected 30 negative cases: zero tests, missing or truncated summaries, failure summaries, nonzero exits, signals, wrong names, duplicates, missing final newlines, and stderr. An earlier eval binding error occurred before any monitor, Cargo, or test invocation.
- Original monitor `mon_JY2KTSTBF40JK47J` (`bash_1`) remained subscribed through runner and watcher exit `0`. Recovery read only that monitor; nothing was relaunched. The runner invoked `cargo test --locked --offline -p block-ui --lib --no-run --message-format=json` exactly once using Cargo and rustc `1.99.0` (`aarch64-apple-darwin`). Cargo exited `0` without a signal and reported exactly one terminal `build-finished` with `success: true`.
- Cargo reported one `block_ui` library test executable: `target/debug/deps/block_ui-1fe09623da226e98` under private scratch, mode `0755`, 217,624,824 bytes, SHA-256 `e63694742e9a1df42cb519a33e0124279ce678bdb55c7a907ec97e9d061a6035`. The runner verified that hash before each test. Build and tests used the installed registry cache read-only, disposable home/temp/Cargo directories, and a sandbox that denied network and confined writes to scratch and `/dev/null`.

## Exact terminal results

Each selector ran once with `--exact --color never` on the executable above, matched `running 1 test`, emitted the named pass and complete terminal summary below, and exited `0` with no signal or stderr.

| Exact named pass line | Libtest terminal summary |
| --- | --- |
| `test modpack_import::tests::add_game_picker_review_and_done_use_the_same_import_session ... ok` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 638 filtered out; finished in 0.17s` |
| `test modpack_import::tests::unreadable_replacement_displays_attempted_path_and_keeps_editor_ownership ... ok` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 638 filtered out; finished in 0.04s` |
| `test modpack_import::tests::a_resumed_instance_starts_from_its_saved_catalog_name ... ok` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 638 filtered out; finished in 0.02s` |

The Add Game test simulates picker responses, checks that the name editor and optional selection survive leaving and returning to Review, and checks that Done selects the imported instance. The unreadable-replacement test injects an inspection failure: it checks the attempted path in view state, a mounted archive control, retention of the original editor and draft, and a new editor for a different accepted archive. It does not prove native text rendering or OS-level read failure. The resume-name test uses an in-memory catalog snapshot and checks that the saved name wins and cannot be edited; it does not prove disk recovery.

## Teardown and limits

- Task-owned PID `19929` ran `/usr/bin/caffeinate -i -t 1800`. Startup `ps` and `pmset` both exited `0` and identified its `PreventUserIdleSystemSleep` assertion. After release, `caffeinate` exited `143` (`SIGTERM`); `ps` exited `1` with no matching process and `pmset` exited `0` with no assertion for that PID.
- The runner removed mode-`0700` scratch `/private/tmp/block-row3-desktop-entry-xoAAMv`, including the build and fixture storage, and verified its absence (`ENOENT`).
- No other selector or check ran, including the denied launcher effects test, `first_run`, or `just check`. No Git, live network, test hosts, real data, code edits, new checkout, staging, commit, child task, or goal. Only this receipt was written in the primary checkout via `apply_patch`. This is GPUI harness evidence, not native acceptance on any platform, end-to-end installation or launch evidence, or Row 3 closure.
