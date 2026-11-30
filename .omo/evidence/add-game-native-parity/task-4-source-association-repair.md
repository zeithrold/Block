# Row 4 source association repair — November 28, 2026

Scope: the unwired matcher, its adjacent tests, and this receipt only. The gate rejected slot-dependent conflict reasons, not source eligibility.

**Status: repaired and unwired; independent re-gate pending.**

## Mechanism and scope

The full source-association gate report, SC-3/4 source contract, escalation receipt and settled pair decision (ledger line 170) were read alongside the matcher and decoder. The decoder emits first-slot keyed facts before unmatched second-slot facts. The previous `decide` returned on the first matching conflict, even though each reason was independently sufficient.

`decide` now records all applicable conflicts in one pass and reports `ReusedKey` before `PrivateClaim` before `Disagreement`. No sorting or decoder change. The attribution and pair-scope checks, `CandidateBlocked` guard, inventory errors and source-selection fallback are unchanged. Without a disagreement, all matching ordinary directory facts agree, so retaining the last one does not introduce a source preference. The two existing tests moved unchanged apart from indentation into `source_association_tests.rs`; the production owner is 150 and the adjacent tests are 121 nonblank/noncomment lines.

## Red → green

Both new tests submit complete benign launcher-profile documents to the real decoder, exchange the two slots, and query the real matcher by exact candidate key. Each checks that both decisions leave independently bound `b` at `Ok(VersionDirectory)` before checking `a`.

| Case | Pre-fix `a` (named document first, then swapped) | Expected and green |
|---|---|---|
| `reused_key_outranks_private_claim_in_both_slot_orders` | `[Err(ReusedKey), Err(PrivateClaim)]` | `[Err(ReusedKey), Err(ReusedKey)]` |
| `private_claim_outranks_disagreement_in_both_slot_orders` | `[Err(Disagreement), Err(PrivateClaim)]` | `[Err(PrivateClaim), Err(PrivateClaim)]` |

`modpack::batch:: --test-threads=1`: **red 7 passed / 2 failed, exit 101**, on byte-identical original production logic after the test move; repeating only `outranks --test-threads=1` reproduced both failures. **Green 9 passed / 0 failed, exit 0**. The unchanged pair control passed before and after: unnamed `.` keeps `b` usable, changing only the unnamed directory to `versions/b` blocks `b`, and the unattributable cases remain inventory errors. The unchanged shared-default control and all four decoder tests also passed. As a separate smoke check, `--exact modpack::archive::tests::versions::repacking_changes_identity_but_not_version_mapping --test-threads=1` passed; the two precedence regressions provide decoded bytes rather than re-running the gate's ZIP fixture.

Fresh stdin builds on arm64 macOS 27.0.1 with `rustc 1.99.0 (b940084d7 2026-09-28)`: `CARGO_NET_OFFLINE=true`, task-private `TMPDIR`, `rustc --crate-name block_launcher --edition=2024 --test -C debuginfo=0 -L dependency=target/debug/deps [27 verified --extern arguments] -o <private-dir>/{red,green} -`. The same stdin harness (SHA-256 `8de6939e87fc12d7d6282445fc989a4e2c4ca118e011c454e3f24af0a428d708`) referenced actual checkout matcher, tests and decoder; only in-memory module declarations needed adjustments during harness setup. All 27 cached artifacts matched the launcher test fingerprint JSON (`8cb7a2259d1cc8cc44ab2c8df22029a5557c9c43f58b69989090751e7ff4a28d`); all 26 direct registry archives agreed with the existing `Cargo.lock` by dep-info version and checksum, and the workspace dependency matched its dep-info. No dependency resolution or Cargo build was used; `Cargo.lock` stayed `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1`. Executable SHA-256s: red `7a88dbb40962810ef8f7e2fb5b3864b4046c6d9d2ebed31b11fd7e8c5456301b`, green `1bfa4aaf3a1166c31c7c9a8d68cbbbd7a4a41c83945075619ff04a62309a5891`.

Scoped `rustfmt --edition 2024 --check` passed for both Rust files. Test-junk scanner: no findings. The regressions assert typed decisions rather than decoder order, use no mocks or production test seams, and independently fail on the prior implementation. Scoped diff review confirmed no production changes outside `decide`'s scan and post-scan reason choice. Editor diagnostics timed out; actual compilation succeeded with only the pre-existing unused `Header::reopen` warning in the unwired operation owner.

## Preservation and teardown

- Both before and after, all 22 distinct protected paths matched `task-3-target-evidence-reviewed-manifest.sha256` (`2255ed2831dd452729e6223c9d0d5e497f766cb76a28077f45768d287f03d82a`), and all five prior batch owners (`operation`, `budget`, `capacity`, `copy`, `profile_evidence`) matched the decoder re-gate hashes. Original escalation receipt also remained unchanged.
- Final matcher SHA-256 `6460372f4b9fc8d450075e7ca6696fa945e8d27a86abd944c6cbc13c112078e1`; adjacent tests `1d60d42949224a516ce5f3d7b108f73db8ebf6756c30e9c2f9f3251c5bbcea42`.
- Verification journal closed: removed red and green executables and `/private/tmp/row4-assoc-repair.wbTNRu`; verified directory absent. Task-owned `caffeinate -i -t 1200` PID 84896 was observed holding `PreventUserIdleSystemSleep`, then released. Final `ps` exited 1 with no row; `pmset -g assertions` exited 0 with no assertion for that PID.
- No staging, commits, second checkout, wiring, GUI, remote or user-data work. No workspace-wide run, integration acceptance or independent re-gate is claimed.
