# CORE-TERMINAL re-gate — additive launcher API

**Terminal disposition: BLOCKED before launch. Recommendation: REJECT approval pending independent terminal evidence.** This is neither a Cargo failure nor a test pass. No Cargo command started and no job is pending.

**originalIntent / desiredOutcome:** Close only the previous terminal-evidence gap by running four exact launcher commands offline, with `tool.monitor` registered at launch and a gate-owned receipt retaining each start, exit and applicable test counts before cleanup. **userOutcomeReview:** The reviewed bytes are still present. This re-gate cannot certify their build, strict Clippy, or focused tests. The source findings in `task-3-single-admission-core-gate.md` are unchanged; no desktop or writer acceptance.

## Blocker and command record

**violatedCriterion: CORE-TERMINAL.** The active tool interface does not expose the required monitor or a JS eval cell with the monitor binding. The shell Bun preflight returned `shell Bun globals: tool.monitor=undefined, eval-cell tool=undefined`. A background PTY alone would repeat the capture method the user specifically replaced. No fallback launch, access denial, or command failure occurred. **evidencePointer:** this section, the shell Bun capability probe, and `task-3-single-admission-core-gate.md` §“Terminal verdict and blockers”. To unblock, expose `tool.monitor` in the launch cell for this lane.

| Authorized command | Start | Exit | Test counts |
|---|---|---|---|
| `cargo check --locked --offline -p block-launcher` | Not started | — | N/A |
| `cargo clippy --locked --offline -p block-launcher -- -D warnings` | Not started | — | N/A |
| `cargo test --locked --offline -p block-launcher --lib modpack::archive::tests::versions::fresh::` | Not started | — | Unavailable |
| `cargo test --locked --offline -p block-launcher --lib modpack::archive::tests::versions::standard_marker_preempts_a_plain_version_tree -- --exact` | Not started | — | Unavailable |

## Verified before launch

Read the prior gate, implementation claim and independent code review. Fresh SHA-256 measurements matched all six delivered hashes in the prior gate. Paths below are relative to `crates/block-launcher/src/modpack/`.

| Path | SHA-256 |
|---|---|
| `archive.rs` | `c576ab8fd279bc8afae606b0a924674d5bd6ee1e5865a44b0753d178ffd51100` |
| `archive/session.rs` | `56bc6d38f06a161f8f36c50fd7208bf4785b67b38e5f0d050c35127e770fed67` |
| `mod.rs` | `1ae3f32db1e0e3ba0af9938bf17f24a6f185e81a02493c8cba9df40dfaa94b6f` |
| `archive/tests/versions.rs` | `b3dba419d5d6aff92a5c4bd5dee771252ed7f3a8cb3f3ce6065e93d894fbf2e9` |
| `archive/tests/versions/fresh.rs` | `fed8873e769e44c6b3db5735cf40f41f198113026937a3ba8c40c6bba8347d0f` |
| `archive/session/review.rs` | `cd6e84160060f33682f8c6d75b34dba88a59a53303e2e7f1629f733e1070d8b4` |

Also matched `Cargo.lock` (`bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1`) and `task-3-single-admission-core-reverse.patch` (`56865f71fdfcc27d0fcc49f3ce3e83fe6dea6adfd332e2fced79cb77f6541341`).

**Cleanup:** Confirmed the previous `/private/tmp/fresh-core-gate.0_x6hf0v` remains absent. No new inhibitor, target, fixture directory, PTY job or temporary receipt was created. This report is the only workspace write.
