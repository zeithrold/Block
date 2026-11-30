**Verdict: PASS**

# Local QA — Row 3 ordinary-pack runtime gate

November 28, 2026 · macOS ARM64. This gate covers only the three named `block-launcher` library tests on the authorized, existing `/Users/zeithrold/Documents/Develop/Native/Block-native-qa` checkout.

## Scope and execution

- Read the full Row 3+8 byte gate and Row 3 descriptor runtime gate, the three test bodies, and their relevant fixture helpers. The fixtures use temporary archives and catalog data, inert text entries, synthetic offline cache objects, and a local shell stub that prints Java version and architecture. No actual Git repository, game process, account, or HTTP fixture is exercised by these selectors.
- Reconstructed the pins from the launcher endpoint manifest and desktop D column. Before and after execution, the 27 launcher and 17 desktop paths were regular files at mode `0644` and matched every pinned SHA-256. Both path-sorted manifests hashed to `6bf78e19d116f34292452e651beb2b0110de247cf758d16a46f4517fbe5c54ad`. The prior byte gate supplies the out-of-scope byte evidence; this run did not repeat it.
- Read the installed Bun skill and verified the actual JS `tool.monitor` binding and schema. Initial monitor `mon_5G9YTCPZR410VGJC` (`bash_1`) exited `1` when Bun rejected an unterminated string in the inline runner. Parsing failed before execution: Cargo never started, no selector ran, and no scratch or inhibitor was created on that invocation. The correction was syntax-checked in memory. Its monitor `mon_J7CDCDT5TVGM0W1P` (`bash_2`) stayed subscribed through the complete result and terminal exit `0`; it was not relaunched.
- The corrected Bun `1.4.4` runner invoked `cargo test --locked --offline -p block-launcher --lib --no-run --message-format=json` once with the installed `1.99.0-aarch64-apple-darwin` toolchain. Cargo exited `0` without a signal, with one successful terminal `build-finished` record and one matching launcher library test executable: `target/debug/deps/block_launcher-f3a119f7127d3f75`, SHA-256 `e42727d9dec82c45c649bd5ac42b00f431d0452532db3f85399f5184fc27fb4b`. The runner rehashed the executable before each selector. The build and tests ran with a network-denying sandbox and writes confined to scratch (apart from `/dev/null`), using the existing local Cargo registry cache.

## Exact terminal results

Each selector ran once on the same executable with `--exact --color never`, printed `running 1 test` and its exact named `... ok` line, and exited `0` without a signal or stderr. The same parser passed 11 preflight cases per selector: it accepted the exact named pass and rejected zero tests, missing or truncated summaries, a failure summary, nonzero exit, signal, wrong name, duplicate output, missing final newline, and unexpected stderr.

| Exact selector | Libtest terminal summary |
|---|---|
| `library::pack_tests::create_pack_publishes_one_instance_and_resumes_the_same_operation` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 296 filtered out; finished in 0.03s` |
| `library::pack_tests::create_plain_uses_only_permitted_mod_evidence` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 296 filtered out; finished in 0.06s` |
| `library::pack_tests::legacy_plain_retry_uses_original_staged_bytes_only` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 296 filtered out; finished in 0.53s` |

These fixtures verify one-instance publication and same-operation resume, descriptor preservation on changed selection, permitted-only plain-pack mod evidence, and legacy retry from original staged bytes. They do not establish behavior for arbitrary archives or real downloads, Java or game launch, native UI acceptance, or Row 3 closure.

## Cleanup and exclusions

- Task-owned PID `15668` ran `/usr/bin/caffeinate -i -t 1200`. Startup `ps` and `pmset` exited `0` and confirmed the process and its `PreventUserIdleSystemSleep` assertion. After SIGTERM, `caffeinate` exited `143`, `ps` exited `1` with no matching process, and `pmset` exited `0` with no assertion from that PID.
- Removed `/private/tmp/block-row3-ordinary-i2HArm`, which held the disposable home, Cargo home, build output, and fixture scratch. The runner verified its absence (`ENOENT`).
- The denied `changed_version_source_is_rejected_before_creation_or_install_effects`, `first_run`, `just check`, and all other selectors were excluded. No Git, exploit work, native UI or remote-host checks, live network, user files or credentials, source edits, other checkouts, staging, commits, child tasks, or new goal. Only this receipt was written in the primary checkout.
