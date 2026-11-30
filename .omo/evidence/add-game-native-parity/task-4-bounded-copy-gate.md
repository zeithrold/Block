# Row 4 bounded-copy gate — November 28, 2026

**recommendation: REJECT** — one failed criterion on the unwired primitive. No product edits.

**originalIntent:** Preserve a user's files when a future batch import stages one already-charged regular file. **desiredOutcome:** land the exact bytes without replacing another file, or leave no output and return a classifiable cause. **userOutcomeReview:** the file-content and publication checks passed. The caller can distinguish a write failure by `ErrorKind`, but cannot recover the underlying OS write error through the public error chain as claimed. Neither import route currently invokes this code; there is no change to the user's import UI or catalog.

## Blockers

- **violatedCriterion: IO-RETENTION** (dispatch: “typed underlying I/O error retention”; `task-4-bounded-copy-claim.md:15`, explicitly including write errors). **evidencePointer:** `crates/block-launcher/src/modpack/batch/copy.rs:48`; controlled write comparison below. On the same filesystem and with the same process limit, `File::write_all` returned `FileTooLarge / Some(27)`; the only downcastable `io::Error` in the returned `anyhow::Error::chain()` was `FileTooLarge / None`. This is **not** a requirement that the first error be bare: the original was unavailable anywhere in the public chain. Retaining a kind and rendering path context is not retaining the underlying typed cause for the caller. No lost data or misclassified `ErrorKind` observed.

**Controlled write comparison.** Ran just the observer test in a child with `SIGXFSZ` ignored and soft/hard `RLIMIT_FSIZE=1024`. No volume was filled. A direct fresh file and a `ProjectedFile` in the same disposable parent each attempted 10,000 bytes of value 77. Direct write stopped at 1,024 bytes with Darwin `EFBIG`. The first probe failed on raw errno equality; a second compared against the direct control and showed tempfile's private `PathError` in Debug. The final probe checked cleanup first, then searched **all** public chain links, not display/debug strings:

```text
clean stage; retained unrelated sibling
control Os { code: 27, kind: FileTooLarge, message: "File too large" }; chain I/O causes [(FileTooLarge, None)]
modpack::batch::typed_write_cause ... FAILED  [exit 101]
```

Mechanism checked in locked local `tempfile-3.27.0/src/file/mod.rs:1030–1034`: `NamedTempFile::write_all` decorates the inner file error. `src/error.rs:5–19,35–43` wraps it in a new `io::Error` with the same kind, and private `PathError::source()` forwards to the inner error's *source*, not the inner error itself. Re-gate when the underlying file write cause can be recovered, even if context is added. This test is not an ENOSPC injection.

## What passed on the actual source

| Criterion | Independent evidence |
|---|---|
| Exact and zero length; actual SHA-256 | Clean `0` and `133331` byte inputs, both with and without preview, produced the expected file contents, one final entry and the independently computed Python `hashlib` digest. The latter payload was `i % 251` delivered in at most 101-byte reads. Hashes: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`, `9e4dae1ad8a19870e1a121fd0e2f959aa19f2b6ca9d6bc811dea5e517555e9bc`. Focused short/long/incorrect preview cases rejected without landing. |
| True EOF; pre-write ceiling | On the original reader's terminal callback after 0 and 65,539 bytes, the destination was absent. Held an open handle to the temporary file; returned either excess bytes or `io::Error::from_raw_os_error(5)`. After return, that handle contained exactly the charged payload, never the extra byte. Directory empty. Excess returned `InvalidData`, terminal error retained raw 5; this distinguishes synthetic limit exhaustion from clean EOF. |
| Cancellation; isolation | Pre-cancelled observer never touched its reader and created nothing. Retained EOF-cancellation test actually observed the staged `abc`, absent destination and cancellation; after return only the prior sibling remained, unchanged. `copy.rs:69–73` polls after file sync and before persist; it does not promise cancellation racing after the poll wins. |
| No replacement; cleanup | Focused conflict test preserved the original bytes. In a separate observer the name was first occupied **at the terminal read** by `other writer`; persist returned `AlreadyExists` and that file alone survived. Even the controlled write failure above removed its temp without altering the unrelated sibling. |

## Review surface and provenance

- Read full `task-4-bounded-copy-claim.md`, `task-4-recovery-contract.md`, and full new `crates/block-launcher/src/modpack/batch/copy.rs` as the delta. Checked plan `.omo/plans/add-game-native-parity.md:113–119`, dispatch `.omo/ulw-execute/ledger.jsonl:159–160`, `src/{lib.rs,modpack/mod.rs,modpack/batch/budget.rs,modpack/archive/intake.rs}` under `crates/block-launcher`, `archive.rs::check_cancel`, and the locked tempfile file/persist implementation. No external material or Git required.
- macOS 27.0.1 (26A434), arm64, `rustc 1.99.0 (b940084d7 2026-09-28)`. Fresh stdin crate roots extended the real `lib.rs` and `modpack/mod.rs` only in memory; `mod batch { mod budget; mod copy; … }` loaded actual on-disk owners. `rustc --test --edition=2024 -D warnings -C debuginfo=0`, existing `target/debug/deps`, 27 uniquely matched cached extern rlibs using fingerprint bytes, as in the claim's offline recipe. No executor binary reused. `Cargo.lock` = `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1`; `target/debug/.fingerprint/block-launcher-c9b76f06690073ff/test-lib-block_launcher.json` = `8cb7a2259d1cc8cc44ab2c8df22029a5557c9c43f58b69989090751e7ff4a28d`.
- First build stdin/exe SHA-256 `81f1e80ab20b7311d4f6b4bcff13eb25e2d0e221b6b9c6cc575fde73a8bd4972` / `7fa7cbc826795511e8616ae0c847fa457751ef6b7017b0fba1ff2c089de2d27f`: all five focused owner tests and four independent tests passed; independent write-error test failed. Direct-control build `c5fd677ea0e853e459b9da82b4ea1ca9de6e5fd2b3a8cf7cc4835d227cd52e2e` / `3b720d2ac3ee8f1a2f54a0d2f16c3f92cc04213d1c06bc106f990868d757d233`; public-chain build `3e9a2957f14d1d14f5dbf5471846dbdcce9376af110c867cbf2a2226e76a281c` / `5ab4e13857199414b5ac9bffb1b8b195e291bf44faee6ad7c6198bb008604ec4` independently confirmed the same defect.
- Before and after: `shasum -a 256 -c .omo/evidence/add-game-native-parity/task-3-target-evidence-reviewed-manifest.sha256` reported OK on each of the 22 named paths, including both UI files and the modpack root. Manifest SHA-256 `2255ed2831dd452729e6223c9d0d5e497f766cb76a28077f45768d287f03d82a`. Batch module hashes below match the prior `task-4-operation-header-gate.md` references and the current claim for `copy.rs`. No `mod batch`, `batch/copy` include or `ProjectedFile` reference outside the new file found in `crates`; no batch module root on disk.

| `crates/block-launcher/src/modpack/batch/` | SHA-256 |
|---|---|
| `budget.rs` | `8543ac9bb226c0220a4488b55663f47c30d01eac6141f8a263adafa5d78b3b23` |
| `capacity.rs` | `ff5e46015e1d468e247353e84b35b72eaa00e822fa6a92935c44d9f9631204e4` |
| `operation.rs` | `0c25f56e3621ea90e11e167ffe50bbf8dddaf44ab116f37ab7cbf19f59abba39` |
| `copy.rs` | `9eb7117953cf1c6f726a20034d722a0d00a1c7bd640ebc0375b423cbb0b6824c` |

## Direct programming / remove-ai-slops review

Consulted both skills, the Rust and testing READMEs, and `references/testing/junk-classes.md`. All five retained tests are **R**: `copy.rs:97` detects wrong bytes/digest; `:112` detects accepted short, excess or mismatching bytes; `:140` detects hidden terminal errors; `:157` detects publishing after observed cancellation or disturbing a sibling; `:182` detects clobber or leaked temp. Actual filesystem state plus independent input facts, not call transcripts. No deletion-only/removal certificate, tautology, copied inventory, excessive duplicates, or algorithm-mirroring assertions. The missing write-error case explains why those green tests did not prove the stronger claim. The reader helper is test-only; production adds no test hook, extra extraction pass, parsing, normalization or duplicated projection policy. `archive::intake::hash_copy` alone has no pre-write ceiling. No other maintenance or scope blocker identified. Scoped rustfmt, Rust no-excuse checker and test-junk checker passed; 167 lines by the skill rule. No mutations or full workspace run.

**Review-input gap (note):** no separate code-review report, notepad path, or separate manual-QA artifact for this slice was supplied. The claim includes a test matrix and mentions lint/test-junk checks, but does not explicitly document every overfit/slop category. Those reports are not substitutes for the source review and file observations above. Toolkit JS `status()` returned `ULW_LOOP_PLAN_MISSING`, no `currentAttemptDir`; used the exact dispatch evidence path.

**Limits:** The caller must supply an already-admitted immutable, full, terminal-error-exposing reader, a validated private destination with a stable parent and a once-charged length. The no-preview digest identifies the emitted bytes; it does not authenticate the producer. No producer integration, directory publication, capacity guarantee, catalog change, restart, or ordinary import/UI behavior tested. `sync_all()` on the staged file is before persist; no parent sync or power-loss guarantee. Tempfile's local Unix no-replace path can fall back to hard-link then best-effort unlink; these normal cleanup observations are not a universal atomicity promise. No forced sync failure, crash test, ENOSPC, crafted archives, GUI or remote runs.

**Cleanup:** All three disposable roots (`block-bounded-gate-txy7ihyl`, `block-bounded-control-my0r8wd6`, `block-bounded-chain-0c7emyp_`) verified absent. Task-owned `/usr/bin/caffeinate -i -t 900`, PID 78511, observed via `pmset` holding `PreventUserIdleSystemSleep`; released that PID only. `ps -p 78511` exited 1 with no row and `pmset -g assertions` had no matching PID. Only this evidence report was written in the checkout; no staging, extra source checkout or permanent fixture.
