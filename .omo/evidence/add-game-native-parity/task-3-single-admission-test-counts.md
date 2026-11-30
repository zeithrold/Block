# Row 3 — independent focused launcher test counts

November 28, 2026 · Darwin arm64 · existing Block checkout.

Both authorized test filters passed with nonzero counts. This closes the missing test-count evidence in `task-3-single-admission-terminal-run.md`; it does not establish desktop acceptance. Launcher check and strict Clippy were not repeated.

Before launch, the exact AWK sanitizer passed nine representative cases: passing multi-test and singleton summaries, a failed-test summary, missing summary, zero matches, ignored-only matches, duplicate summaries, malformed summary, and access denial. Missing and zero-executed summaries fail the lane; raw Cargo output is not retained. Both sanitized summaries and exit lines below were recovered from the existing eval monitor `mon_G250K9E8KN7EY95X` / `bash_2`; its terminal event reported exit 0. Neither command was relaunched on resumption.

```text
TEST_COUNTS_RECEIPT_BEGIN
SETUP platform=Darwin arm64 scratch=/private/tmp/block-task3-counts.MpKItsNI inhibitor_pid=70128 inhibitor_limit_s=1500
START fresh cargo test --locked --offline -p block-launcher --lib modpack::archive::tests::versions::fresh::
TEST fresh test result: ok. 3 passed; 0 failed; 0 ignored; 0 measured; 349 filtered out; finished in 0.02s
EXIT fresh cargo_exit=0 sanitizer_exit=0
START marker cargo test --locked --offline -p block-launcher --lib modpack::archive::tests::versions::standard_marker_preempts_a_plain_version_tree -- --exact
TEST marker test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 351 filtered out; finished in 0.00s
EXIT marker cargo_exit=0 sanitizer_exit=0
CLEANUP inhibitor_pid=70128 ps_exit=1 pmset_exit=0 matching_assertions=0
CLEANUP scratch=absent scope=owned-target-and-fixtures path=/private/tmp/block-task3-counts.MpKItsNI
TEST_COUNTS_RECEIPT_END lane_exit=0
```

Cleanup verified that the task-owned inhibitor and its assertion were gone. A separate post-run `lstat` on the exact owned build and fixture scratch path returned `ENOENT`.

## Source identity

All six SHA-256 measurements matched before launch and after completion, and matched the prior receipt. Paths are relative to `crates/block-launcher/src/modpack/`.

| Path | SHA-256 |
|---|---|
| `archive.rs` | `c576ab8fd279bc8afae606b0a924674d5bd6ee1e5865a44b0753d178ffd51100` |
| `archive/session.rs` | `56bc6d38f06a161f8f36c50fd7208bf4785b67b38e5f0d050c35127e770fed67` |
| `mod.rs` | `1ae3f32db1e0e3ba0af9938bf17f24a6f185e81a02493c8cba9df40dfaa94b6f` |
| `archive/tests/versions.rs` | `b3dba419d5d6aff92a5c4bd5dee771252ed7f3a8cb3f3ce6065e93d894fbf2e9` |
| `archive/tests/versions/fresh.rs` | `fed8873e769e44c6b3db5735cf40f41f198113026937a3ba8c40c6bba8347d0f` |
| `archive/session/review.rs` | `cd6e84160060f33682f8c6d75b34dba88a59a53303e2e7f1629f733e1070d8b4` |

The prior receipt's pre- and post-run SHA-256 was `5ff4510472b9823f45a8b690d61cba9e7541ce9232c072f986cd4e17d0b2d6e9`. Only this new evidence file was written in the checkout. No source edits, Git, networking, remote host, separate checkout, or real player data.
