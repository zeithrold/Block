# Bounded-copy errno re-gate — November 28, 2026

**recommendation: APPROVE** — `IO-RETENTION` is closed for the repaired, unwired regular-file copy primitive. **blockers: []**. Not a row-4 acceptance.

**originalIntent:** Preserve the real I/O failure when a private staged copy cannot finish. **desiredOutcome:** The caller can recover the same typed OS cause as a direct file writer; failure leaves neither a destination nor a temporary sibling and does not disturb unrelated files. **userOutcomeReview:** Observed all three properties on the repaired source. No importer or UI was exercised.

## Reproduction of the former blocker

Built a fresh test executable from this checkout. In a disposable child only, ignored `SIGXFSZ` and set and checked soft/hard `RLIMIT_FSIZE=(1024,1024)`. A direct `std::fs::File::write_all` and the actual `ProjectedFile::write` attempted the same 10,000 bytes at the same destination in the same private directory. Measured the failed direct file and removed it before invoking the copy. Queried the returned `anyhow::Error::chain()` by downcasting each link to `std::io::Error`, not by parsing messages. Compared `(kind(), raw_os_error())` to the independently measured control. With the error still alive, enumerated every directory entry, read the unrelated sibling and checked that the intended destination did not exist.

```text
Direct:  FileTooLarge, Some(27); control file stopped at 1024 bytes
Copy:    public chain I/O causes [(FileTooLarge, Some(27))]
Stage:   ["prior"]; sibling still contained b"keep me"; destination absent
```

`modpack::batch::write_errno_regate --exact --nocapture --test-threads=1`: **1 passed**. Compare the original independent `task-4-bounded-copy-gate.md` observation: same direct control, but copy chain `[(FileTooLarge, None)]`. At `crates/block-launcher/src/modpack/batch/copy.rs:48`, the write now targets the underlying `File`; the `NamedTempFile` still owns cleanup and no-clobber publication. Replacing just `temp.as_file_mut().write_all` with `temp.write_all` **in memory for hashing only** reproduced the entire previously rejected file hash (`9eb7117953cf1c6f726a20034d722a0d00a1c7bd640ebc0375b423cbb0b6824c`). No other source or retained test change in this file.

`modpack::batch::copy::tests:: --test-threads=1` in a separate, unlimited-by-this-probe process: **5 passed, 0 failed**. The assertions cover exact content and actual digest with/without preview; short, excess and wrong-digest rejection; terminal read error at length zero and after multiple buffers; cancellation before publication with sibling preservation; and no replacement or temp leak on conflict. These five did not catch the original errno defect: its regression evidence is the separate direct-control comparison, not the owner-test count.

## Checked artifacts and scope

- Read full `.omo/evidence/add-game-native-parity/task-4-bounded-copy-errno-repair.md`, prior `task-4-bounded-copy-gate.md` and actual `batch/copy.rs`. Scope remains that of the original `task-4-bounded-copy-claim.md` and `task-4-recovery-contract.md`. Fresh stdin glue extended actual `crates/block-launcher/src/{lib.rs,modpack/mod.rs}` with `mod batch { mod budget; mod copy; … }`; rustc loaded both owners from their on-disk paths. Outside `batch/copy.rs`, no `mod batch`, batch/copy source reference or `ProjectedFile` reference found under `crates`.
- macOS arm64, `rustc 1.99.0 (b940084d7 2026-09-28)`, `--test --edition=2024 -D warnings -C debuginfo=0`, working directory `crates/block-launcher/src`, 27 uniquely matched cached `--extern` rlibs from `target/debug/deps` and `target/debug/.fingerprint/block-launcher-c9b76f06690073ff/test-lib-block_launcher.json`. No Cargo resolution or previous executable used. SHA-256: stdin `2e3ef6a054c52ca0f18338c332cc8a2ad3810d184cb7d2720f35a0329c1fb398`, executable `a3f312dac6f2df2ca9be9496982783a559b6528b980a6cce46544161cc2bd2df`.
- Before **and** after: `shasum -a 256 -c .omo/evidence/add-game-native-parity/task-3-target-evidence-reviewed-manifest.sha256` returned OK on all 22 named protected paths. Manifest SHA-256 `2255ed2831dd452729e6223c9d0d5e497f766cb76a28077f45768d287f03d82a`. `Cargo.lock` = `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1`; cached fingerprint = `8cb7a2259d1cc8cc44ab2c8df22029a5557c9c43f58b69989090751e7ff4a28d`. Both matched before and after, as did the batch files:

| Under `crates/block-launcher/src/modpack/batch/` | Verified SHA-256 |
|---|---|
| `copy.rs` (repair) | `45d5cb298554881874dc0c755a8685e595ffee0b4b177e34e4c60a223a0c512a` |
| `budget.rs` | `8543ac9bb226c0220a4488b55663f47c30d01eac6141f8a263adafa5d78b3b23` |
| `capacity.rs` | `ff5e46015e1d468e247353e84b35b72eaa00e822fa6a92935c44d9f9631204e4` |
| `operation.rs` | `0c25f56e3621ea90e11e167ffe50bbf8dddaf44ab116f37ab7cbf19f59abba39` |

**Programming / remove-ai-slops:** Direct review found one write-receiver change and no new error wrapper, extraction, parsing, normalization or test seam. Rechecked the five owner tests: distinct observable outcomes, no deletion-only/removal certificates, tautologies, excess cases or algorithm mirrors. Scoped rustfmt, programming Rust no-excuse checker and test-junk checker passed. The prior independent report explicitly covers both skill perspectives and the test classes; the repair note alone does not. No separate repair code-review or notepad path supplied; no retained owner test for the OS file-size limit. Neither gap invalidates the measured re-gate. Toolkit status returned `ULW_LOOP_PLAN_MISSING` with no `currentAttemptDir`; used the requested evidence filename.

**Limits:** This failure was `EFBIG`, not `ENOSPC`; no disk fill, archive input, importer integration, crash, forced sync failure, workspace suite, UI, or cross-platform run. The boundary still assumes an already-charged destination in a stable private stage and an immutable admitted reader exposing real EOF/errors. Sync of the file before persist does not establish parent-directory or power-loss durability.

**Cleanup:** After tests, the only entry in `block-errno-regate-y1pdk23c` was the fresh executable; unlinked it, verified the empty directory, then verified the root absent. Task-owned `caffeinate -i -t 600` PID 80364 held `PreventUserIdleSystemSleep`. Released that PID only; `ps -p 80364` returned 1/no row, and `pmset -g assertions` no longer listed it. No Git, remote, extra checkout, source edits or persistent fixtures. This report is the only checkout write.
