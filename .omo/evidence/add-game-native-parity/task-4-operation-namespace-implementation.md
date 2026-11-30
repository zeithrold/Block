# Row 4 — first creation of the private operation directory (2026-11-28)

**Ready for independent review of first creation only.** The original escalation, `task-4-operation-namespace-claim.md`, is retained unchanged. The user selected idle-storage first creation; they did not select a durable ownership or future path-selection policy.

`block_launcher::storage::create_operation_namespace(&root)` creates exactly one empty `<data-root>/.block-operations-v1` directory. It returns `Result<()>`, not a writable handle, path, token or reopen permission. No ordinary route calls it. A second invocation fails even if the first one succeeded and left the directory empty.

## Locking and filesystem boundary

`persistence/operation_namespace.rs` opens the canonical data root using `Catalog::open` (no Library lease), then takes the existing bounded exclusive `storage.lock`. It refuses **any** migration-journal entry, reads the real validated `Catalog::snapshot` under `catalog.lock`, and loads and validates the current storage configuration. The catalog lock is released after the snapshot; the exclusive storage lease stays live through the final mkdir. Ordinary catalog and setup writers need a shared storage lease; relocation needs the exclusive one. This excludes the old-`Library` case documented in the original escalation without modifying any of those writers.

The check covers the resolved library, custom cache, individual cache trees (the default cache is the control root, not exclusively cache-owned), and every member's game and resource directories. It uses the catalog's existing-directory/missing-tail normalization and `same-file` identity for existing directories/ancestors. For a prospective direct child of the root it refuses a case or trailing-dot/space alias of the reserved name, and conservatively refuses ambiguous non-ASCII, short-name-like and other nonportable spellings there. That conservatism can deny **batch first creation** for an otherwise valid unrelated setting; no ordinary location validator was tightened. Missing/dangling or unreadable identity information is not treated as proof of separation.

The only namespace write is a nonrecursive, non-replacing `DirBuilder::create` (mode `0700` on Unix, subject to umask). No marker inspection, adoption, repair, move or deletion. As with ordinary storage/catalog reads, the data root and conventional lock files may be created. The lock contract covers cooperating Block processes; it is not an isolation guarantee against arbitrary concurrent changes to mounts, filesystem paths or settings by external software.

## Disposable tests and controls

`persistence/operation_namespace/tests.rs` calls the normal-build entry point using real `Locations`, `Catalog` and `Library`:

| Case | Observable result |
|---|---|
| Default and custom library/cache; ordinary member with synthetic played data | Creates an empty directory at the control root, refuses second creation, leaves complete settings and save bytes unchanged, keeps the same member. |
| Open `Library` at the proposed location, restore default settings through the shared-lease setup convention | First creation reports storage busy; destination absent, settings unchanged. After dropping the old Library, the same request succeeds. |
| Pre-existing file, empty directory, directory containing a plausible `owner`, live/dangling symlink | Refuses all, preserving file/marker bytes, link target and player save. Dangling target stays absent. |
| Prospective custom cache, custom library, or catalog game below case-equivalent reserved name | No directory created; complete `block.toml` unchanged. An ordinary edit to the conflicting game still succeeds. |
| Catalog resource re-resolves to a data-root ancestor while the actual game is separate | Refuses, preserves settings and retained world; restoring the nonoverlapping resource permits creation. |
| Default `preparations` tree has a dangling alias, unsupported catalog schema, or migration journal present | No creation or recovery; respective link, catalog and journal bytes preserved. |

macOS 27.0.1 arm64; rustc/Cargo 1.99.0. Private `CARGO_TARGET_DIR`, `TMPDIR`, `CARGO_PROFILE_TEST_DEBUG=0`, `CARGO_NET_OFFLINE=true`. The baseline storage filter passed 17 tests. Final commands:

- `cargo test --locked --offline -p block-launcher --lib <filter> -- --test-threads=1`: `storage::operation_namespace::tests::` **7 passed**; `storage::tests::` **17 passed** (15 storage, 2 session-host); `catalog::storage::fence::tests::` **4 passed**. No fixture redirection.
- `cargo check --locked --offline -p block-launcher --lib` and `cargo clippy --locked --offline -p block-launcher --lib -- -D warnings`: passed. Scoped rustfmt, Rust no-excuse and test-junk checks passed. Editor LSP diagnostics timed out; the compiler and Clippy completed. No full workspace or other-host run.

## Reconstructing the predecessor

Existing checkout on `main`, HEAD `4b3b845fc7da39ed162ef666538d3b10784df395`; empty staged diff, unrelated dirty work preserved. Only these four source/manifest paths constitute this layer (relative to `crates/block-launcher/`, SHA-256):

| Path | Predecessor | Implementation |
|---|---|---|
| `Cargo.toml` | `603c0a21b50aa33b8abad30edcfe019150268e9547d2433816e866494c684049` | `90db7e32387985d87cf9d643c03049f6f682d3af7cb33b284f56b91a81d7d7ce` |
| `src/persistence/storage.rs` | `4530f2e0d99aaabf36f219c0994ac2c3c81c504b772d05d6e7ea197bee79dc4f` | `40d8a283e6a1f0be4b6efd06d6a4e6742432a85eabd2f5560e35c0c69e998b63` |
| `src/persistence/operation_namespace.rs` | absent | `a4bc54157796f9e03799acf62a5649171afd9429d9024a4db7f2acadd6e22136` |
| `src/persistence/operation_namespace/tests.rs` | absent | `5fb093c846a6c5c2ed8dda8c644f68c29615724cf91dee0f425c19b8c11cf229` |

The two modified paths were clean at entry: use `GIT_MASTER=1 git show <HEAD>:<path>` **for those paths only**, omit the two new files, and retain the prior dirty checkout for all other paths. The tracked binary diff excluding those two paths matched the entry diff SHA-256 `cb342d67111cc26077f0299101922c2bdde0ab64fe11ff6ad2c196246e5f061d`. The manifest promotes the already locked Windows `same-file` dependency to all hosts; `Cargo.lock` is unchanged (`bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1`). Original escalation SHA-256 `3ac7ca67e2790c68b7e0b1009b4ccec784ad08a6c332bb5092ef6bf8e5fd083e`. Earlier gate/reverse patches remain applicable; not replayed for this disjoint change. The existing oversized storage owner gains only a module declaration and re-export; restructuring relocation is outside this slice. The new implementation and its tests measure 63 and 184 pure lines.

**Teardown:** task-owned `/usr/bin/caffeinate -i -t 3600` PID 22428 held `PreventUserIdleSystemSleep`; after release `ps -p 22428` returned 1 with no row, and `pmset -g assertions` succeeded without that PID. Fixture TMPDIR was empty after the tests. Removed and verified absent `/private/tmp/block-namespace-impl-irc2tzpg` including build and logs. No staging, commit, remotes, extra source checkout/copy, GUI or real game data.

**Still unimplemented:** durable ownership, reopen, protection against future ordinary path selections, writer integration, relocation/recovery policy, publication, capacity, and restart. Once the exclusive lock drops, this successful mkdir provides no continuing authority. Row 4 remains open.
