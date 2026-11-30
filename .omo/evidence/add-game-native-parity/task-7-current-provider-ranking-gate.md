# Row 7 — independent local provider-ranking gate

November 28, 2026 · macOS 27.0.1 ARM64 · existing Block checkout.

**PASS for the three exact launcher fixtures below.** This is runtime evidence for the current checkout, not the exact clean composition reviewed in `task-7-clean-increment-code-gate.md`, live provider behavior, or native acceptance.

## Fixture boundary

- Quilt passes literal JSON into `builds_from_list` with no transport. For Minecraft `1.20.1`, the assertion puts `0.31.0-beta.10` ahead of `0.31.0-beta.9` and `0.30.1`, preserving all three missing stability flags; `0.29.2` remains explicitly stable.
- Both Forge fixtures generate Maven XML in-process, bind an ephemeral `127.0.0.1` listener, pass its origin to the actual provider functions, disable proxy discovery and retries, and use a disposable Store. The promotions fixture also serves literal JSON and checks that the absent promoted `47.4.28` final does not resolve to `47.4.28-preview.2`, which remains explicitly unstable. The equal-base fixture checks `47.4.28` final → `beta.10` → `beta.9` → opaque, with stability `true`, `false`, `false`, unknown respectively.
- Cargo and the Quilt case ran with networking denied by the macOS sandbox. The Forge cases used a loopback-only sandbox profile for their synthetic HTTP traffic; no live provider, remote host, or external network probe was used. Cargo's offline flag alone is not what isolates the Forge fixture traffic.

## Terminal results and executable

One build: `cargo test --locked --offline -p block-launcher --lib --no-run --message-format=json-render-diagnostics`. Cargo `1.99.0 (5f94df478 2026-08-27)` and rustc `1.99.0 (b940084d7 2026-09-28)` came from the installed `1.99.0-aarch64-apple-darwin` toolchain. Cargo used its existing local cache and a fresh private target with `CARGO_NET_OFFLINE=true`; `HOME`, `TMPDIR` and XDG directories were private. The build finished in 15.58 s, exited **0**, and reported exactly one matching test executable.

Executable: `/private/tmp/block-row7-provider.t9k55q2j/target/debug/deps/block_launcher-c9b76f06690073ff`, 58,479,616 bytes, SHA-256 `93ccfb6c4b7202a957d033b480edb12d2ad2b0b0e60f230656a0729b92a46471`. The wrapper invoked that same path once per selector with `--exact` and checked its hash after each run, before teardown.

| Exact selector | Terminal counts | Binary exit | Time |
|---|---|---:|---:|
| `install::fabric::tests::unordered_quilt_catalog_ranks_prereleases_without_inventing_stability` | 1 matched, 1 passed, 0 failed, 0 ignored, 0 measured, 352 filtered out | 0 | 0.00 s |
| `install::forge::tests::absent_promoted_final_is_not_replaced_by_a_lone_preview` | 1 matched, 1 passed, 0 failed, 0 ignored, 0 measured, 352 filtered out | 0 | 0.01 s |
| `install::forge::tests::equal_forge_bases_rank_final_then_numeric_prereleases` | 1 matched, 1 passed, 0 failed, 0 ignored, 0 measured, 352 filtered out | 0 | 0.00 s |

Each invocation printed one `running 1 test` line, the full requested name followed by `... ok`, and one complete successful `test result:` summary. The wrapper rejected absent, zero-match, duplicate, or non-exact summaries, and would stop on a denial diagnostic. No stop condition occurred.

## Scoped source identity

Before and after hashes matched on all nine inputs. SHA-256 of the path-sorted, LF-terminated `<digest>␠␠<checkout-relative path>` records was `6401389d835dfae1e9e5ecd302f1e13fd1710d65b0719ac2c28e949160fecac3`. These are scoped input hashes, not a Git tree or a full dependency fingerprint.

| Path | SHA-256 (before = after) |
|---|---|
| `Cargo.lock` | `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1` |
| `Cargo.toml` | `84ec83fe9e7b0bb9ecaf7cd605cde8d4587f458d6d81db526dc3f58a892cd09c` |
| `crates/block-download/src/lib.rs` | `4cb5bfe6e9a3fd1e92830a2cc75acb3602a309844c5940c4e48ce6cc8b960f57` |
| `crates/block-launcher/Cargo.toml` | `603c0a21b50aa33b8abad30edcfe019150268e9547d2433816e866494c684049` |
| `crates/block-launcher/src/install/fabric.rs` | `6254df2c36298d8beca4ae6104e2a7a03ee267c44227244e38b245b03c1b2330` |
| `crates/block-launcher/src/install/forge.rs` | `6946e1876a5986719e2cb931a349b4986647bb43f2cbdd6d2ac812c4f815d07a` |
| `crates/block-launcher/src/install/forge_tests.rs` | `7e87ce5918113608c876a85e9f4583d864462f0850796f86feba787ce14cf133` |
| `crates/block-launcher/src/install/mod.rs` | `834a9113832c91188410f7ff2df96358d42aa35be5fb7d03842bebcd5ac9b442` |
| `crates/block-launcher/src/lib.rs` | `9d5a7213e43197f11f092de1322b6a8b1158782350f6079c050e761153e8277a` |

## Monitor and teardown

Read the Bun skill before spawning. Verified the actual JS `tool.monitor` function, schema, and command/filter registration with two control lines: only `ROW7_PROVIDER_BINDING_OK` was delivered as an event, and preflight watcher `mon_C3GDQA60P44G4AG6` exited **0**. The original runtime watcher `mon_MC126TTWQ5PQS5NS` (`bash_2`) remained subscribed through terminal; supervisor and watcher both exited **0**. No relaunch.

Supervisor PID `3519` had a 1,200 s deadline and the watcher a 1,230 s deadline. Owned `/usr/bin/caffeinate -i -t 1260 -w 3519` PID `3521` passed the initial `ps` liveness check, was terminated and reaped (`wait=-15`), and was absent from the final `ps` (exit **1**, zero PID rows). `pmset -g assertions` exited **0** with zero assertions owned by that PID. The private scratch root, including target, home and temp, was removed and reported absent. No permanent power settings changed.

Only this receipt was authored. No source edits, additional test or build commands, Git operations, source copies or checkouts, credentials/player data, QA host access, plan/ledger edits, child tasks, goals, or permission workarounds. Denied Row 3 and `first_run` scopes were not touched. No other Row 7 witness or acceptance claim is closed by this run.
