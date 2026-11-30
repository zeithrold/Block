# Single-admission launcher result — implementation claim, November 28, 2026

**Ready for independent core review, not desktop acceptance.** The one opt-in entry point is `block_launcher::modpack::inspect_fresh_cancellable(&Path, &CancellationToken) -> anyhow::Result<FreshInspection>`. Its `Ordinary(Box<PackInspection>)` contains the original transient inspection, not a reconstruction from URL-free facts. Its `Versions(batch::Plans)` contains only existing plans, including when there is just one document. The result is not serialized. No existing caller opted in.

## Decision and boundaries

Read `task-3-readonly-desktop-review-contract.md` and traced `modpack/archive.rs`, `archive/session.rs`, `modpack/mod.rs`, `batch.rs`, the staging caller of `version_plans`, and the ordinary library and desktop call sites. A batch review discards transient ordinary data; an ordinary creation inspection is intentionally singular. Calling both public routines would admit twice. Widening `BatchReview` would change what existing readers receive. Neither is necessary.

`archive/session/review.rs` owns the two final projections. The new function opens the offered path through `Session::fresh` once, as ordinary creation does. Existing `batch::inspect` keeps its pre-cancel check, canonical source locator and original offer name/extension. Both consume the session through `finish_review`, which calls the unchanged `version_plans` and propagates its error before choosing a result. The versions constructor receives only `Plans`; it cannot recover an inspection or use a path. On `None`, `require_ordinary` runs before projection. This preserves the existing batch result: `fresh` only sets `candidate` for a singleton row, so no rows already implies no candidate. The batch projection still builds the URL-free review from the same entries and inspection; the new projection moves the inspection without building a review or cloning it. The final cancellation check follows construction in both arms.

The new entry does not canonicalize just to produce a locator it never returns. It uses the existing regular-file check, original offer metadata, standard-marker precedence, concrete-only snapshot, digest/index and complete-inventory policy. It takes no destination, operation, library or selection. `inspect_existing`, `singular`, `inspect_for_creation_cancellable`, descriptor reinspection, writer re-admission and guards are untouched. No parser, key, budget, disk rule, file format, writer, UI, PageSpec, dependency or persisted state changed.

## Tests and terminal checks

Darwin arm64, rustc/Cargo 1.99.0. Existing checkout, initially absent private target, private TMPDIR, `CARGO_NET_OFFLINE=true`, `CARGO_PROFILE_TEST_DEBUG=0`. Before editing: exact `modpack::archive::tests::versions::standard_marker_preempts_a_plain_version_tree` passed (1, 347 filtered).

| Final command | Result |
|---|---|
| `cargo check --locked --offline -p block-launcher` | Exit 0 |
| `cargo clippy --locked --offline -p block-launcher -- -D warnings` | Exit 0, normal production target |
| `cargo test --locked --offline -p block-launcher --lib modpack::archive::tests::versions::fresh::` | 3 passed, 0 failed, 348 filtered |
| `cargo test --locked --offline -p block-launcher --lib modpack::archive::tests::versions::standard_marker_preempts_a_plain_version_tree -- --exact` | 1 passed, 0 failed, 350 filtered |
| `rustfmt --edition 2024 --check --config skip_children=true` on the six Rust paths below | Exit 0 |
| `check-test-junk.ts` on `archive/tests/versions{,/fresh}.rs` | Exit 0, no findings |

* Ordinary fidelity: whole `PackInspection` equality against the established creation entry for a real Modrinth ZIP containing an optional URL-bearing declaration, an overlay and an embedded version tree; also a no-tree Plain ZIP with a manual target. The compatibility oracle opens the fixture separately **in the test**, not in the implementation.
* Version plans: singleton and mixed two-row ZIPs. The test looks up literal document paths under `Game` with independently hashed compressed bytes. It checks the available row's Vanilla 1.20.1 target, shared source and four-byte output, the other row's typed `CandidateBlocked(Missing)` for parent `absent`, and exact row counts. Source bytes and directory entry count are checked. No substitution or extraction.
* Pre-cancelled real offer returns the existing cancellation error instead of a result. No timing or mid-read injection. Same-session and final cancellation properties follow from the consuming code, not a race experiment or OS-wide write trace.

Retain all three tests: losing transient fields, treating a singleton as ordinary, dropping a blocked row, miskeying a plan, or accepting a cancelled offer are observable regressions at this new entry. No production test seam or pre-existing assertion changed. The original oversized `archive.rs` has only a re-export substitution; the new projection and fixture bodies are separate modules so the existing files do not absorb them. No broad cleanup or independent reviewer verdict is claimed.

The editor's automatic LSP request timed out on the test files; no clean LSP result is claimed. The actual test compilation and production compiler/Clippy gates completed. One command chain was stopped during its initial check to omit a legacy test that calls a synthetic-Java helper; that chain did not reach the test and is not counted. The final allowed chain exited 0. No writer/legacy rerun, blocked suite, broad formatter, vulnerability reproduction, path switch, network, permission-changing fixture, real player path, Git, other checkout or desktop run.

## Exact mixed-workspace evidence

`task-3-single-admission-core-reverse.patch` (SHA-256 `56865f71fdfcc27d0fcc49f3ce3e83fe6dea6adfd332e2fced79cb77f6541341`) takes the **current** Rust bytes to the pre-edit mixed bytes, not a repository revision. New files have `/dev/null` destinations. Paths below are relative to `crates/block-launcher/src/modpack/`; counts exclude blank and `//` comment lines.

| Path | Pre-edit SHA-256 | Delivered SHA-256 | LOC |
|---|---|---|---:|
| `archive.rs` | `58de8fccb5996e966783c3bf6c0862abbd5a53c9b3cc8302efcb487a3a4ee720` | `c576ab8fd279bc8afae606b0a924674d5bd6ee1e5865a44b0753d178ffd51100` | 432 |
| `archive/session.rs` | `38439d71cec625209e10be01fe047ae23d4297e9c21c6f5c0d42b9967f4ae48b` | `56bc6d38f06a161f8f36c50fd7208bf4785b67b38e5f0d050c35127e770fed67` | 207 |
| `mod.rs` | `6ff52e62d90912759c618aa5b48414d0c3413f2c5981792534530b14845ddf08` | `1ae3f32db1e0e3ba0af9938bf17f24a6f185e81a02493c8cba9df40dfaa94b6f` | 216 |
| `archive/tests/versions.rs` | `b49c1ad35fc989a7486b35208cafd8946f785bd81e606e4ef1b94c098e9ac834` | `b3dba419d5d6aff92a5c4bd5dee771252ed7f3a8cb3f3ce6065e93d894fbf2e9` | 250 |
| `archive/tests/versions/fresh.rs` | absent | `fed8873e769e44c6b3db5735cf40f41f198113026937a3ba8c40c6bba8347d0f` | 89 |
| `archive/session/review.rs` | absent | `cd6e84160060f33682f8c6d75b34dba88a59a53303e2e7f1629f733e1070d8b4` | 58 |

Verified the six sections / nine hunks against captured preimages in memory: names, unique sections, both offsets and lengths, exact context and removals, before/after hashes and absence. Then replayed the existing `task-4-*-reverse.patch` receipts against that view: `operation-namespace-repair` (3 files/8 hunks), `catalog-fence` (3/4), `private-staging` (3/4), `production-review` (12/34), `projection-integration` (4/4). Matched both endpoints to the respective repair/claims and projection gate. This checks the patch paths, not a reconstruction of an entire historical checkout.

The untouched desktop `runtime/engine.rs` is the later Row 7 receipt (`f7cdbbf6cf3680552b1fbd2a5de71121a671f6142b47efce7d00427e1363a1a5`), **not** the earlier Row 3 engine. Removing exactly `#[cfg(test)]\n#[path = "engine_pack_tests.rs"]\nmod pack_tests;\n\n` once, in memory only, restored `d52a50d2c9461cefb1f21a3dd55321c758fb73233a866ab4da9548dc65c8f3af`. In that view all **22/22** named entries in `task-3-target-evidence-reviewed-manifest.sha256` matched (manifest `2255ed2831dd452729e6223c9d0d5e497f766cb76a28077f45768d287f03d82a`). `Cargo.lock` matched `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1`. No reverse patch was applied to the checkout.

**Cleanup:** removed `/private/tmp/single-admission-core.9CnhJ5` (private target, fixture scratch and logs) and verified ENOENT. Released task-owned `/usr/bin/caffeinate -i -t 1500`, PID 60060, previously observed holding `PreventUserIdleSystemSleep`; `ps -p 60060` exited 1 with no row and `pmset -g assertions` exited 0 with no matching assertion.
