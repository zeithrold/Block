# Independent gate: additive `FreshInspection` launcher API

November 28, 2026 · `st_01a22128` · Darwin arm64. **recommendation: REJECT — independent terminal evidence unavailable.** No source defect found; this is an evidence blocker, not a reported Cargo failure.

**originalIntent:** A caller deciding how to review a fresh offer must not classify one admission and then reopen the path for data missing from that result. **desiredOutcome:** one opt-in, read-only launcher call returns either the complete transient ordinary `PackInspection` or only the existing exact-key `batch::Plans`, including for one concrete document. **userOutcomeReview:** both alternatives come from the same admitted session. No existing production caller opts in; the player-facing wizard does not gain a route from this change. No desktop or writer acceptance.

## Artifact identity

Read the complete `task-3-single-admission-core-{claim,code-review}.md` and `task-3-single-admission-core-reverse.patch` in this directory. Compared each current file to the claim, checked both offsets, both lengths and every context/removal byte in every hunk, and reconstructed the inverse in memory only. Six unique sections, nine hunks; both `/dev/null` sections consume the complete file. These are mixed-workspace preimages, not Git revisions. Reverse patch SHA-256: `56865f71fdfcc27d0fcc49f3ce3e83fe6dea6adfd332e2fced79cb77f6541341`. `Cargo.lock`: `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1`.

| Path under `crates/block-launcher/src/modpack/` | Delivered SHA-256 | Inverse SHA-256 | Pure LOC |
|---|---|---|---:|
| `archive.rs` | `c576ab8fd279bc8afae606b0a924674d5bd6ee1e5865a44b0753d178ffd51100` | `58de8fccb5996e966783c3bf6c0862abbd5a53c9b3cc8302efcb487a3a4ee720` | 432 |
| `archive/session.rs` | `56bc6d38f06a161f8f36c50fd7208bf4785b67b38e5f0d050c35127e770fed67` | `38439d71cec625209e10be01fe047ae23d4297e9c21c6f5c0d42b9967f4ae48b` | 207 |
| `mod.rs` | `1ae3f32db1e0e3ba0af9938bf17f24a6f185e81a02493c8cba9df40dfaa94b6f` | `6ff52e62d90912759c618aa5b48414d0c3413f2c5981792534530b14845ddf08` | 216 |
| `archive/tests/versions.rs` | `b3dba419d5d6aff92a5c4bd5dee771252ed7f3a8cb3f3ce6065e93d894fbf2e9` | `b49c1ad35fc989a7486b35208cafd8946f785bd81e606e4ef1b94c098e9ac834` | 250 |
| `archive/tests/versions/fresh.rs` | `fed8873e769e44c6b3db5735cf40f41f198113026937a3ba8c40c6bba8347d0f` | absent | 89 |
| `archive/session/review.rs` | `cd6e84160060f33682f8c6d75b34dba88a59a53303e2e7f1629f733e1070d8b4` | absent | 58 |

## Criteria and independent source findings

- **Same admission and full fidelity:** `archive/session/review.rs:14–22,59–74` consumes one `Session::fresh`. `Offer::fresh` uses the supplied name and extension, not another filesystem lookup. `archive/session.rs:40–111` checks the opened handle is regular. The standard parser wins before the Plain branch (`archive.rs:213–267`); validation/marker errors propagate, not fallback. Only concrete Plain pays for copying bounded compressed bytes from that reader, hashing them and rebuilding the index over the in-memory copy. Re-indexing is not a second path open. `finish_review` moves the original inspection, including URL-bearing declarations, private content and editable target data, after `require_ordinary`. No projection from URL-free facts or inspection clone. `FreshInspection` has no serialization derives (`mod.rs:51–76`).
- **Concrete plans and rejection:** `archive/session.rs:171–185`, `batch.rs:37–55`, `candidates.rs::enumerate`, `batch/profile_members.rs::read` and `batch/projection.rs:134–229` use the admitted reader, entries, root and rows. All nonempty inventories take the versions arm, even if every row is blocked. The constructor receives only `Plans`, not the ordinary inspection or a locator. A planning error propagates via `?`; there is no fallback or partial success. No destination, library, extraction, selection, or operation is on this path; overlay hashing uses `std::io::sink()` (`archive/overlay_review.rs::hash`). This is a source finding, not an OS write trace.
- **Caller compatibility:** `batch::inspect` retains pre-canonicalization cancellation and the original offer name/extension; its ordinary projection uses the original inspection and entries plus canonical locator (`archive/session/review.rs:25–56`, `archive/overlay_review.rs::review`). All four format constructors initialize `candidate: None`; the only production assignment to `Some` is for a singleton row (`archive/session.rs:87–88`). Thus the shared ordinary guard cannot newly reject a zero-row batch. The inverse leaves existing `inspect_existing`, `singular`, creation guard, `version_plans` and `Admitted::new` bodies intact. Traced callers in `archive/session/staging.rs:28–48`, `descriptor.rs:98,145–168`, `../library.rs:120–162,173–213,248–277` and `crates/block-ui/src/runtime/engine.rs:383–417`. Fresh creation, authenticated descriptor resume with saved selection and later writer re-admission remain separate. Crate-source search found references to the new API only at its definition, re-exports and new tests.
- **Cancellation:** the original caller token is checked before opening; it reaches `archive/intake.rs::hash_copy`, row enumeration, overlay hashing, profile reads and inventory scan. `review.rs:65–74` checks it after either result is constructed. If observed there, no success escapes. This is cooperative: not interruption of every blocking call, priority over every concurrent error, or protection against a signal after that last check. Same-session ownership and final placement are source evidence, not timing tests.

## Direct programming and overfit review

Applied `programming`, its Rust and testing rules, and `remove-ai-slops` to the exact delta, actual tests and production owners. `archive/session/review.rs` has two real projections with one shared decision and one final cancellation point, no extra parsing/normalization, diagnostic suppression, speculative dependency or test-only production hook. Both public projections preserve errors. `archive.rs`'s existing 432 pure LOC is size debt, but the only edit substitutes a re-export. `versions.rs` reaches 250 by wiring the child; it changes no prior test. No unrelated split warranted for this gate.

| New test (`archive/tests/versions/fresh.rs`) | Decision and actual failure it distinguishes |
|---|---|
| `ordinary_returns_the_complete_creation_inspection` | R: checks equality to the distinct, unchanged public creation entry on an optional URL-bearing standard ZIP with overlay and version tree, and a no-tree manual Plain ZIP. It can detect lost transient fields or the wrong variant. The reference read is in the test, not the new entry. |
| `plans_keep_exact_keys_and_the_blocked_sibling` | R: singleton versus mixed offers; independently hashed fixture bytes and literal root/documents, exact cardinalities, target/source/bytes and typed missing-parent error. Dropping a blocked row or routing the singleton to ordinary fails. The source-byte and directory-count checks are local only. |
| `cancelled_fresh_offer_returns_no_result` | R: a real valid ZIP plus a pre-cancelled token must return the cancellation error. Ignoring that token fails. Exact diagnostic text couples this assertion to the existing untyped error, but distinguishes cancellation from unrelated rejection. |

Fixtures inspected in `archive/tests.rs:33–62` and `archive/tests/versions.rs`: the URL is inert fixture data, not fetched. No excessive or deletion-only test, removal certificate, self-comparison, private-call mirror, gratuitous layer replay or mock echo. The new wiring has a distinct observable failure in each case. No mutation or source edit performed. The code review independently covers this perspective explicitly in “Source trace and compatibility”, “Programming test gate” (four authoring questions for each declaration) and “Overfit ledger”, including test limits, size debt and lack of redundant reconstruction. I did not count the review's author-reported runs as independent evidence.

Scope references: `.omo/plans/add-game-native-parity.md:104–121`, `task-3-readonly-desktop-review-contract.md`, and `.omo/ulw-execute/ledger.jsonl:234–236`. No separate manual UI matrix or notepad was needed for this API-only gate. No path replacement, exploit, first-run, writer, desktop, whole-workspace or legacy test; no network, Git, alternate checkout or player data. No claim on unrelated historical patch chains, LSP, native interaction, or non-Darwin execution.

## Terminal verdict and blockers

| Original `bash_2` command | Independently recoverable result |
|---|---|
| `cargo --version`, `rustc --version` | Both exit 0, version 1.99.0. |
| `rustfmt --edition 2024 --check --config skip_children=true` on the six reviewed paths | Exit 0. |
| `bun run …/check-test-junk.ts` on `archive/tests/versions.rs` and `archive/tests/versions/fresh.rs` | Exit 0, `check-test-junk: no findings`. |
| `cargo check --locked --offline -p block-launcher` | Start recorded; exit **unavailable**. |
| `cargo clippy --locked --offline -p block-launcher -- -D warnings` | Scheduled after check; no start or exit in saved receipt. |
| `cargo test --locked --offline -p block-launcher --lib modpack::archive::tests::versions::fresh::` | No saved start, exit or pass/fail/filter counts. |
| `cargo test --locked --offline -p block-launcher --lib modpack::archive::tests::versions::standard_marker_preempts_a_plain_version_tree -- --exact` | No saved start, exit or pass/fail/filter counts. |

**blockers**

- **violatedCriterion: CORE-TERMINAL — independently reproduce locked offline launcher check, strict Clippy and both focused test results; retain terminal summaries.** **evidencePointer:** original PTY `bash_2`; persisted task session `st_01a22128/sessions/st_01a22128/2026-11-28T07-57-40-742Z_01a22128-f006-733e-82ab-ee95d02437cc.jsonl`, `toolResult.details.bash_id == "bash_2"`. Its last line is `RUN cargo check --locked --offline -p block-launcher`. There is no completed PTY snapshot or completion summary in the saved session and its sibling `-artifacts` directory is empty. The resumed tool surface has no live `bash_output` reader. The session lifecycle subsequently shows an empty background wait list. Neither a zero exit nor a nonzero exit of the run can be inferred. No duplicate checks or retries performed. The executor’s counts are not a substitute for this gate’s counts.

**Verified cleanup:** The original receipt identifies `/usr/bin/caffeinate -i -t 1500`, PID 63696, holding `PreventUserIdleSystemSleep`, and the owned private scratch `/private/tmp/fresh-core-gate.0_x6hf0v`. On resumption `ps -p 63696 -o pid=,comm=` exited 1 with an empty row; `pmset -g assertions` exited 0 with zero assertions for this PID; `lstat` on the exact scratch path returned ENOENT (errno 2). This verifies cleanup, not Cargo success. Only this gate report was written in the checkout.
