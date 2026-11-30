# Row 4 — permanent confirmation write errno regression

**PASS for the focused regression. Row 4 remains open.** November 28, 2026 · macOS arm64.

Exact selector:

```text
modpack::batch::operation::write_failure::failed_confirmation_write_preserves_raw_errno_without_publishing
```

`operation.rs` gains only `#[cfg(all(test, unix))] mod write_failure;` beside its tests. Removing those added lines and blank separator reproduces the original owner byte for byte (SHA-256 `d9e747075a81a005766131a6ccb83fdbfdede628287c93a95deec82150c25b15`). The adjacent test calls the actual publication boundary without changing authority, schema, or wiring. The existing foreign-header test covers a collision at persist, not loss of the raw error at write. The fence issues permissions before it calls `publish`; this regression deliberately does not drive those earlier writes.

The parent creates a private temporary namespace and writes an unrelated sentinel. Following the fence test's shell-child pattern, only the exact child runs with `RLIMIT_FSIZE=0` and `SIGXFSZ` ignored. The parent requires one test to run and one to pass. In the child, a direct underlying `File::write_all` of the same frozen bytes fails with `FileTooLarge` and a raw OS error and leaves its control file at zero bytes. The control is removed before publication. With the publication error still alive, the test checks that the header is absent, the sentinel is the only directory entry (no temp), and its bytes are unchanged. It then compares the raw OS error in the typed error chain to the direct control. `27` was observed on this host, not encoded in the test. This is **`EFBIG`, not `ENOSPC`**.

## Exact red and green

Used the established bounded-copy stdin lane from `task-4-confirmation-write-errno-gate.md`: cached `rustc 1.99.0 (b940084d7 2026-09-28)`, `aarch64-apple-darwin`, `--test --edition=2024 -D warnings -C debuginfo=0`, 27 cached extern rlibs uniquely matched to the launcher test fingerprint. Only stdin module-directory glue was needed; both builds loaded the same permanent test file from the checkout. The inputs differed only in `temp.as_file_mut().write_all` versus `temp.write_all`. Stripping the additive declaration from the reversed owner reproduced the pinned old owner SHA-256 `143ac88005a1050380eee55c9fcc2dc97377ffa2b8075eaece142a473f047970`. No receiver was reverted on disk.

Both builds exited 0. Both ran the selector above with `--exact --nocapture --test-threads=1`; zero ignored or measured, 352 filtered out in each harness.

| Receiver | Exact outcome |
|---|---|
| Old, hash-verified | **Red:** outer and limited child each ran one test; both exited 101. Cleanup and sentinel assertions were reached and passed before the raw comparison failed: `None` versus the control's `Some(27)`. |
| Actual checkout | **Green:** outer run exited 0, one passed, zero failed. Its success required the exact child count and all error and namespace assertions. |

| SHA-256 artifact | Value |
|---|---|
| Red stdin | `cd296f3090756edc6cd3f2984938a56f9943fe23839a0de9409bc69536d33b38` |
| Green stdin | `af0865679e969ed7631ba5d976f95361e511c7fab70333607e6a6e5d5762528a` |
| Red executable | `3dcad54de87fb0bab21c46a0461db4763a36c840643e5baef32f0035e04cf130` |
| Green executable | `a11c79e6c28704bf0066dddc413fd8c15b251c718b74e0dbf7afe906f6fe6b63` |
| Patched owner | `64cafe11af25fe20c924f83adbf025ce7cbc981485f916024185f2d56583754b` |
| Retained test | `c31f07b88fa0cb0dc3dae287885489317c86e6fb146a9fca11b72c81fe040790` |

The completed monitor rechecked the owner, test, `Cargo.lock`, launcher test fingerprint, and cached `tempfile` rlib against their pre-run hashes. Scoped `rustfmt --check`, the Rust no-excuse checker, and the test-junk checker passed. The owner was already over the programming size guideline (258 nonblank, non-comment lines; now 260); it was not refactored because the authorized owner change was declaration-only. The test is 85 such lines.

## Teardown and limits

Both attempts used the actual JS `tool.monitor` binding. `mon_M32525DP4NEEQ8W4` exited 1 before tests on nested module lookup (`E0583`); only stdin directory glue was corrected in the same lane. `mon_3FJ4FB988JTKMK1B` exited 0. Both used an owned `caffeinate -i -t 190` (PIDs 95219 and 96030). Before use, `ps` showed each process and `pmset` showed its `PreventUserIdleSystemSleep` assertion. After teardown, `ps` returned 1 with no row and `pmset` had no assertion for either owned PID. Both disposable roots were verified absent.

No Cargo resolution, full suite, platform matrix, disk fill, forced sync or persist failure, catalog permission test, or crash-durability claim. No Git, network, other hosts, alternate checkout, or plan/ledger edits.
