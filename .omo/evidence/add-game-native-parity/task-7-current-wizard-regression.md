# Row 7 — current wizard regression, macOS ARM64

**November 28, 2026 — both requested Cargo checks passed** in the existing checkout on macOS 27.0.1 (arm64). This is a fresh focused run after the later Row 7/8 changes, not a clean rebuild, a workspace gate, or native acceptance.

## Terminal results

Read plan Row 7 (`.omo/plans/add-game-native-parity.md:143–153`) and both `current-workspace-offline-check*.md` receipts. Before execution, confirmed the exact `#[test]` in `crates/block-ui/src/runtime/engine.rs:3528–3585`, inside `mod tests` declared at line 2235.

| Command | Test runner result | Cargo exit | PTY monitor |
|---|---|---:|---|
| `cargo test --locked --offline -p block-ui --lib game_wizard` | **64 passed; 0 failed; 0 ignored; 0 measured; 577 filtered out**; 1.04 s | 0 | `mon_2XP9V3WWZN1B1VP7`, wrapper exit 1 after Cargo finished |
| `cargo test --locked --offline -p block-ui --lib engine::tests::game_wizard_reloads_only_the_three_most_recent_successful_setup_versions -- --exact` | **1 passed; 0 failed; 0 ignored; 0 measured; 640 filtered out**; 0.07 s | 0 | `mon_QZ9D56YDWDP8CQFP`, wrapper exit 0 |

The first runner reported `running 64 tests` and `test result: ok`; its wrapper then failed because the installed Python lacks `hashlib.file_digest`. The wrapper cleanup completed. The binary digest was recovered independently before the second launch. The second monitor ran only the exact engine command, reported the full test name with `ok`, and captured the same binary digest using the compatible SHA-256 API. No test was retried and no access denial was reported.

## What this adds

- The earlier `63/63` in `task-7-add-game-native-parity.txt` and `task-7-gate-attempt-2.md` was on an earlier snapshot. The current `64/64` includes `game_wizard::tests::quilt_setup_labels_explicit_preview_but_keeps_an_unknown_build_unqualified`: the selected unknown build remains unqualified, while an explicitly non-stable build is labeled Preview. This is new **grouped-run** evidence; `task-7-quilt-unknown-rendering-gate.md` already passed that case in isolation.
- The current group also reverified existing cases, including Forge badges under search, stale responses after a Minecraft version switch, delisted builds, and independent registration outcomes with unchanged recent versions. The separate exact run is a fresh isolation check, not an additional distinct case: this test also passed in the group. It waits for the setup operation result and reloads preferences from the disposable root after each attempt. It verifies fourth-success eviction, duplicate promotion without duplication, and preservation after pre-cancellation and rejected empty-version save.
- The group filter did not run the separately named Row 8 root-close focus test or the ordinary ZIP worker admission test. The former has its own GPUI receipt. The prior ZIP receipt demonstrates admission followed by the expected missing-required-file failure with unchanged recents, not a successful ZIP install. Neither this run nor that receipt verifies recents after a successful ZIP installation; no native interaction or acceptance is claimed here.
- The workspace blocker is unchanged: the earlier full recipe stopped at `cargo fmt --all -- --check` with an unattributed permission error on its final attempt. It reached neither type-checking, Clippy nor workspace tests. This run did not execute or bypass the formatter and gives no formatting or workspace verdict.

## Isolation and teardown

Used the established GPUI test profile and existing build target/local dependency cache, with the installed `1.99.0-aarch64-apple-darwin` toolchain, `CARGO_NET_OFFLINE=true`, `--locked --offline`, private `HOME`, `TMPDIR` and XDG roots, and sandbox-denied networking. No native GUI, real user data, credentials, Git, remote, extra checkout, formatter, workspace checks, or source edits. The only authored workspace file is this receipt; shared compilation caches were retained.

Each PTY subscribed to runner output and process exit. The supervisors bounded the Cargo lane at 750 s, the terminal subscription at 780 s, and their own `caffeinate -i -t 900 -w <supervisor-pid>` at 900 s. Both supervisors terminated and reaped their inhibitor (`wait=-15`); `ps -p` returned 1 with no PID row. Independent teardown found neither scratch path (including as a symlink), no process at the four owned PIDs (`ESRCH`), and no assertion for either inhibitor PID in `pmset -g assertions` (exit 0). No permanent power setting was changed.

| Run | Disposable root | Supervisor / inhibitor PIDs |
|---|---|---|
| Group | `/private/tmp/block-row7-wizard-4nail2gh` | 58433 / 58438 |
| Exact | `/private/tmp/block-row7-wizard-sztun_nx` | 58502 / 58503 |

## SHA-256 provenance

The selected checkout inputs below matched before the first run, between runs, and after both runs. This is not a workspace-wide fingerprint. Cargo selected `target/debug/deps/block_ui-1fe09623da226e98` for both commands. Its digest after the group, in the exact monitor, and at final teardown was `82e3bb6861493e02cbe2621eb51af188482295ecc6162962a7555fe66e63447c`.

| Path | SHA-256 |
|---|---|
| `Cargo.toml` | `84ec83fe9e7b0bb9ecaf7cd605cde8d4587f458d6d81db526dc3f58a892cd09c` |
| `Cargo.lock` | `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1` |
| `crates/block-ui/Cargo.toml` | `d76577a273538cfed757214142d1d91022763803bdaaa12360e402f4d0703ac5` |
| `crates/block-ui/src/games/game_wizard.rs` | `069108daf9072b35af25b92c2aa2d0e0e576ae632cee74429dd84207fa770a6b` |
| `crates/block-ui/src/games/game_wizard_tests.rs` | `83307c6b4edc7572af046217d0e170d9ae72cc90081a189fbaf531f59e846092` |
| `crates/block-ui/src/runtime/engine.rs` | `f7cdbbf6cf3680552b1fbd2a5de71121a671f6142b47efce7d00427e1363a1a5` |
| `crates/block-ui/src/runtime/engine_pack_tests.rs` | `da80288b375812e2a21118743ea65a7bf9ccab82d5eb48e04c2ee07cd88f1a79` |
| `crates/block-ui/src/settings/appearance.rs` | `d048bf27bd178fe33997213554cb017512ad5b8dc871d1d07dc3dd4f4a820bc8` |
| `crates/block-ui/src/setup/first_run.rs` | `8007875eb5ce05d46f37e38a68874a6f5282f8d44205aa22886f1009bf47e87d` |
| `crates/block-ui/src/setup/first_run_tests.rs` | `ee1f84781aba3a1d8bdb23ddb6a92794ef863198807a5735d7084ed36b61dd3b` |
| `crates/block-ui/src/games/import_games.rs` | `118a7a2d357344149d8aef6fb7612c0aba8962a879d56e3ca0e12e71005ee69a` |
| `crates/block-ui/src/games/quick_import.rs` | `9c7e45e0b02a6b91f7f7481dd984a0d1c5a277304bcb36051ad39ccd48312cb3` |
| `crates/block-ui/src/games/modpack_import.rs` | `86555ffb2415a1023be6fcb4eded22622d7cfe50623c31ddbbdbeb184bc28109` |
| `crates/block-launcher/src/install/fabric.rs` | `6254df2c36298d8beca4ae6104e2a7a03ee267c44227244e38b245b03c1b2330` |
| `crates/block-launcher/src/install/forge.rs` | `6946e1876a5986719e2cb931a349b4986647bb43f2cbdd6d2ac812c4f815d07a` |
| `crates/block-launcher/src/install/neoforge.rs` | `4a1790e5fc1c8554f3888596e0210281f9f4d2308737db149fd7e8a4c5af8cc2` |
