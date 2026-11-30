# Row 4 gate: unwired candidate source association — November 28, 2026

**recommendation: REJECT — source association only.** The settled `a`/unnamed `.` case passes. When a row has two independently sufficient conflicts, its typed reason changes solely because the two complete launcher documents exchange slots. The row stays blocked; this is not an observed wrong-source selection. No row acceptance.

**originalIntent:** Review the complete candidate inventory before selection, without inventing a version ID or inferring a private source from a local world. **desiredOutcome:** An affected version is unavailable for a reason grounded in the evidence; an independently bound sibling stays usable. **userOutcomeReview:** The owner preserves those eligibility decisions in the tested cases, but cannot give a stable explanation for the same conflicting facts. No user interface or writer calls this owner yet.

## Blockers

| violatedCriterion | Observation | evidencePointer |
|---|---|---|
| SC-3 — complete cross-document conflict evidence; task's explicit check for order-dependent unavailable reasons | `a` reports `ReusedKey` in one slot order and `PrivateClaim` in the other. With ordinary disagreements instead of a reused key it reports `Disagreement` vs `PrivateClaim`. Reversing only the candidate list does not change either result. | `crates/block-launcher/src/modpack/batch/source_association.rs:122–143` (three first-match returns); `batch/profile_evidence.rs:60–72` (first document's records precede unmatched second-document records); independent `modpack::batch::gate::same_facts_same_reason`, exit 101, below. |

### Reproducer: a stable reason, not a mandated priority

All six rows are present before selection. Under the admitted `Game` root, put the following two complete benign documents in the two official slots, then swap their contents and repeat:

```json
{"profiles":{"pair":{"lastVersionId":"a","gameDir":"versions/a"},"independent":{"lastVersionId":"b","gameDir":"versions/b"}}}
```
```json
{"profiles":{"first":{"gameDir":"versions/a"},"pair":{"gameDir":"."}}}
```

| First document | `a` | `b` | Other rows |
|---|---|---|---|
| Contains `independent` | `Err(ReusedKey)` | `Ok(VersionDirectory)` | Parent and `c`: shared; `d`: competing local data; `e`: target blocked |
| Contains `first` | `Err(PrivateClaim)` | `Ok(VersionDirectory)` | Same |

Both reasons are individually true. Nothing in SC-3 gives the first document's records priority. The decoder preserves the facts; the matcher returns on whichever disqualifier it sees first. The two fixture archives necessarily have different digests, so the probe compared decisions by exact version ID *after* looking them up by their own candidate keys. The equality assertion failed with both eligibility checks passing. Final fixture SHA-256s: `2a48cdc37cdacbba4879bba313c5ce0825c61bb723e5f3d0bb643f6ce48732b5`, `38a7c059634349226356a1ba65eaaf5b7c3fc3ef735972d5a4deb8c137e9ff7c`.

The first independent failure used only ordinary records: one document mapped `a` to both `.` and `versions/a` under distinct keys; the other held an unnamed claim on `versions/a`. Actual `a`: `Err(Disagreement)` vs `Err(PrivateClaim)`; all five other rows unchanged. **Re-gate condition:** derive the reported reason from the complete set of applicable conflicts, not encounter order. No particular precedence or change to the decoder is required. Retain the pair-scope and sensitivity controls.

## Independent checks

The disposable harness opened real, benign ZIPs through `archive::session::Session::fresh`. A stdin-only fixture accessor returned that session's checked candidates, validated entries and complete bytes of the two exact root members (length checked); a malformed namesake under `Notes/` was ignored. A fixture observer supplied `Tree` using exact directory entries or component-boundary descendants; it recognized only the regular `options.txt` directly below each rebased fixture source as mutable. **The matcher consumes observations; it does not prove their provenance, classify arbitrary content or extract files.**

| Check | Result |
|---|---|
| Settled escalation and sensitivity, both slot orders crossed with both row orders | `a → versions/a` plus unnamed `.` under the same key blocked only `a` among the independently bound rows. Changing only the unnamed directory to `versions/b` blocked `a` and `b` with `ReusedKey`. An unnamed `./` instead produced inventory-wide `UnattributedConflict`. Parent, unaffected `c`, locally ambiguous `d` and target-blocked `e` retained their expected outcomes in both attributable cases. |
| SC-2 private directory evidence | `a`'s explicit empty `.minecraft/` and `b`'s implicit `.minecraft` with an indexed `options.txt` both yielded `VersionMinecraftDirectory` when named. `c` had only `.minecraft-other/options.txt`; naming `.minecraft` returned `DirectoryAbsent`, not empty success. Outer `versions/d` with a direct options file was usable when explicitly named. |
| SC-3 document completeness | A structurally invalid member, a truncated member and a member exceeding 4 MiB each stopped the **entire** inventory with the expected `Document(InvalidDocument)` or `Document(TooLarge)` in either slot, despite a valid other document. Two absent members in the fixture were proven absent by the index, not failed reads. Agreeing records under distinct keys across documents produced one usable private source. |
| SC-4 single source / fallback | With common options present and no root profile, empty private `a` fell back to shared; nested mutable `b` and outer mutable `d` were separately blocked. Explicit `.` on `b` selected shared despite the nested data; explicit private `d` selected only `VersionDirectory`. This tests one enum decision, **not** the resulting copied bytes. |

## Build, review and preservation

- Fresh offline stdin `rustc --edition=2024 --test -C debuginfo=0` build, working in the existing checkout, with actual module bodies and temporary module declarations. No previous executable, Cargo dependency resolution or source-tree wiring. Verified all 27 cached externs against the little-endian fingerprints in `target/debug/.fingerprint/block-launcher-c9b76f06690073ff/test-lib-block_launcher.json` (SHA-256 `8cb7a2259d1cc8cc44ab2c8df22029a5557c9c43f58b69989090751e7ff4a28d`); checked all 26 direct registry package archive checksums against `Cargo.lock`, plus the workspace `block_download` artifact's dep-info. Lockfile `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1`. macOS ARM64 27.0.1; `rustc 1.99.0 (b940084d7 2026-09-28)`. First harness failed to resolve two archive-test submodules; corrected the in-memory module layout, not the checkout. Successful stdin SHA-256 `3be03deb5e86c54d56b6a26b766f0356ebc3e6c19e471f4c9e0679f1f9bf2253`; executable `2f9a44ffbdb200d146dd3aff8ad99cf82f72b5d3d663cf88b033208f51db8d9c`. Only compiler warning: pre-existing unwired `Header::reopen` unused.
- `--test-threads=1`: both retained matcher tests and all four decoder tests passed. Independent probes `pair_scope_and_control`, `incomplete` and `evidence_bound_availability` passed; `same_facts_same_reason` failed with exit 101. Re-ran that exact failing probe using the reused-key inputs above; again exit 101. Scoped `rustfmt --check` passed.
- Direct `remove-ai-slops` and `programming` review of the entire new owner (including tests), Rust and testing references, and `check-test-junk.ts` (no findings). **Retain** `shared_default_requires_absence_of_competing_local_data`: it distinguishes real matcher outputs for absent, present, mutable and explicit unusable locations. **Retain** `reused_key_blocks_only_attributable_rows_in_either_slot_order`: changing just one path changes `b`'s eligibility. No excessive, deletion-only, removal-verification, tautological, mock-echo or implementation-mirroring tests; no new parsing, normalization, archive extraction or test-only production seam. The retained tests exercise one disqualifier at a time; they do not establish stable multi-conflict reasons. Typed pure decisions and reuse of `GameSource` fit the boundary. Size: 240 nonblank/noncomment lines including tests; move adjacent tests to a sibling if a subsequent edit grows the file. No fixes made.
- Checked the complete implementation handoff, original escalation and SC-2–4 in `.omo/evidence/add-game-native-parity/task-4-{source-association-implementation,source-association-claim,source-capacity-contract}.md`; the settled interpretation is recorded in `.omo/ulw-execute/ledger.jsonl:170`. Inspected `crates/block-launcher/src/lib.rs`, `modpack/{mod.rs,candidates.rs,archive.rs,archive/session.rs,archive/tests/versions.rs}`, `modpack/batch/{source_association,profile_evidence,operation}.rs`, the row-3 manifest and `task-4-profile-evidence-regate.md`. `rg` found no production `mod batch` or `source_association` wiring. No Git diff taken: the explicit new file is the review scope.
- Before and after, all **22 distinct paths** in `task-3-target-evidence-reviewed-manifest.sha256` matched (manifest `2255ed2831dd452729e6223c9d0d5e497f766cb76a28077f45768d287f03d82a`); all **five** prior owners `operation`, `budget`, `capacity`, `copy`, `profile_evidence` matched their individual SHA-256s in the decoder re-gate. Matcher remained `a20dfb49dd814607dbfa135d8005683dafc9b405f1b4e0c4e2c25fc301732cfd`; original escalation remained `b6dfe1e9660cb6520ba3c0017dbbc3084423ea27ccbb26d60a4772180498ee64`.
- Removed executable, benign ZIPs and private build directory `/private/tmp/row4-assoc-gate.yiHPtw`; verified absent. Verified bounded `caffeinate -i -t 1200` PID 84091 held `PreventUserIdleSystemSleep`, then released only that process. Final `ps` exit 1 with no row; `pmset -g assertions` exit 0 with no assertion for that PID.

**Evidence gaps / limits:** No separate matcher code-review report explicitly covering both skill perspectives or dedicated notepad path was supplied; the executor's checks table, scoped junk scan and size note are not that report. The direct code review and independent matrix above do not claim later product integration. The API cannot detect an omitted candidate, a failed read incorrectly passed as `None`, a parseable prefix wrongly presented as a complete member, or an incorrectly supplied tree observation. The test accessor did not simulate upstream I/O failure. No production projector, extraction, archive installation, header, GUI, remote host, user data, second checkout, workspace-wide build or row acceptance was exercised. SDK status: `ULW_LOOP_PLAN_MISSING`; used the task-specific evidence path. This report is the sole retained gate write.

**Terminal verdict: REJECT — SC-3 conflict reason depends on document order.**
