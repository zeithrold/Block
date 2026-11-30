# Row 3 local commit preflight — 2026-11-28

**Result: PRECHECK PASS.** This is a read-only commit preflight, not commit approval. No staging, product edits, builds, additional checkout, native work, remote work, or Git history writes were performed.

## Source and checkout state

- Plan row 3 is `.omo/plans/add-game-native-parity.md:104-110`: split a multi-version Plain ZIP into verifiable candidates; the row's commit description is “将多版本纯 ZIP 分解为可验证候选”.
- Read the full `.omo/evidence/add-game-native-parity/task-3-target-evidence-gate.md` and all 22 entries in its reviewed manifest, `.omo/evidence/add-game-native-parity/task-3-target-evidence-reviewed-manifest.sha256`.
- Actual branch: `main`. Actual HEAD: `4b3b845fc7da39ed162ef666538d3b10784df395`, matching the gate.
- The index is empty (`GIT_MASTER=1 git diff --cached --stat` and `--name-status` had no output).
- The checkout has extensive protected tracked and untracked user work. It remains untouched. The gate describes a mixed working tree; this preflight did not treat the complete 22-file review manifest as staging authorization.
- The row-4 budget module, `crates/block-launcher/src/modpack/batch/budget.rs`, is an untracked row-4 file and is excluded from row 3 and from the reviewed manifest. It remains untouched.

## Digest and scope checks

- Reviewed-manifest aggregate: `2255ed2831dd452729e6223c9d0d5e497f766cb76a28077f45768d287f03d82a`; current manifest bytes produce the same SHA-256.
- Every one of the 22 current files passed `shasum -a 256 -c` against that manifest.
- `crates/block-launcher/src/game_import/metadata.rs` is unchanged from HEAD: `GIT_MASTER=1 git diff --exit-code HEAD -- crates/block-launcher/src/game_import/metadata.rs` passed. It is excluded; do not stage it.
- Reconstructed from HEAD in memory, without touching the index, only the four gate-approved UI hunks. Each exact hunk digest matched:

| File | Hunk | SHA-256 |
| --- | --- | --- |
| `crates/block-ui/src/runtime/engine.rs` | `@@ -385,14 +385,24 @@ impl Engine {` | `173b9a535c5b1c4621b5cd411a1dfd77a9a0e89aebc701570427fed9b9d6bfbb` |
| `crates/block-ui/src/games/modpack_import.rs` | `@@ -562,6 +562,8 @@ impl State {` | `7e93e339693db8ac64f916b5abe8a58d2065de2174398e1dc7cca7456e6095f3` |
| `crates/block-ui/src/games/modpack_import.rs` | `@@ -1272,7 +1300,12 @@ impl Block {` | `794545b1bcbf29201a82246ba386e13bf543df6672386adc06aff9754023d14b` |
| `crates/block-ui/src/games/modpack_import.rs` | `@@ -1355,6 +1388,7 @@ impl Block {` | `2b665345bc293b1ae05f9ee40505a7de2a493d426b1b32cf01960a8e2cf9b675` |

- The two in-memory HEAD-plus-row-3 reconstructions matched the gate's row-3-only full-file digests:
  - `crates/block-ui/src/runtime/engine.rs`: `dab66b29a9af9c0833d5ac8fa797be674db5b4f1041b64742b853b56b3405d57`.
  - `crates/block-ui/src/games/modpack_import.rs`: `bc094db10ac061f586d3531902cb4da84f34abb8cf0636236cb095e42b054cd3`.
- Thus these four hunks have no byte or scope mismatch against the gate. Other mixed hunks and all unrelated files remain protected work, outside this row-3 scope.

## Remaining boundaries and cleanup

- Commit approval has **not** been received. No staging or commit is authorized by this preflight; stop before either until the user explicitly approves.
- If separately authorized, stage only the four verified hunks from the two UI files, after accounting for the current protected changes; never stage either mixed file wholesale. Keep `metadata.rs`, the row-4 budget module, and all other user work out.
- No temporary files, alternate index, build products, or background processes were created. No cleanup was needed. The only file written for this task is this preflight note.
