# Row 4 bounded-copy errno-retention repair

November 28, 2026 · macOS arm64 · focused repair evidence. The copy primitive
remains unwired; this note does not grant row-4 acceptance.

## Change

`crates/block-launcher/src/modpack/batch/copy.rs:48` now writes through
`NamedTempFile::as_file_mut().write_all(...)`. `NamedTempFile::write_all`
wrapped the underlying `File` error in a path error whose source chain omitted
the original `io::Error` and its raw OS code. Writing through the owned `File`
preserves the actual I/O error for `anyhow` while retaining the same-directory
temporary-file owner and existing sync, cancellation, no-replacement, and
cleanup flow.

Only `copy.rs` was changed as source. Its SHA-256 changed from
`9eb7117953cf1c6f726a20034d722a0d00a1c7bd640ebc0375b423cbb0b6824c` to
`45d5cb298554881874dc0c755a8685e595ffee0b4b177e34e4c60a223a0c512a`.
No test-only production seam, dependency change, module wiring, staging, Git
mutation, remote access, or extra checkout was used.

## Controlled write-error comparison

Ran an in-memory Rust test harness built from the checkout's `lib.rs`,
`modpack/mod.rs`, `batch/budget.rs`, and `batch/copy.rs`. The pre-repair
variant was formed in memory by restoring the original
`temp.write_all(&buffer[..count])?` line; the post-repair variant used the
actual on-disk source. The observer was added only to the disposable stdin
harness, not to production files.

The harness was run as a one-shot `python3 - <<'PY'` stdin program; it left no
script file. It invoked
`rustc --test --edition=2024 -D warnings -C debuginfo=0
-L dependency=/Users/zeithrold/Documents/Develop/Native/Block/target/debug/deps`,
assembling one `--extern name=path` argument for each of the 27 unique cached
rlibs matched against
`target/debug/.fingerprint/block-launcher-c9b76f06690073ff/test-lib-block_launcher.json`,
and wrote the test binaries and runtime files only under
`block-copy-errno-repair-*` temporary roots. Rust was
`1.99.0 (b940084d7 2026-09-28)`. `Cargo.lock` SHA-256 was
`bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1`; the
cached fingerprint SHA-256 was
`8cb7a2259d1cc8cc44ab2c8df22029a5557c9c43f58b69989090751e7ff4a28d`.
No Cargo resolution or build was run.

Each comparison ran in a child with `SIGXFSZ` ignored and soft and hard
`RLIMIT_FSIZE=1024` bytes. On the same filesystem, direct `File::write_all`
and `ProjectedFile::write` each attempted 10,000 bytes. The direct control
returned `FileTooLarge`, raw OS code `Some(27)`, after 1,024 bytes.
The observer invocation arguments were
`observer modpack::batch::errno_probe::compare_direct_file_and_projected_copy_write_errors --exact --nocapture --test-threads=1`.

| Source under test | Projected write error chain | Cleanup observation |
|---|---|---|
| Before repair | `[(FileTooLarge, None)]` | One stage entry remained: the unchanged `sibling` containing `retained`; the private temp was removed. |
| After repair | `[(FileTooLarge, Some(27))]` | One stage entry remained: the unchanged `sibling` containing `retained`; the private temp was removed. |

The before/after stdin SHA-256 values were
`c9edaba8b4a093179f1c37743d6926161321dbfe7524a6a5f1e4ed1a6d98ca72` and
`4ffd7d2a12a7f2fadbaf92a3f2fd891722c72e7234978f83eb0c0eb050326ba7`.
Their binary SHA-256 values were
`fe40d8d675f3cea57f428142ae2fba2f73cd94aad1487e079622a437e5cc654c` and
`cd6f8d389d2d2eb8c9126b8268c187787fd8d2a75bed5698fd312ac856fa14c1`.

The first disposable observer run selected its expected mode with compile-time
`option_env!`, so both binaries expected the pre-repair result; it exited
after showing the repaired chain contained `Some(27)`. The observer was
corrected to read the mode at runtime and the full comparison and owner tests
were rerun successfully. No production bytes changed between these runs.

## Actual-source offline tests and checks

The fixed-source harness ran the five existing owner tests from
`copy.rs::tests` with `--test-threads=1`: exact content and digest; short,
excess, or wrong-digest rejection; terminal reader error retention; EOF
cancellation cleanup; and destination conflict/no replacement. Result:
**5 passed, 0 failed, 310 filtered out**. The harness compiled the actual
on-disk owner and added no test hook to production.
The test invocation arguments were
`observer modpack::batch::copy::tests:: --test-threads=1`.

Commands and results:

```text
rustfmt --edition 2024 --check crates/block-launcher/src/modpack/batch/copy.rs
  passed

bash /Users/zeithrold/.omo/binary-runtime/5.1.84/plugin/skills/programming/scripts/rust/check-no-excuse-rules.sh crates/block-launcher/src/modpack/batch/copy.rs
  rust-programmer: no-excuse rules passed for 1 file(s).

awk '!/^[[:space:]]*$/ && !/^[[:space:]]*(\/\/|#|--)/' crates/block-launcher/src/modpack/batch/copy.rs | wc -l
  167

shasum -a 256 -c .omo/evidence/add-game-native-parity/task-3-target-evidence-reviewed-manifest.sha256
  passed for all 22 protected paths, both before and after the repair
```

The first checker invocation used the checkout-relative path
`scripts/rust/check-no-excuse-rules.sh`, which is not present in this checkout
and exited 127. Rerunning the installed checker at the absolute path above
passed. An editor diagnostic request timed out; no LSP result is claimed.

The unchanged batch-file hashes match their recorded baselines:

| File | SHA-256 |
|---|---|
| `budget.rs` | `8543ac9bb226c0220a4488b55663f47c30d01eac6141f8a263adafa5d78b3b23` |
| `capacity.rs` | `ff5e46015e1d468e247353e84b35b72eaa00e822fa6a92935c44d9f9631204e4` |
| `operation.rs` | `0c25f56e3621ea90e11e167ffe50bbf8dddaf44ab116f37ab7cbf19f59abba39` |

## Cleanup and limits

The disposable `block-copy-errno-repair-*` root was absent after the run; a
final search found no such roots. Task-owned `caffeinate -i -t 1200`, PID
`79629`, was observed preventing idle sleep and then terminated. A
post-termination process check and `pmset -g assertions` confirmed that PID
and assertion were gone.

The controlled failure is `EFBIG` from a 1 KiB process file-size ceiling. It
does not simulate `ENOSPC`, fill a volume, or establish power-loss durability.
No crash, forced sync failure, platform matrix, full workspace test suite, or
ordinary import/UI flow was exercised. The batch primitive remains unwired;
an independent re-gate is still required.
