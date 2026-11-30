# Task 3 — independent launcher terminal run

November 28, 2026 · Darwin arm64 · existing Block checkout.

**All four authorized Cargo commands exited 0. Both focused test counts are unavailable.** This supplies independent exit and cleanup evidence to the gate owner; it does not satisfy the test-count portion of `CORE-TERMINAL` or establish desktop acceptance.

Read the full core re-gate and prior gate. Confirmed `typeof tool.monitor === 'function'` in the JavaScript eval cell and read the Bun skill before starting the single monitored run. The existing monitor `mon_M8E0WVWZ6YCPCGPC` / `bash_1` returned the following terminal receipt on resumption; its completion event independently reported exit 0. No command was relaunched.

```text
TERMINAL_RECEIPT_BEGIN
SETUP platform=Darwin arm64 scratch=/private/tmp/block-task3-terminal.nQV2o6oT inhibitor_pid=67956 inhibitor_limit_s=1500
START check cargo check --locked --offline -p block-launcher
EXIT check cargo_exit=0 sanitizer_exit=0
START clippy cargo clippy --locked --offline -p block-launcher -- -D warnings
EXIT clippy cargo_exit=0 sanitizer_exit=0
START fresh cargo test --locked --offline -p block-launcher --lib modpack::archive::tests::versions::fresh::
TEST fresh counts-unavailable
EXIT fresh cargo_exit=0 sanitizer_exit=0
START marker cargo test --locked --offline -p block-launcher --lib modpack::archive::tests::versions::standard_marker_preempts_a_plain_version_tree -- --exact
TEST marker counts-unavailable
EXIT marker cargo_exit=0 sanitizer_exit=0
CLEANUP inhibitor_pid=67956 ps_exit=1 pmset_exit=0 matching_assertions=0
CLEANUP scratch=absent scope=owned-target-and-fixtures path=/private/tmp/block-task3-terminal.nQV2o6oT
TERMINAL_RECEIPT_END lane_exit=0
```

The sanitizer expected `test result.` and rejects the `test result:` prefix. Raw Cargo output was not retained upstream of the sanitizer, so the terminal output cannot recover passed, failed, ignored, measured, or filtered-out counts for either test command. A zero exit does not establish how many tests matched. The cleanup receipt records no remaining inhibitor process or assertion; an independent post-run `lstat` of the exact scratch path returned `ENOENT`.

## Scoped source identity

Measured SHA-256 before launch and after completion; all six matched both gate records at both points. Paths are relative to `crates/block-launcher/src/modpack/`.

| Path | SHA-256 |
|---|---|
| `archive.rs` | `c576ab8fd279bc8afae606b0a924674d5bd6ee1e5865a44b0753d178ffd51100` |
| `archive/session.rs` | `56bc6d38f06a161f8f36c50fd7208bf4785b67b38e5f0d050c35127e770fed67` |
| `mod.rs` | `1ae3f32db1e0e3ba0af9938bf17f24a6f185e81a02493c8cba9df40dfaa94b6f` |
| `archive/tests/versions.rs` | `b3dba419d5d6aff92a5c4bd5dee771252ed7f3a8cb3f3ce6065e93d894fbf2e9` |
| `archive/tests/versions/fresh.rs` | `fed8873e769e44c6b3db5735cf40f41f198113026937a3ba8c40c6bba8347d0f` |
| `archive/session/review.rs` | `cd6e84160060f33682f8c6d75b34dba88a59a53303e2e7f1629f733e1070d8b4` |

Only this receipt was written in the checkout. No source changes, Git, networking, separate checkout or host, real data, security reproduction, workspace or `first_run` retry, or desktop verification.
