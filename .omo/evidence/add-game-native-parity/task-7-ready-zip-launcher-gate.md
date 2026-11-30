# Row 7 — Ready ZIP launcher runtime subgate

November 28, 2026 · macOS ARM64 · existing Block checkout.

**PASS — Library Ready through its private offline test transport only. Desktop UI recents remain unverified.** One exact test ran and passed; the test observed both the pack attachment and its managed Vanilla 1.21.4 target as `Ready`, then verified `config/example.toml` contained `value` after launch preparation. It did not launch Minecraft, run the desktop engine, or read or compare persisted UI recents.

## Preflight and scope

Read the full `task-7-ready-zip-recents-preflight.md`, the test and fixture helpers, `justfile`, applicable `AGENTS.md`, and the programming, Rust, testing, and Bun guidance. Confirmed the full selector from the `library` and `pack_tests` module declarations and the Unix Tokio test declaration, without invoking a separate list command.

The test creates its own `tempfile::tempdir()` and opens the Library under it. The generated CurseForge `curse.zip` has no loader, no required IDs, one unselected optional ID, and one inert override. `create_pack` stages the archive locally. Before `install_pack`, `use_offline_manifest` installs a cache-only Store and replaces the executor with one using that Store. The helper seeds a synthetic metadata index and hash-addressed version document, client and library objects, and an empty asset index. Java is a fixture shell script that only emits version and architecture properties. No game, credential, real game data, HTTP fixture server, or desktop transport is involved. The runtime used private HOME, TMPDIR, XDG paths, and Cargo target, with the installed ARM64 toolchain and existing local Cargo registry cache under locked/offline Cargo.

Verified the actual JS `tool.monitor` command/filter binding with a harmless two-line control: the matching `ROW7_BINDING_OK` event was delivered, the nonmatching control remained terminal-only, and probe watcher `mon_Q91HJE900H6B9TW5` exited `0`. The runtime then used the same binding, filtered for decisive result and cleanup lines. Resumption read the existing completed monitor, `mon_20GA9953K63RXMPP`; Cargo was not relaunched.

## Exact terminal result

```text
ROW7 SETUP platform=Darwin-arm64 scratch=/private/tmp/block-row7-ready-zip.cxc0fyf3 inhibitor_pid=90159 inhibitor_limit_s=1500 live_ps_exit=0
ROW7 START cargo test --locked --offline -p block-launcher --lib library::pack_tests::curseforge_without_selected_ids_completes_the_real_install_offline -- --exact
ROW7 Finished `test` profile [unoptimized + debuginfo] target(s) in 16.09s
ROW7 Running unittests src/lib.rs (/private/tmp/block-row7-ready-zip.cxc0fyf3/target/debug/deps/block_launcher-c9b76f06690073ff)
ROW7 running 1 test
ROW7 test library::pack_tests::curseforge_without_selected_ids_completes_the_real_install_offline ... ok
ROW7 test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 351 filtered out; finished in 0.46s
ROW7 EXIT cargo_exit=0
ROW7 EXECUTABLE path=/private/tmp/block-row7-ready-zip.cxc0fyf3/target/debug/deps/block_launcher-c9b76f06690073ff sha256=b296313add342a8cd3945210686eeacdd8318317667b52ef0fac1d9184dfc0d6
ROW7 COUNT_GATE pass
ROW7 CLEANUP inhibitor_pid=90159 inhibitor_exit=-15 ps_exit=1 pmset_exit=0 matching_assertions=0
ROW7 CLEANUP scratch=absent
ROW7 END lane_exit=0
watcher completed (exit code 0)
```

Cargo, the lane wrapper, and the runtime watcher each exited `0`. The executable hash was captured from the path reported by Cargo before deleting the private target. Owned `caffeinate` PID `90159` was verified alive before Cargo, terminated and reaped (`-15`, SIGTERM), then absent from `ps`; `pmset -g assertions` succeeded with zero assertions matching that PID. Independent post-run `lstat` returned `ENOENT` for the scratch directory.

## Before/after SHA-256

These are the fixture source and owner/input hashes. The ZIP and cache are generated inside the disposable test and are not persistent fixtures to hash across the run.

| Path | Before | After |
|---|---|---|
| `crates/block-launcher/src/library/pack_tests.rs` | `6d53b96dc007b9ed5692cf75517391ab435389a59198b5aec0158178e260c593` | `6d53b96dc007b9ed5692cf75517391ab435389a59198b5aec0158178e260c593` |
| `crates/block-launcher/src/library.rs` | `c51c8797acaa40ee8f1a763d895ac52f538f5cbde27c5464bcd185412624a02b` | `c51c8797acaa40ee8f1a763d895ac52f538f5cbde27c5464bcd185412624a02b` |
| `crates/block-launcher/src/lib.rs` | `9d5a7213e43197f11f092de1322b6a8b1158782350f6079c050e761153e8277a` | `9d5a7213e43197f11f092de1322b6a8b1158782350f6079c050e761153e8277a` |
| `crates/block-download/src/lib.rs` | `4cb5bfe6e9a3fd1e92830a2cc75acb3602a309844c5940c4e48ce6cc8b960f57` | `4cb5bfe6e9a3fd1e92830a2cc75acb3602a309844c5940c4e48ce6cc8b960f57` |
| `crates/block-launcher/src/catalog/storage.rs` | `a3e82c3901fca6d2dacf9115b578788cbf1a2f86e9a4c91e915befbd16dbd1f1` | `a3e82c3901fca6d2dacf9115b578788cbf1a2f86e9a4c91e915befbd16dbd1f1` |
| `Cargo.lock` | `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1` | `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1` |

No other build/check/test command, source edit, Git operation, worktree, network operation, native/remote QA access, credentials/user data, child task, or ledger/plan edit. This does not revisit the separately denied UI/format/native checks, supersede the failed ZIP-admission witness, or close the desktop successful-ZIP recents criterion. This receipt is the only authored checkout file.
