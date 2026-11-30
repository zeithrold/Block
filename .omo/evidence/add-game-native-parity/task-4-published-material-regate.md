# Row 4 projected material verifier — review-coverage re-gate

November 28, 2026 · **recommendation: APPROVE — test-only material integrity checkpoint.** `REVIEW-COVERAGE` is closed. **blockers: []**. Row 4 as a whole remains open.

**originalIntent:** Reopen only the missing independent code-review evidence. **desiredOutcome:** Confirm that the review covers the exact implementation and tests previously gated, without rerunning unchanged builds. **userOutcomeReview:** The independent review supplies the missing analysis on matching bytes. The earlier technical findings and limits stand.

## What cleared the blocker

I read `task-4-published-material-code-review.md` in full (SHA-256 `6aae34cac0cd8dd6735afa511194ae97feb506c14c355663d65b207e0d67878b`). Its `programming` section evaluates each of the three tests against a concrete regression, neighboring coverage and the need for a production seam. Its `remove-ai-slops` section explicitly distinguishes behavioral rejection of a missing fixture entry from a deletion-only test, through the changed-tree test assessment and change-certificate disposition. It also addresses useless or duplicate tests, tautologies, implementation mirrors and unnecessary production extraction, parsing or normalization. Its retain decisions are supported by three different observations: valid-stage acceptance, identity rejection on unchanged bytes, and rejection of changed material. It distinguishes source inspection from dynamic witnesses and does not treat a passing integrity check as authority. This satisfies the prior gate's sole evidence request.

I recomputed SHA-256 from each checkout file and compared the **path-specific** value with all three documents: `task-4-published-material-claim.md`, `task-4-published-material-gate.md` and `task-4-published-material-code-review.md`. All matched. Evidence documents are under `.omo/evidence/add-game-native-parity/`; source paths below are relative to `crates/block-launcher/src/modpack/archive/session/`.

| Source path | Actual SHA-256 |
|---|---|
| `staging.rs` | `e726ce60c01f0785f04399f19d97e06a4974a9b255b8b7e222dd4ca844ee4db8` |
| `staging/published_material.rs` | `c658e836454672c88f4fa6adaf1a54c62386527f7b1e9b51ae1f090bba50f146` |
| `staging/published_material/tests.rs` | `19803c562ff46aeb28e98a3bc046dc3c9f7e293946401b149a31c14f28b02f09` |

**Prior independent checks, not rerun:** `task-4-published-material-gate.md` (SHA-256 `eaa5b3ef5fa2305e514c60b46a6a6c8f5da162a2c39e1a0c8b372bdc0b6819e5`), sections “Fresh local checks” and “Hash and lineage verification”: 15 focused passes on macOS arm64, locked offline library check and strict non-test Clippy, compiler-input verification of ordinary-build exclusion, and in-memory verification of all 22 predecessor manifest paths. No builds, tests or lineage replay were repeated for this evidence-only decision.

**Evidence gaps:** None for `REVIEW-COVERAGE`. Approval applies only to material integrity on a stable, privately controlled fixture. It does not establish ownership, race safety, publication, catalog insertion authority, adoption or recovery. This report is the only write; no source/test edits, Git operations, remotes, mounts or GUI were involved.
