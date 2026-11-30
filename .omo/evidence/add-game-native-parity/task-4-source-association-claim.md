# Row 4 source association — ESCALATE before implementation

November 28, 2026. **Decision needed: does a partially attributable reused-key conflict block an otherwise independently bound version?** No `batch/source_association.rs` was created. This note is the only checkout change by this task.

## Case that changes the result

Take checked children `a` and `b` in one admitted Plain root `Game`. Their version documents are indexed descendants proving that `versions/a` and `versions/b` exist. They can have the same target. The two complete, valid launcher documents directly under `Game` contain the following profile facts:

| Document | Profile key | `lastVersionId` | `gameDir` |
|---|---|---|---|
| `launcher_profiles.json` | shared-key | `a` | `versions/a` |
| `launcher_profiles_microsoft_store.json` | shared-key | missing | `.` |
| `launcher_profiles.json` | separate-key | `b` | `versions/b` |

The approved decoder emits a `ReusedKeyConflict` containing both sides and a separate ordinary record for `b`. The second side is not a parse failure; `.` is an exact shared-root spelling, but it does not identify a version. Neither the profile key nor a shared Minecraft pin identifies the missing version.

Rule 3 of `task-4-source-capacity-contract.md` distinguishes conflicts attributable to rows from ambiguity that cannot be attributed to specific IDs. It does not specify whether attribution must succeed for **every side** of a conflict or whether the identifiable rows and explicit private-tree claims **of the pair** delimit its scope. Both interpretations block `a`. They differ on `b`:

- **Pair scope (recommended for this case):** keep `b` reviewable with `GameSource::VersionDirectory`. Its own association is explicit, and neither side of the conflict names `b` or claims its private tree. This does not assign the unnamed record to `a`, and does not permit a shared fallback for `a`.
- **Every side must be attributable:** the unnamed side might conflict with `b`'s source, so block source selection for the whole inventory, including `b`. Keep the rows visible. This does not mean either launcher document was invalid.

This choice matters before selection, even if the player only selects `b`. An invalid/unbounded document, an ordinary unbound record explicitly claiming `versions/b`, and two known versions in a reused-key conflict are **not** the disputed case. No extra ZIP scan, host path lookup, title, inherited version, or projector output can supply the missing ID.

## Existing boundaries and checks

- Read the full source-capacity and recovery contracts and decoder re-gate, and traced `batch/profile_evidence.rs`, `batch/operation.rs`, `archive::{Entry,relative_path}`, `archive/session.rs::Session::fresh`, `plain::{game_root,is_profile}`, `candidates::enumerate` and the chain's document-ID check. `CandidateKey` binds digest, exact root and relative document; `GameSource` stores a decision, not evidence. An enumerated but target-blocked row is not made selectable by a source decision.
- The future caller must supply complete evidence from the same immutable snapshot as the candidate inventory, before selection. Per-version observations must distinguish an absent tree, a present directory (explicit or proven by an exact indexed descendant), and mutable content under each private source according to the shared projector. An unobserved or failed scan is not evidence of emptiness. This task neither defines a second allowlist nor substitutes ordinary Plain projection.
- macOS ARM64, `CARGO_NET_OFFLINE=true`: fresh `rustc --edition=2024 --test -D warnings -C debuginfo=0` build from stdin using actual `lib.rs`, a path declaration for the actual decoder, and one temporary evidence observer. All 27 cached externs matched the launcher test fingerprint. `Cargo.lock` SHA-256 `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1`; stdin SHA-256 `74d216189be89cb557e58dc5739e1c00dc9d596e1b03e208801d43e1f3dffba4`.
- **6 passed, 0 failed**: `--exact modpack::archive::tests::versions::repacking_changes_identity_but_not_version_mapping` exercised the real benign ZIP, root, exact row IDs, digest and equal-pin children; `--exact partially_attributed_key` checked the two conflict facts and independent `b` record above; `profile_evidence::tests:: --test-threads=1` passed all four decoder tests. The archive and decoder checks were separate: the disputed profile documents were in-memory inputs, not read from that ZIP. No matcher outcome, extraction, projection, importer integration or independent gate was tested.
- Before and after, all **22** files matched `task-3-target-evidence-reviewed-manifest.sha256` (manifest SHA-256 `2255ed2831dd452729e6223c9d0d5e497f766cb76a28077f45768d287f03d82a`); all **five** batch sources matched the hashes in the decoder re-gate. Removed the baseline executable and `/private/tmp/row4-association-738k997j`; verified absence. Released the task-owned `caffeinate -i -t 1200` PID 83331 after observing its `PreventUserIdleSystemSleep` assertion; final `ps` returned 1 with no row and `pmset -g assertions` returned 0 with no entry for that PID. No other checkout, Git operation, GUI or remote access.
