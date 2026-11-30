# Row 4 — independent gate for the permanent confirmation write regression

**PASS for the pinned source and exact macOS arm64 regression. Row 4 remains open.** November 28, 2026.

## Source identity and test design

Both SHA-256 pins matched before and after runtime. Paths are relative to `crates/block-launcher/src/modpack/batch/`.

| File | SHA-256 |
|---|---|
| `operation.rs` | `64cafe11af25fe20c924f83adbf025ce7cbc981485f916024185f2d56583754b` |
| `operation/write_failure.rs` | `c31f07b88fa0cb0dc3dae287885489317c86e6fb146a9fca11b72c81fe040790` |

Removing the single `#[cfg(all(test, unix))] mod write_failure;` declaration (two lines and its blank separator) in memory gives `d9e747075a81a005766131a6ccb83fdbfdede628287c93a95deec82150c25b15`, exactly the owner in `task-4-confirmation-write-errno-gate.md`. Reversing only the write receiver in that result also matches the prior pre-fix pin `143ac88005a1050380eee55c9fcc2dc97377ffa2b8075eaece142a473f047970`. No owner bytes were changed on disk. The fix still writes the frozen bytes through the underlying `File`; `NamedTempFile` still owns cleanup and `sync_all` still precedes `persist_noclobber`.

**Retain.** The parent creates a fresh private namespace and writes `prior` before spawning. Like the existing fence child example, it invokes `/bin/sh`, but here it requires both `trap '' XFSZ` and `ulimit -f 0` to succeed before `exec "$@"`. The child inherits the zero file-size limit and ignored `SIGXFSZ`; the parent does not change its own limit or signal disposition. Quoted argv passes the current executable, the current test's full libtest name under `--exact`, and `--test-threads=1`. The child marker is set only on that command, and the independent Cargo run starts from a clean environment without it. Child exit success alone is insufficient: the parent requires both the exact `running 1 test` line and a summary with one passed, zero failed, ignored or measured. Zero matches cannot pass.

The child reads the sentinel, freezes a real confirmation, and directly writes the same nonempty frozen bytes through `File::write_all` to a control temp in the same namespace. It requires `FileTooLarge` and a present raw OS code, checks a zero-byte control, then removes it. The real `Confirmation::publish` must fail. While its returned error is still alive, the test requires the computed header to be absent, the directory to contain exactly `prior` (no leaked temp or other entry), and the sentinel bytes to be unchanged. It downcasts the typed error chain and compares its raw OS code to the independent control, not to error text or a hardcoded number.

The credible regression is a return to `NamedTempFile::write_all`: cached `tempfile` 3.27.0 wraps the error with path context, retaining the kind but hiding the raw code from the exposed chain. The implementation receipt records the hash-verified old receiver failing with `None` versus `Some(27)` after the namespace checks; that red was reviewed, not rerun here. The existing foreign-header test checks a persist collision, and the fence example checks catalog configuration write failure. Neither guards raw errno at this distinct write boundary. No production injection seam was added. The fence fixture takes the storage lease and issues owner bindings and first-insert permissions before calling `publish`; this test deliberately isolates the later write.

## Independent exact run and cleanup

Used the established locked/offline focused Cargo lane on the existing checkout: installed `rustc 1.99.0 (b940084d7 2026-09-28)`, host `aarch64-apple-darwin`, and `cargo 1.99.0 (5f94df478 2026-08-27)`. Used the local Cargo cache, a disposable target and private HOME, TMPDIR and XDG directories. No stdin lane or fallback was used.

```sh
cargo test --locked --offline -j 6 -p block-launcher --lib \
  modpack::batch::operation::write_failure::failed_confirmation_write_preserves_raw_errno_without_publishing \
  -- --exact --nocapture --test-threads=1
```

The actual JS `tool.monitor` returned `mon_HWAW7KGKC6YM4S60` / `bash_1`. One outer test matched: **1 passed, 0 failed, 0 ignored, 0 measured, 352 filtered out** in 0.02 s. Outer test/Cargo, count check, lane and watcher all exited 0. The count check independently required the named success line and the one-test summary, and rejected synthetic zero-match and missing summaries before launch. The limited child exited 0 and reported one run/one pass with no failures, ignores or measurements as required by the passing parent; child stdout, including its filtered count and raw errno number, was captured by the test, not independently printed.

Cargo's reported executable was `target/debug/deps/block_launcher-f3a119f7127d3f75` inside the disposable root, SHA-256 `98bcfe3f8477d2df8bcb077dda979240deabc1b7ca82d0b8d75fb1d16b81276f`. Both source pins and `Cargo.lock` (`bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1`) were unchanged. No rerun occurred.

The lane owned `/usr/bin/caffeinate -i -t 900` (PID 96480). Before testing, `ps` identified it as the lane's child and `pmset -g assertions` showed its `PreventUserIdleSystemSleep` assertion. Teardown killed and reaped the owned process. The lane and a separate post-exit check both found `ps` exit 1 with no row and `pmset` exit 0 with no assertion for PID 96480. The separate `lstat` returned `ENOENT` for `/private/tmp/block-row4-errno-gate.K2uOpZue`.

The Darwin limit failure is **`EFBIG`, not `ENOSPC`**. The prior witness printed raw code 27; the installed Darwin SDK identifies 27 as `EFBIG` and 28 as `ENOSPC`. This run confirmed the typed control and raw-code equality, not a full-disk path. **Linux was not run.** No broader tests, production publication or permissions flow, forced sync/persist failure, or crash durability were verified. No product edits, Git, source copies/checkouts, network or other host, disk fill, user data, child agents or goals. This receipt is the only checkout write.
