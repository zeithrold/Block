# Row 3 — exact archive boundary gate

November 28, 2026 · macOS ARM64 · existing Block checkout.

**PASS for both exact launcher tests.** This adds terminal evidence for two archive contracts not covered by the 12-test Plain run in `task-3-current-plain-test-gate.md`. It does not establish full Row 3 acceptance, the 44-path composition, or native desktop acceptance on any platform.

## Terminal evidence

Recovered the original `mon_2SZQ23VKNKZJCZ1J` / `bash_1` terminal result without relaunching either test. Each selector below ran once as `cargo test --locked --offline -p block-launcher --lib <selector> -- --exact`.

| Exact selector | Terminal count | Cargo / sanitizer / executable check exits |
|---|---|---|
| `modpack::archive::tests::versions::invalid_singleton_is_reviewable_but_never_a_manual_target` | 1 passed, 0 failed, 0 ignored, 0 measured, 352 filtered out (0.01s) | 0 / 0 / 0 |
| `modpack::archive::tests::versions::singular_copy_rechecks_exact_bytes_not_just_the_profile_declaration` | 1 passed, 0 failed, 0 ignored, 0 measured, 352 filtered out (0.00s) | 0 / 0 / 0 |

Both named case lines ended in `... ok`. Lane and watcher exits were both `0`. Before launch, the actual JS monitor binding was verified, and the sanitizer returned `0` for one named pass with a valid summary, `42` for a zero-match summary, and `42` for a missing summary.

Both invocations reported the same executable under the private target, `target/debug/deps/block_launcher-c9b76f06690073ff`, with SHA-256 `b76e907d628b5e535bec767db346f4e28025adba33b4454731be27ee29c64eb3`. The lane used the installed `1.99.0-aarch64-apple-darwin` toolchain and existing local Cargo registry with private Cargo home, target, HOME, TMPDIR, and XDG directories.

Teardown: owned `caffeinate` PID `97380` (1,500-second limit) was released. The terminal recorded `ps_exit=1`, `pmset_exit=0`, and `matching_assertions=0`. It reported `/private/tmp/block-row3-archive.D1evBaSU` absent; independent post-run `lstat` returned `ENOENT`.

## Contracts exercised

- `archive/tests/versions.rs:89`: four ordinary synthetic version documents exercise missing parent, mismatched ID, unsupported format, and a cycle. Each remains visible as an unsupported review with the corresponding blocked reason; singular inspection rejects it rather than allowing manual selection. The four controls are one libtest case.
- `archive/tests/versions.rs:151`: a disposable ZIP is rewritten with its JSON fields reordered but with the same version declaration. Explicit extraction rejects the changed bytes, asks for reinspection, and leaves the destination absent. This is an identity check on benign generated data, not exploit reproduction or proof of successful extraction.

## Scoped source identity

All 13 full-file SHA-256s matched before registration and after terminal completion. The first nine also match the prior Plain and single-admission core gate receipts. This is not a whole-checkout or whole-build identity claim.

| Checkout-relative path | SHA-256 |
|---|---|
| `crates/block-launcher/src/modpack/archive.rs` | `c576ab8fd279bc8afae606b0a924674d5bd6ee1e5865a44b0753d178ffd51100` |
| `crates/block-launcher/src/modpack/archive/session.rs` | `56bc6d38f06a161f8f36c50fd7208bf4785b67b38e5f0d050c35127e770fed67` |
| `crates/block-launcher/src/modpack/mod.rs` | `1ae3f32db1e0e3ba0af9938bf17f24a6f185e81a02493c8cba9df40dfaa94b6f` |
| `crates/block-launcher/src/modpack/archive/tests/versions.rs` | `b3dba419d5d6aff92a5c4bd5dee771252ed7f3a8cb3f3ce6065e93d894fbf2e9` |
| `crates/block-launcher/src/modpack/archive/tests/versions/fresh.rs` | `fed8873e769e44c6b3db5735cf40f41f198113026937a3ba8c40c6bba8347d0f` |
| `crates/block-launcher/src/modpack/archive/session/review.rs` | `cd6e84160060f33682f8c6d75b34dba88a59a53303e2e7f1629f733e1070d8b4` |
| `crates/block-launcher/src/modpack/plain.rs` | `2a9ab2f77ae42936035bbc42533739817f6d3794ef90609943016845e3c4d826` |
| `crates/block-launcher/src/modpack/candidates.rs` | `26a744c4b3733ffb6b93b6f5ce96665e55bf6a643da4443c72dd6b2e8415116b` |
| `crates/block-launcher/src/modpack/archive/intake.rs` | `ba9f5ab062e151ef5013f69410fb3b25ed0582bcb04e7deb624bbcdffd3da58a` |
| `crates/block-launcher/src/modpack/archive/tests.rs` | `ff02c0c727d984211bfc6e8c6265fb3c644f1037f3e7f1c10a15e7aba200690b` |
| `Cargo.toml` | `84ec83fe9e7b0bb9ecaf7cd605cde8d4587f458d6d81db526dc3f58a892cd09c` |
| `Cargo.lock` | `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1` |
| `crates/block-launcher/Cargo.toml` | `603c0a21b50aa33b8abad30edcfe019150268e9547d2433816e866494c684049` |

Only this receipt was added. No source edits, additional tests, formatter, Git, network, remote-host access, credentials, real player data, or additional checkout.
