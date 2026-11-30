# Row 3 — exact archive no-write gate

November 28, 2026 · macOS ARM64 · existing Block checkout.

**Partial: cancellation passed; library rejection not run.** The original lane stopped on a permission denial. This is not a pass for the two-selector gate, the 44-path composition, or native desktop acceptance.

## Original terminal evidence

The actual JS `tool.monitor` binding registered `mon_HTYCZ8PP481Z13X8` / `bash_1`. The same subscription remained active through terminal exit; the original output was recovered without rerunning or rerouting. The summary checker preflight returned `0` for a named pass with a valid one-test summary, `42` for a zero-match summary, and `42` for a missing summary.

| Exact selector | Terminal count | Cargo / summary / executable check exits |
|---|---|---|
| `modpack::archive::tests::cancellation_after_successful_admission_leaves_no_extraction_directory` | 1 passed, 0 failed, 0 ignored, 0 measured, 352 filtered out (0.01 s); exact named line ended in `... ok` | `0 / 0 / 0` |
| `library::pack_tests::changed_version_source_is_rejected_before_creation_or_install_effects` | Not launched; no count or result | Not applicable |

The first invocation used `cargo test --locked --offline -p block-launcher --lib <selector> -- --exact`. Cargo reported `target/debug/deps/block_launcher-c9b76f06690073ff` under the private target, SHA-256 `da56a88de23177f32031eff23750806bab5b25c44f66a9af09e19ded626e5768`. The executable check verified the reported executable and its hash; the test process succeeded as reported by Cargo, not by a separately captured process exit or a second execution.

The first invocation also reported `Operation not permitted` from `xcrun` and linker `cc` when they attempted to create `xcrun_db-*` cache files in the platform temp directory outside the private root. The wrapper detected the denial after collecting the first invocation's output and stopped before launching the second selector. Lane and watcher both exited `46`.

## Observed behavior and limits

- `archive/tests.rs:15`: a disposable Plain ZIP containing `options.txt` is inspected and successfully admitted before cancellation. The passing case asserts the exact `pack import cancelled` error and that the requested extraction directory is absent afterward. It does not test cancellation during copying or claim that all archive paths leave no effects.
- `library/pack_tests.rs:1306` (source inspection only): after successful baseline creation, each benign ZIP rewrite removes the original `options.txt` overlay as well as introducing version metadata. The case checks generic errors for creation under a new ID, creation under the existing ID, and install under the existing ID. Its postconditions check absence of the resource lock, new instance directory and new import lock, plus byte equality of the catalog and published descriptor. Because both the overlay and version source change and the errors are generic, the assertions cannot identify which guard refused each operation. None of those library postconditions were observed in this run.

## Storage and teardown

The lane used the installed `1.99.0-aarch64-apple-darwin` toolchain, a cleared environment, private Cargo home, target, HOME, TMPDIR and XDG roots, and the existing local registry through a read-only sandbox boundary. Networking was denied. The task-owned `caffeinate` PID `98246` had a 1,500-second bound. Terminal cleanup reported `ps_exit=1`, `pmset_exit=0`, and `matching_assertions=0`; `/private/tmp/block-row3-nowrite.5YMxQleT` was reported absent and independently returned `ENOENT` on post-run `lstat`.

## Scoped source identity

All 16 full-file SHA-256 pins matched before registration and after terminal completion. This is not a whole-checkout or whole-build identity check.

| Checkout-relative path | SHA-256 before and after |
|---|---|
| `Cargo.toml` | `84ec83fe9e7b0bb9ecaf7cd605cde8d4587f458d6d81db526dc3f58a892cd09c` |
| `Cargo.lock` | `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1` |
| `crates/block-launcher/Cargo.toml` | `603c0a21b50aa33b8abad30edcfe019150268e9547d2433816e866494c684049` |
| `crates/block-launcher/src/modpack/archive/tests.rs` | `ff02c0c727d984211bfc6e8c6265fb3c644f1037f3e7f1c10a15e7aba200690b` |
| `crates/block-launcher/src/library/pack_tests.rs` | `6d53b96dc007b9ed5692cf75517391ab435389a59198b5aec0158178e260c593` |
| `crates/block-launcher/src/library.rs` | `c51c8797acaa40ee8f1a763d895ac52f538f5cbde27c5464bcd185412624a02b` |
| `crates/block-launcher/src/modpack/mod.rs` | `1ae3f32db1e0e3ba0af9938bf17f24a6f185e81a02493c8cba9df40dfaa94b6f` |
| `crates/block-launcher/src/modpack/archive.rs` | `c576ab8fd279bc8afae606b0a924674d5bd6ee1e5865a44b0753d178ffd51100` |
| `crates/block-launcher/src/modpack/archive/session.rs` | `56bc6d38f06a161f8f36c50fd7208bf4785b67b38e5f0d050c35127e770fed67` |
| `crates/block-launcher/src/modpack/archive/session/review.rs` | `cd6e84160060f33682f8c6d75b34dba88a59a53303e2e7f1629f733e1070d8b4` |
| `crates/block-launcher/src/modpack/archive/intake.rs` | `ba9f5ab062e151ef5013f69410fb3b25ed0582bcb04e7deb624bbcdffd3da58a` |
| `crates/block-launcher/src/modpack/descriptor.rs` | `34306b73d4a734720cdfbf5e1693940baf3c53bb2e0ebb3ea8b0961fe85aa00a` |
| `crates/block-launcher/src/modpack/plain.rs` | `2a9ab2f77ae42936035bbc42533739817f6d3794ef90609943016845e3c4d826` |
| `crates/block-launcher/src/modpack/candidates.rs` | `26a744c4b3733ffb6b93b6f5ce96665e55bf6a643da4443c72dd6b2e8415116b` |
| `crates/block-launcher/src/modpack/archive/tests/versions.rs` | `b3dba419d5d6aff92a5c4bd5dee771252ed7f3a8cb3f3ce6065e93d894fbf2e9` |
| `crates/block-launcher/src/modpack/archive/tests/versions/fresh.rs` | `fed8873e769e44c6b3db5735cf40f41f198113026937a3ba8c40c6bba8347d0f` |

Only this workspace receipt was added. No source, plan or ledger edits; no additional tests, Git, remote host access, credentials, real data, or additional checkout.
