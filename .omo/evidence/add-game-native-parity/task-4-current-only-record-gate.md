# Row 4 gate — current-only operation record

**recommendation: APPROVE — current-only record regression only.** **blockers: []**

**originalIntent:** Add regression coverage for the existing test-only membership recovery path, not a production writer or migration. **desiredOutcome:** A confirmed current record can be read back; an otherwise identical unsupported record is rejected for its version, leaving the record, catalog and source contents intact.

**userOutcomeReview:** `crates/block-launcher/src/catalog/storage/fence/tests.rs:163–200` starts from a real fixture publication. `Confirmation::freeze` assigns the operation and instance IDs and emits v1; `confirm` creates the independent binding and permission and calls `publish`. The positive control reads that published record via `Header::reopen` and checks the operation ID, exactly one confirmed instance with the expected ID, the original locator and the unchanged bytes. The test changes only the first canonical `"version":1,` to `"version":2,` and checks the substitution took effect. Real `resume` must then return `unsupported confirmation version`. A generic failure, including a later owner-digest mismatch, would not pass. The test re-reads all three files after the call: the rejected record must still contain v2, the comment-only `block.toml` must retain its comment, and `fixture.zip` must retain its disposable source bytes.

`modpack/batch/operation.rs:171–172,229–251` rejects versions other than 1 after bounded reading and typed decoding, before filename/ID and canonical-byte checks. `catalog/storage/fence.rs:91–165` reopens before starting the write transaction; `resume` cannot proceed to permission consumption on this error. The storage lease can still read configuration and open a lock. The assertions prove final contents, not absence of metadata I/O or an identical-byte rewrite. `catalog/storage.rs:2–3` and `modpack/batch.rs:14–15` keep these paths test-only.

## Byte scope and checked artifacts

In `.omo/evidence/add-game-native-parity/`, read `task-4-current-only-record-claim.md` (SHA-256 `a6a1a92048d21dc335a06e137d42525c97166afc6e6ce1b395335c6b1588b5b8`) and `task-4-current-only-record-code-review.md` (`c8f8fd1170a5ae6cdab9e7a4330a8e896615f12a77d65ccd0bd42fd0e97acde7`) in full. Read the executor's external terminal log `/tmp/block-current-only-f379fd24-d107-4966-9937-bd81f2d8bf8d.log`; it names the test and records Cargo and wrapper exit 0. That is prior evidence, not the independent run.

| Image of `crates/block-launcher/src/catalog/storage/fence/tests.rs` | Independently computed SHA-256 |
|---|---|
| Current file | `20e77ef61d3a46abbe4aff837897e443be70fdbc7a367622b6bf2a318051b914` |
| Prefix + suffix, omitting only bytes `[5483,7003)` in memory | `271e78298fb74f462082df816121d503530cc6239ff89d0c4a88b13a474608e3` |

The removed span starts with the unique new test attribute/declaration and ends immediately before the next test attribute; no byte was written back. The reconstructed hash also matches `task-4-catalog-fence-claim.md`, Reviewed lineage. Checked every other path against its own digest in the current-only claim: `crates/block-launcher/src/{modpack/batch/operation.rs,catalog/storage/fence.rs,catalog/storage.rs,persistence/storage.rs,modpack/mod.rs,modpack/batch.rs,persistence/config.rs}`, `crates/block-launcher/Cargo.toml`, `Cargo.toml`, `Cargo.lock`. All ten match their recorded unchanged values. This is not a whole-workspace comparison; concurrent Row 3 UI work is outside the manifest and this decision. No Git or staging.

## Direct programming and remove-ai-slops review

**R — retain the one added test.** The existing fence and `fence/tests/write_failure.rs` cases cover membership lifecycle and config-write failure, and the adjacent operation test protects no-clobber publication. None checks this version rejection through membership recovery. The real positive control makes the altered field meaningful; preserving pre-call bytes is an independently observed outcome, not the fixture supplying its own success. The precise error is important: dropping the version guard could still yield an error for the altered binding. This is source reasoning, not mutation evidence. No excessive or deletion-only test, removal certificate, tautology, mock echo, input transcript, implementation mirror or duplicated contract. No new helper, production seam, parser, normalization, dependency or unsafe code. `?` preserves setup failures, `unwrap_err` is an expected-error assertion, and `TempDir` owns the disposable fixture. The independent code review's four authoring questions, Rust disposition and overfit ledger explicitly cover these concerns; its retain decision agrees with mine.

Maintenance notes: the diagnostic assertion will need adjustment for a wording-only change, and the input substitution relies on the current canonical wire spelling. These are bounded costs, not new public contracts. The test file measures 220 pure LOC by the skill rule; move format-specific coverage to an adjacent test module if it grows again.

## Independent run and teardown — November 28, 2026, macOS arm64

Only execution was delegated to the root monitor; this reviewer checked the launched command, terminal status and monitor-completion event in parent session `01a21e4f-fbe5-739d-a762-d7ef1235a74e` (`mon_AA5FAP2S39CPRSWD`, `bash_1`). The established launcher lane in the existing checkout ran this selection once, distinct from the executor's earlier run:

```sh
CARGO_TERM_COLOR=never CARGO_NET_OFFLINE=true cargo test --locked --offline -p block-launcher --lib catalog::storage::fence::tests::operation_reopens_only_current_version_without_rewriting -- --exact --nocapture
```

Sanitized terminal receipt:

```text
status: completed exit_code: 0
ROW4 START exact locked offline launcher test
test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 351 filtered out; finished in 0.06s
ROW4 TERMINAL cargo_exit=0 summary_exit=0
ROW4 CLEANUP inhibitor=72927 absent assertions=0 scratch=/private/tmp/block-row4-gate.IfRBb1MN absent
watcher completed (exit code 0)
```

The wrapper used task-owned `/usr/bin/caffeinate -i -t 850`. After its cleanup I separately checked PID 72927 (`ps` exit 1, no row), `pmset -g assertions` (exit 0, zero owner matches), and the absence of the named scratch directory. The final test-file hash still matches the postimage above.

**Evidence gaps and limits:** None for this regression. The dynamic negative witness is v2 in the existing record shape, not every conceivable unsupported format. No old executable ran: rejecting a record version cannot make a writer which ignores the reservation/revocation protocol honor it. No production writer, migration, full Row 4, or concurrent Row 3 UI work is accepted. No manual QA matrix or notepad was supplied for this slice; no desktop behavior changed. No full suite, lint, standalone typecheck, scanner, or mutation was run by this gate. No real player files, network, other host, additional checkout, or product edits were used. This report is the only authored artifact.
