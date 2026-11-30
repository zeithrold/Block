# Final gate — additive launcher `FreshInspection` API

**Recommendation: APPROVE. `CORE-TERMINAL` is closed. Blockers: none.** November 28, 2026 · Darwin arm64. This decision resolves the missing terminal evidence in `task-3-single-admission-core-gate.md` and `task-3-single-admission-core-regate.md`; neither earlier decision recorded a Cargo or test failure.

## Independent execution evidence

I read both executor receipts in full and matched their `START` lines to the commands in the prior gate. The earlier run is `task-3-single-admission-terminal-run.md` (monitor `mon_M8E0WVWZ6YCPCGPC`); the later run is `task-3-single-admission-test-counts.md` (monitor `mon_G250K9E8KN7EY95X`). Both record terminal lane exit 0. These are executor runs, not commands rerun by this final reviewer.

| Exact command | Deciding receipt | Result |
|---|---|---|
| `cargo check --locked --offline -p block-launcher` | Earlier, `EXIT check` | Cargo 0; sanitizer 0 |
| `cargo clippy --locked --offline -p block-launcher -- -D warnings` | Earlier, `EXIT clippy` | Cargo 0; sanitizer 0 |
| `cargo test --locked --offline -p block-launcher --lib modpack::archive::tests::versions::fresh::` | Later, `TEST fresh` / `EXIT fresh` | 3 passed, 0 failed, 0 ignored, 0 measured, 349 filtered out; Cargo 0, sanitizer 0 |
| `cargo test --locked --offline -p block-launcher --lib modpack::archive::tests::versions::standard_marker_preempts_a_plain_version_tree -- --exact` | Later, `TEST marker` / `EXIT marker` | 1 passed, 0 failed, 0 ignored, 0 measured, 351 filtered out; Cargo 0, sanitizer 0 |

The earlier sanitizer missed both test summaries: its zero exits do not prove any test matched. The later receipt has a nonzero pass count for each identical filter and supplies that missing evidence. Both receipts record that their private scratch directories were absent and their bounded inhibitors had neither a remaining PID nor a matching power assertion. No `CORE-TERMINAL` evidence gap remains.

## Source identity and scope

Compared all six path/digest pairs in both receipts against the delivered hashes in the prior source gate. Each pair is identical across all three records. Both executors report measuring before and after their run. These hashes identify the reviewed files, not the entire workspace. Paths are relative to `crates/block-launcher/src/modpack/`.

| Path | Matching SHA-256 |
|---|---|
| `archive.rs` | `c576ab8fd279bc8afae606b0a924674d5bd6ee1e5865a44b0753d178ffd51100` |
| `archive/session.rs` | `56bc6d38f06a161f8f36c50fd7208bf4785b67b38e5f0d050c35127e770fed67` |
| `mod.rs` | `1ae3f32db1e0e3ba0af9938bf17f24a6f185e81a02493c8cba9df40dfaa94b6f` |
| `archive/tests/versions.rs` | `b3dba419d5d6aff92a5c4bd5dee771252ed7f3a8cb3f3ce6065e93d894fbf2e9` |
| `archive/tests/versions/fresh.rs` | `fed8873e769e44c6b3db5735cf40f41f198113026937a3ba8c40c6bba8347d0f` |
| `archive/session/review.rs` | `cd6e84160060f33682f8c6d75b34dba88a59a53303e2e7f1629f733e1070d8b4` |

**Original intent and desired outcome:** one opt-in launcher call returns the full ordinary inspection or version plans from the same admission, without reopening the offered path. **User outcome review:** the same-session return, existing caller guards and cooperative cancellation were established by the prior source review (`task-3-single-admission-core-code-review.md` and the prior gate), not inferred from test counts. The executor receipts now verify the scoped build, strict Clippy and focused regressions on the matching files. This approves only the additive launcher API. It does not establish a player-facing UI change, authorize a writer, or accept Row 3 as a whole.
