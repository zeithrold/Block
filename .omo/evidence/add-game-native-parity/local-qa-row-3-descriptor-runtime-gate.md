**Verdict: PASS**

# Local QA — Row 3 descriptor runtime gate

November 28, 2026 · macOS ARM64. This independent run checks only two launcher descriptor unit tests on the approved Row 3+8 composition. It is separate from implementation, the earlier launcher admission run, and desktop verification.

## Composition and execution

- Read the full `local-qa-row-3-8-byte-gate.md` and `local-qa-row-3-launcher-admission-gate.md`, both exact descriptor test bodies, and their synthetic fixture builder. The prior byte receipt supplies the base and out-of-selection proof; this run did not repeat those checks.
- Reconstructed the expected pins from the launcher preflight and final desktop D column. The runner required `/Users/zeithrold/Documents/Develop/Native/Block-native-qa` as its literal and resolved working directory. Before and after execution, all 44 paths (27 launcher, 17 UI) were regular files at `0644` and matched per-path SHA-256. Both path-sorted manifests hashed to `6bf78e19d116f34292452e651beb2b0110de247cf758d16a46f4517fbe5c54ad`.
- Read the installed Bun skill and checked the JS `tool.monitor` binding and schema before launch. The original command monitor `mon_SS6CQ36E4768YE1X` (`bash_1`) stayed subscribed through terminal. Runner and monitor both exited `0`; no relaunch or fallback. The runner reported Bun `1.4.4`, `darwin`, `arm64`.
- The single build was `cargo test --locked --offline -p block-launcher --lib --no-run --message-format=json`, using the locally installed `1.99.0-aarch64-apple-darwin` toolchain. It exited `0` without a signal, with one successful Cargo `build-finished` record and one matching launcher library test executable. The executable was `target/debug/deps/block_launcher-c9b76f06690073ff` under private scratch, SHA-256 `d1b89cc3ad60fe971874cad5a3c087ef5b1b415503220b20a26874e63b633908`, rechecked before both invocations.

## Exact outcomes

The same executable ran each selector once with `--exact --color never`. Each invocation printed `running 1 test`, the exact named `test … ... ok` line, and the full terminal summary below. Both exited `0` without a signal and with empty stderr. The same sanitizer accepted the positive preflight sample and rejected zero tests, missing and truncated summaries, a failed summary, nonzero exit, signal, wrong name, duplicate output, and a missing final newline.

| Exact selector | Terminal libtest summary |
|---|---|
| `modpack::descriptor::tests::staging_publishes_schema_one_metadata_without_urls` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 296 filtered out; finished in 0.03s` |
| `modpack::descriptor::tests::failed_or_cancelled_staging_never_overwrites_metadata` | `test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 296 filtered out; finished in 0.01s` |

The fixtures establish schema-1 publication without the checked URL/auth markers, override content, byte preservation on repeat and conflicting selection, and preservation of disagreeing or unreadable metadata. The cancellation case is pre-cancelled, not an in-flight race. The fixtures do not establish URL absence for every input, a system-call write audit, or full library effects.

## Cleanup and exclusions

- Task-owned PID `14951` ran `/usr/bin/caffeinate -i -t 1200`. Startup `ps` and `pmset` both exited `0` and identified the process and its `PreventUserIdleSystemSleep` assertion. After SIGTERM, `caffeinate` exited `143`, `ps` exited `1` with no matching process, and `pmset` exited `0` with no assertion from that PID.
- Removed and confirmed absence of `/private/tmp/block-row3-descriptor-vfHf3H`. The private scratch held build output, isolated home and fixture storage. Cargo resolved dependencies offline using the existing local registry cache.
- The previously denied library-effects selector, full `just check`, `first_run`, and all other selectors were excluded and not retried or routed around. No desktop or native acceptance, network or test-host access, player data, credentials, exploit work, Git, source changes, additional checkouts, or plan/ledger changes. Only this receipt was written in the primary checkout. Row 3 remains open.
