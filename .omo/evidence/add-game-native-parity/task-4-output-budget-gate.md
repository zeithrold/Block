# Row 4 gate: standalone projected-output budget

**recommendation: APPROVE — unintegrated arithmetic module only.**  
**blockers: `[]`**

**originalIntent:** Check that projected output for concrete Plain imports can be costed before confirmation, without changing Block's current import behavior.  
**desiredOutcome:** Reject an oversized item or selection, count every independent destination, and return the complete measured and allowed totals for representable excess, regardless of selection order.  
**userOutcomeReview:** The reviewed bytes meet that accounting contract. No player can invoke this module through Block yet. This does not accept row 4, authorize a commit, or clear any integration gate.

## Independent checks, November 28, 2026

In the existing Block checkout on Darwin arm64, with `rustc 1.99.0 (b940084d7 2026-09-28)`, ran `rustc --test --edition 2024 -D warnings crates/block-launcher/src/modpack/batch/budget.rs -o "$d/tests"`, then ran that binary: four passed, none failed, skipped or filtered. Scoped `rustfmt --edition 2024 --check` also passed. A second, optimized verifier compiled from stdin imported the **same file by path** and called its accounting API with numeric inputs. Neither run used an archive or created game data.

| Criterion | Observation |
|---|---|
| Item ceiling | `(2,147,483,648 bytes, 100,000 entries)` passed. One more byte with an in-limit count, or one more entry with zero bytes, returned the exact measured pair and item ceiling. |
| Batch ceiling | Two copies of a maximal item returned `(4,294,967,296, 200,000)`. The standalone tests separately rejected `4,294,967,297` bytes and `200,001` entries even though the individual items fit. Both error fields matched expectations. |
| Repeated copies and order | Three copies of one `(1,610,612,736, 1)` projection returned measured `(4,831,838,208, 3)`, not the unique-source size. For entry excess, reversing three selections returned the *same* measured `(1, 200,004)` and allowed `(4,294,967,296, 200,000)`, not the first excessive prefix. The file's tests also check both orders for byte excess. |
| Overflow | Multiplication and addition beyond `u64::MAX` returned `BatchBudgetError::Overflow` independently for bytes and entries. The optimized verifier checked both input orders, including when a representable prefix already exceeded the policy ceiling. No wrap, panic or partial-limit result. |
| Empty input | Both `check_batch(&[])` and two copies of a checked `(0,0)` projection returned `(0,0)`. This is the identity for summing output, **not permission to import an empty selection**. `task-4-recovery-contract.md`, “Candidate selection and copy” §1, separately requires read-only preflight, eligible rows and explicit nonempty confirmation before allocating IDs. A real metadata-only item can have zero projected payload; these numbers establish neither its identity nor its eligibility. |

## Reviewed bytes and isolation

- Read `crates/block-launcher/src/modpack/batch/budget.rs` in full; SHA-256 `8543ac9bb226c0220a4488b55663f47c30d01eac6141f8a263adafa5d78b3b23`. It is an untracked addition (`??`), so its complete contents, not an empty tracked diff, were the review surface. The `batch/` directory contains only this file. `crates/block-launcher/src/modpack/mod.rs` declares no `batch` module. Searching `crates` outside the file found no `mod batch`, `mod budget`, source-path reference or call to `check_batch`.
- Read `.omo/evidence/add-game-native-parity/task-4-output-budget-claim.md` and `task-4-source-capacity-contract.md` in full. Checked `task-4-recovery-contract.md` for confirmation ownership. All evidence filenames here are relative to that same evidence directory.
- Confirmed the manifest identity against `task-3-target-evidence-gate.md`: `task-3-target-evidence-reviewed-manifest.sha256` hashes to `2255ed2831dd452729e6223c9d0d5e497f766cb76a28077f45768d287f03d82a`. Independently counted 22 distinct paths and ran `shasum -a 256 -c` from checkout root: **each named path OK**, including the actual parent `modpack/mod.rs` and both mixed UI files. This checks current bytes against the previously reviewed bytes, not the entire checkout history.

## Programming and overfit review

Consulted installed `programming` (including Rust and testing/junk-class references) and `remove-ai-slops`. Reviewed all four tests and the production path. Retain each: the item and batch boundary tests exercise different gates; the repeated-copy/order test detects a unique-source charge or early limit return; the overflow test distinguishes an unrepresentable total from representable excess in either counter. Expected totals come from the contract, not another call to the implementation. None is deletion-only, a removal certificate, excessive, tautological, a mock echo or an implementation mirror. The tests operate on totals: the comment about 99,999 leaves is an illustration, not evidence of directory projection.

`ItemOutput` prevents unchecked projections reaching the batch API, `NonZeroU64` excludes zero copies, and byte and entry types distinguish units. A borrowed slice and two checked counters need no copy expansion, I/O, parser, normalization, extraction or test-only production hook. No maintenance or scope blocker found. Source is below the 250-line threshold. The absence of production callers is **required** at this gate.

**Evidence gaps:** No separate row-4 code-review report, preexisting manual QA matrix or notepad path was supplied. The executor receipt lists mutation checks but does not document both skill perspectives and every overfit class; that coverage cannot be attributed to a prior reviewer. The direct review and observations above are the evidence for this gate. I did not replay the executor's mutations. Correct unique path counts, source selection, streamed size/integrity, per-volume capacity, publication, retry and player-facing confirmation remain unverified here by design. No workspace Cargo, native app, remote run or exploit fixtures.

**Cleanup:** Both compiler outputs were in `/private/tmp/block-budget-gate.uP5FF32t`; removed the directory and verified its absence. The runs were short; no task-owned inhibitor or background process was started. No source edits, staging, commit or additional checkout. Toolkit status returned `ULW_LOOP_PLAN_MISSING` with no `currentAttemptDir`; used the explicitly assigned report path.
