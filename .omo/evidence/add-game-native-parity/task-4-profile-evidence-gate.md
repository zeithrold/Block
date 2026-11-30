# Task 4 gate — unwired profile evidence decoder

**recommendation: REJECT** · November 28, 2026 · `st_01a22009` · decoder only

**originalIntent:** Give a later candidate matcher complete evidence from two supplied launcher-profile documents without making a source decision or exposing supplied names and paths. **desiredOutcome:** Compare known candidate spellings exactly, distinguish missing from unusable fields, retain disagreements, and return no partial result on document failure. No change to what a player can import was requested here.

**userOutcomeReview:** The decoder meets the spelling, input-limit, atomic failure and output-privacy checks below. It does not always tell its caller that two records with the same key disagree. The caller cannot recover that fact from the single record it gets back. No live import outcome was inferred.

## Blockers

1. **violatedCriterion: SC-3 / reused-key conflict** (`task-4-source-capacity-contract.md:13`, `task-4-profile-evidence-claim.md:13`). **evidencePointer:** `crates/block-launcher/src/modpack/batch/profile_evidence.rs:64–68,138–144,157`; independent observer `unequal_relevant_values_do_not_become_agreement`, below. Distinct JSON numbers in a relevant field can round to the same value before the equality check. This contradicts the source's explicit rule that different ill-typed values do not establish agreement. Both versions being unusable is correct; emitting an ordinary record instead of reporting the disagreement is not.

   Two complete, benign inputs, in slot order:

   ```json
   {"profiles":{"garden":{"lastVersionId":1.0,"gameDir":"."}}}
   ```
   ```json
   {"profiles":{"garden":{"lastVersionId":1.00000000000000001,"gameDir":"."}}}
   ```

   Expected `ReusedKeyConflict` retaining both sides. Observed **one `Record`** with `version == Unusable` and `directory == Field::text(".")`. Changing only the second number to `2.0` returned the expected conflict. The locked `serde_json` build has `default,std` features, not `arbitrary_precision`; see `target/debug/.fingerprint/serde_json-f57aceee1db70d0e/lib-serde_json.json` and cached `serde_json-1.0.154/src/number.rs:28–45`. `Record` derives equality on `Option<Value>` *after* numeric decoding. This is not a hash collision, lexical-format difference between equal numbers, or downstream policy speculation. **Re-gate condition:** the pair above must not be reported as agreement; preserve the conflict contract, along with agreement for genuinely equal decoded values. No implementation change made.

## Independent build and observations

Read the entire claim, source-capacity contract, projection escalation and added source (the untracked file is its own complete added-file diff). Consulted live `crates/block-launcher/src/game_import/profiles.rs` for file slots and the distinction from live path resolution, `batch/operation.rs::GameSource` for the downstream decision boundary, the actual `modpack/mod.rs`, and `.omo/ulw-execute/ledger.jsonl:165–166` for dispatch scope. All relative evidence filenames in this report are under `.omo/evidence/add-game-native-parity/`.

Existing checkout, arm64 macOS 27.0.1 (26A434), `rustc 1.99.0 (b940084d7 2026-09-28)`. New stdin crate root: `#[path="<absolute checkout>/crates/block-launcher/src/modpack/batch/profile_evidence.rs"] mod profile_evidence;` plus parent-scope tests of the exposed API. No product code copied or substituted. `CARGO_NET_OFFLINE=true`, private `TMPDIR`, `rustc --edition=2024 --test -D warnings -C debuginfo=0 -L dependency=<checkout>/target/debug/deps` with three exact `--extern` rlibs: `serde-bdc79566bc6b032d` (1.0.229), `serde_json-f57aceee1db70d0e` (1.0.154), `sha2-6c68fb2e2b4260f3` (0.10.9). Checked the lock, each cached `.d` version and the three little-endian dependency fingerprints against `target/debug/.fingerprint/block-launcher-c9b76f06690073ff/test-lib-block_launcher.json`. Stdin SHA-256 `9a564ba0cc325b24ab3034eeb863fbf8202aaa770d73c1e24e31f710ccb6d099`; fresh executable `0f49b2a99efa8b4700a126c914daad9b0a42bbc50aa03fe4d03bab490ddb657c`. An initial observer-only compile stopped on a reserved local identifier; the corrected stdin compiled with warnings denied. `rustfmt --edition 2024 --check` passed.

| Run, single test thread | Observed result |
|---|---|
| `observer 'profile_evidence::tests::'` | All four shipped tests passed. They exercised per-document limits; malformed shapes, duplicate named fields/decoded keys and trailing input; agreeing/conflicting records; and preservation of the other usable field. |
| `limits_and_atomic_return_both_slots` | Two independent 4,194,304-byte documents, 256 disjoint records **each**, produced all 256 A + 256 B facts with absent directories. Both absent produced no facts. With a full good sibling, 4,194,305 bytes, 257 records, truncation, or an escape-equivalent duplicate directory returned only the expected error, **in either slot**. |
| `pairs_and_unattributed_ambiguity` | A reused, escape-equivalent key preserved two different version tokens claiming the same private spelling. A separate key for the same version and `.` remained independent. Missing vs null version produced a conflict retaining the same private `.minecraft` directory on both sides; a named version with a boolean directory remained identifiable with an unusable directory. No rows selected. |
| `decoded_exact_spelling` | Escaped and literal versions of the same decoded strings agreed. The returned `A` token matched the independent `printf A \| shasum -a 256` digest. Whitespace, case, slash spelling and decomposed vs composed accent remained distinct; changing an irrelevant name did not alter agreement. |
| `unequal_relevant_values_do_not_become_agreement` | Control passed; distinct decimal pair failed as detailed above. `observer --skip 'profile_evidence::tests::' --test-threads=1 --nocapture`: **3 passed, 1 failed**, exit 101. |

## Scope, privacy and review quality

- `Facts` contains two tagged fields; `Text` holds 32 digest bytes. `Evidence` preserves the pairing, and the error variants have no payload. No raw strings in outputs, debug/serialization implementation for facts, logging, host paths, I/O or persistence in this decoder. Keys and JSON values do exist temporarily during parsing. A comparison token is not encryption, proof of provenance or protection from guessing a known spelling. The 4 MiB bound is on input bytes, not heap usage.
- Exact token comparison supports a later caller matching a known ID and the three known directory spellings, including independent matching of a directory when the version is unusable. It cannot certify membership in an admitted root, complete reads vs mistaken absence, directory existence, exclusivity or candidate acceptance. No archive, source association, projection, importer, header, catalog, row acceptance, GUI or other-host check attempted. This gate does not widen permission to wire the decoder.
- Direct `programming` + `remove-ai-slops` review, including Rust and testing/junk classes: **retain all four**. Each sends real documents through `decode` and asserts a different returned contract. None is a deletion/removal certificate, prose/source pin, mock echo, needless duplicate, private call trace or tautological test. The string tests use the same token constructor on the expectation side, so by themselves they do not prove the hashing algorithm or absence of normalization; the independent known digest and unequal-spelling controls address that gap. The reused-key test covers a real conflict but misses the demonstrated lossy comparison. Add that case to the existing comparison table/owner on repair rather than duplicating the suite. The static `check-test-junk.ts` pass reported no findings.
- No production source extraction, directory normalization or speculative association layer. The three map levels serve duplicate detection at this boundary. Materializing ignored values costs allocations but also validates input that is not retained; no claim of a streaming heap bound. The measurable correctness defect is lossy parsing of relevant values **used as equality evidence**, not merely an allocation preference. Source measured 246 nonblank/noncomment lines by the supplied rule; keep tests adjacent in a sibling before extending the owner. No fixes or mutations performed by this gate.
- **Evidence gaps:** No separate decoder-specific code-review report with explicit skill/overfit coverage or notepad path was supplied/found. The executor claim has a test matrix and combined mutation claim, not that review. The mutation experiment was not independently reproduced or relied upon. Direct review and independent results above are this gate's evidence. No workspace-wide build/Clippy or integrated QA; the requested scope is an unwired file. SDK status returned `ULW_LOOP_PLAN_MISSING`, no `currentAttemptDir`; used the explicitly dispatched gate path.

## Preservation and teardown

Before and after execution, `shasum -a 256 -c task-3-target-evidence-reviewed-manifest.sha256` from the checkout root (manifest passed by checkout-relative path) returned **OK for all 22 named, distinct files**. The manifest digest matched `task-3-target-evidence-gate.md:31`. Rechecked the prior batch owners against `task-4-bounded-copy-errno-regate.md:24–32` and the new owner against the claim:

| Artifact | SHA-256 before and after |
|---|---|
| Reviewed manifest | `2255ed2831dd452729e6223c9d0d5e497f766cb76a28077f45768d287f03d82a` |
| `batch/operation.rs` | `0c25f56e3621ea90e11e167ffe50bbf8dddaf44ab116f37ab7cbf19f59abba39` |
| `batch/budget.rs` | `8543ac9bb226c0220a4488b55663f47c30d01eac6141f8a263adafa5d78b3b23` |
| `batch/capacity.rs` | `ff5e46015e1d468e247353e84b35b72eaa00e822fa6a92935c44d9f9631204e4` |
| `batch/copy.rs` | `45d5cb298554881874dc0c755a8685e595ffee0b4b177e34e4c60a223a0c512a` |
| `batch/profile_evidence.rs` | `2fd70bb2ce8ae15f79b57bfbb303f68ca425fa3f52e6dbb9c465189d36357e81` |
| `game_import/profiles.rs` | `6c1f72bf1f922dfc861ac6b0bdbaf2f42691953239042e2a0528cbb7310e3b13` |
| `Cargo.lock` | `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1` |
| Launcher test fingerprint JSON | `8cb7a2259d1cc8cc44ab2c8df22029a5557c9c43f58b69989090751e7ff4a28d` |

No `mod batch`, decoder module/path or `ReusedKeyConflict` reference elsewhere in `crates`; the intact parent does not wire it. Empty staged diff; no staging, commit, remote, separate checkout or product edit. Deleted only the task executable and private build directories `/private/tmp/row4-profile-gate.3Zecd4` and `/private/tmp/row4-profile-gate.eQGdDe`; both verified absent. Task-owned `caffeinate -i -t 900`, PID 82156, held `PreventUserIdleSystemSleep`; released and verified no process row and no corresponding `pmset -g assertions` entry. This report is the only retained gate artifact.
