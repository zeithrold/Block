# Row 4 — current-only batch operation records

November 28, 2026 · macOS arm64 · existing checkout · test-only scope.

`Header::reopen` already reads the named regular file with a size bound, decodes it into the current shape, and calls `Header::validate`, which rejects any version other than `1`. It then checks the filename/operation binding and canonical bytes. Reopen does not open the source or write a record. In test-only catalog recovery, `resume` calls `commit_membership`; that function takes the existing storage lease and reopens the header before entering the catalog write transaction. No reader, writer, version, decoder, catalog schema, pack format, or Minecraft format changed. No production adoption or migration was added.

The adjacent fence suite uses its existing `Fixture::new` → `Confirmation::freeze` → `confirm` → `publish` path for a genuinely confirmed disposable operation. The positive control reopens the published version 1 record and checks the operation UUID, confirmed instance UUID, source locator, and unchanged record bytes. The negative case replaces only the version token with `2`, preserving canonical spelling and all other fields. Real `resume` must fail specifically with `unsupported confirmation version` rather than a parse, canonicalization, or binding error. It then checks exact bytes of the rejected record, disposable source sentinel and disposable `block.toml` (the latter contains a comment an ordinary catalog rewrite would strip). Existing lock files are part of fixture setup; this is not a claim that recovery performs no locking or metadata I/O.

The test guards the persisted format and recovery wiring. Existing successful recovery and no-clobber publication tests do not exercise version rejection through this caller. Dropping the version guard would reach later checks instead of returning the expected unsupported-version outcome; a repair or rewrite would break the byte assertions. No production seam or mock was added. Existing test bytes were preserved exactly; excluding the insertion reconstructs the input file byte for byte. `fence/tests.rs` is 220 pure LOC; if it grows again, move the format-specific test into an adjacent test module rather than expanding the shared lifecycle test file.

## Separate limit: older writers

Current-only record parsing is not writer exclusion. An older binary that can write the same catalog and does not implement a newer reservation/revocation contract can still make catalog changes without consulting the operation record. For example, a deletion that fails to revoke a still-live first-insert permission could leave a stale retry eligible to reinsert the removed member if the remaining checks pass. Even a shared lock would only serialize such writes, not make the older writer honor a reservation. This is a conditional consequence of the protocol, not a tested older-binary outcome or a claim that an older binary can or cannot write a particular catalog. No older binary ran; no cross-version exclusion or production recovery guarantee is established.

## Exact verification

```sh
CARGO_TERM_COLOR=never CARGO_NET_OFFLINE=true cargo test --locked --offline -p block-launcher --lib catalog::storage::fence::tests::operation_reopens_only_current_version_without_rewriting -- --exact --nocapture
```

Eval monitor `mon_X9RZ411JHYZPZ32J`; durable log `/tmp/block-current-only-f379fd24-d107-4966-9937-bd81f2d8bf8d.log`. The terminal output is also preserved here:

```text
INHIBITOR pid=72018 timeout=660s
running 1 test
test catalog::storage::fence::tests::operation_reopens_only_current_version_without_rewriting ... ok
test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 351 filtered out; finished in 0.03s
CARGO_EXIT=0
TEARDOWN pid=72018 ps_exit=1 pmset_exit=0 remaining_assertion_match=0
TERMINAL wrapper_exit=0
```

The first monitor wrapper exited `2` on shell quoting before opening the log, launching an inhibitor, or running Cargo; the corrected wrapper ran Cargo once. It stopped and reaped only its own bounded `/usr/bin/caffeinate -i -t 660`; `ps` found no such PID and `pmset -g assertions` succeeded with no match. No denial occurred. The editor's automatic LSP check timed out; the exact Cargo test compiled the changed test successfully. No additional test, mutation, lint, full-suite check, Git operation, network access, other host, permission change, additional checkout, or real-data test was run. This is not production adoption approval.

## Scoped SHA-256 (before → after the test)

`Same` means the exact SHA-256 shown in the preceding column. The report itself did not exist before this work; its post-write digest is reported separately to avoid hashing a self-referential document.

| Path | Before | After |
| --- | --- | --- |
| `crates/block-launcher/src/catalog/storage/fence/tests.rs` | `271e78298fb74f462082df816121d503530cc6239ff89d0c4a88b13a474608e3` | `20e77ef61d3a46abbe4aff837897e443be70fdbc7a367622b6bf2a318051b914` |
| `crates/block-launcher/src/modpack/batch/operation.rs` | `143ac88005a1050380eee55c9fcc2dc97377ffa2b8075eaece142a473f047970` | Same |
| `crates/block-launcher/src/catalog/storage/fence.rs` | `726b6745bc5a5de8215eb89afa182eb4e70b20def33e46841414a9c9c04d089b` | Same |
| `crates/block-launcher/src/catalog/storage.rs` | `a3e82c3901fca6d2dacf9115b578788cbf1a2f86e9a4c91e915befbd16dbd1f1` | Same |
| `crates/block-launcher/src/persistence/storage.rs` | `40d8a283e6a1f0be4b6efd06d6a4e6742432a85eabd2f5560e35c0c69e998b63` | Same |
| `crates/block-launcher/src/modpack/mod.rs` | `1ae3f32db1e0e3ba0af9938bf17f24a6f185e81a02493c8cba9df40dfaa94b6f` | Same |
| `crates/block-launcher/src/modpack/batch.rs` | `b8c98efe30eae9ea5bfa17dddc13b6c8d812d4ddf460394d918bb900c63792ce` | Same |
| `crates/block-launcher/src/persistence/config.rs` | `116a51498077713f988e4208115339c28946ab6e9f3b6f40d61e66169e093b45` | Same |
| `crates/block-launcher/Cargo.toml` | `603c0a21b50aa33b8abad30edcfe019150268e9547d2433816e866494c684049` | Same |
| `Cargo.toml` | `84ec83fe9e7b0bb9ecaf7cd605cde8d4587f458d6d81db526dc3f58a892cd09c` | Same |
| `Cargo.lock` | `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1` | Same |
