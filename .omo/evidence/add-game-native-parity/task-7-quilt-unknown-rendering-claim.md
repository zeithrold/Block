# Row 7 · 7-STATUS · Quilt Setup rendering claim · November 28, 2026

**For independent review:** The automated gap identified in [attempt 2](task-7-gate-attempt-2.md) is covered for the selected Quilt build in new-game Setup. No change to product code or style, no claim of native acceptance, and no change to the outstanding storage decision.

## What the test observes

`crates/block-ui/src/games/game_wizard_tests.rs:2840–2913` adds one test next to `preview_only_loader_requires_an_explicit_choice`. The latter exercises draft validation and selection but not rendered copy; the existing Forge test covers promotions and rollback, and the long Select test covers scrolling with stable Fabric builds in pack import. Neither is a suitable extension for selected Quilt Setup copy.

The test mounts the real wizard in the headless GPUI harness. The test view has no engine. It opens the Loader draft, selects Quilt and hands the real response receiver the current request ID with `0.30.1 / None` and `0.30.0 / Some(false)` for the fixture's Minecraft `1.20.6`. Both build IDs intentionally lack a prerelease suffix. The fixture corresponds to the provider distinction tested in `crates/block-launcher/src/install/fabric.rs:593`; no provider parsing is replayed here. It uses existing draft select/apply actions, then reads the actual GPUI frame through `gpui_base::test_support::find`:

| Observation | Unknown `0.30.1` | Explicit preview `0.30.0` |
|---|---|---|
| Picker accessible radio label and initial checked state | `0.30.1`, `false` | `0.30.0`, `false` |
| Picker accessible checked state following explicit choice | `true` | `true` |
| Setup Loader card accessible description after apply | `Quilt 0.30.1\n0.30.1` | `Quilt 0.30.0\nPreview` |

`receive_wizard_catalog` accepts the current result and only auto-selects a definitely stable build. `wizard_loader_build_rows` binds the selected build to its radio. `wizard_setup` resolves the selected build's stability for the Loader card; `wizard_component_row` passes the same value/detail pair to the card's visible copy and its `ActionRow` accessibility description. The assertion observes that description on the rendered card, not a production helper or form field. It does not read pixels, assert the picker's separate visual stability badge, or exercise the pack chooser. Those conclusions from the earlier gate remain inspected, not newly executed.

## Runs and byte identity

macOS ARM64, existing checkout. Each row used one Cargo invocation:

```sh
CARGO_NET_OFFLINE=true TMPDIR=<owned-root>/tmp cargo test --locked --offline -p block-ui --lib game_wizard::tests::quilt_setup_labels_explicit_preview_but_keeps_an_unknown_build_unqualified -- --exact
```

Each used a 220,000 ms monitor deadline, a task-owned `/usr/bin/caffeinate -i -t 230 -w <watcher-shell-pid>`, and an exit trap to kill/wait only its own inhibitor and remove only its scratch directory. Cargo's reported executable was `target/debug/deps/block_ui-1fe09623da226e98` for all rows. Its per-run SHA-256 values refer to the bytes at that time; subsequent builds replaced the shared target artifact.

| Run | Terminal Cargo result | Test module SHA-256 | Test executable SHA-256 |
|---|---|---|---|
| Original subscription, recovered before retry | 101; missing `wizard-loader-quilt` via simulated click helper | `334c32e1b1c0409d32efd032ae53ba8f653ba4a31743a3965b181b5a6c2f0097` | `7823b9b97f3325a71d6424075d682f98eb01e0f643662113f655f984f9126e38` |
| Direct setup, simulated build click | 101; radio stayed unchecked after simulated click | `6bdb9fd4097c7140a10ce5d2df0b9a041a101f8dbaab42beebdd4c46ad87127f` | `0ec5c7de790b59601aef51d89356c3e27a812b2d61a71b6619f75732484172df` |
| Final test with existing draft actions | 0; 1 passed, 639 filtered out | `83307c6b4edc7572af046217d0e170d9ae72cc90081a189fbaf531f59e846092` | `6ee3ae1ee3b4a7ae494cd6bfd701e406d9351f3af94e77523e1a9b2ef647179e` |
| Fixture-only mutation | 101; expected assertion failure below | `d68278f9eca58704c062904c7814c3fe0bef6ca0f77e8ea0f4dc6465cd24dc37` | `27ab26c5a4e9377e37d856b8f1973437a3c6afec457b445741e50bc4b0baf115` |
| Restored source and rebuilt | 0; 1 passed, 639 filtered out | `83307c6b4edc7572af046217d0e170d9ae72cc90081a189fbaf531f59e846092` | `af077a32b3b87b70a1b7f6de21e2ed92b4c854fc7e652373d0b5c8754a3eab8a` |

The first two runs were test-driver failures, not evidence of a product failure. The final driver invokes the existing production draft actions rather than claiming pointer hit testing. For the benign mutation, only `0.30.1`'s fixture field changed from `None` to `Some(false)` with assertions unchanged. It reached the same selected Setup card and failed at line 2910: actual `Some("Quilt 0.30.1\nPreview")`, expected `Some("Quilt 0.30.1\n0.30.1")`. Exact source bytes were restored, then the test was rebuilt and passed again. No production file was mutated.

## Scope and teardown

- Branch `main`, HEAD `4b3b845fc7da39ed162ef666538d3b10784df395`. The starting wizard test module was already dirty (SHA-256 `7c744fd7bff4ccc2cff3ae515da0352d47fd41ffe322b27e83a894ce0e2b03ff`). Removing precisely the inserted 75 lines recovers those starting bytes. This test and this evidence note are the only authored changes.
- The SHA-256 of `GIT_MASTER=1 git diff --no-ext-diff --binary HEAD -- . ':(exclude)crates/block-ui/src/games/game_wizard_tests.rs'` was `cdf0eec6456efe4d4ee814cac8cbf48f2c17b80f1f80f860bc9f480600ea8b6e` before and after. This is a tracked diff fingerprint, not a claim about all untracked bytes. The staged diff was empty throughout. `Cargo.lock` stayed `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1`; the wizard renderer stayed `069108daf9072b35af25b92c2aa2d0e0e576ae632cee74429dd84207fa770a6b`.
- `rustfmt --edition 2024 --check crates/block-ui/src/games/game_wizard_tests.rs`, `cargo fmt --all -- --check`, and `GIT_MASTER=1 git diff --check HEAD -- crates/block-ui/src/games/game_wizard_tests.rs` passed. The scoped test-junk scan returned 1 for the same preexisting fixed sleep at line 2260; no finding in the new hunk. The test module was already oversized (3,205 → 3,275 pure LOC); splitting it is outside the required existing-module scope. LSP diagnostics timed out; the final Cargo test compiled. Full workspace Clippy/tests were not run.
- All owned roots and inhibitors were verified absent after exit: `/tmp/block-r7-quilt.2h4rihYD` / `47763`, `/tmp/block-r7-quilt.gM2PSox0` / `48004`, `/tmp/block-r7-quilt.UnL2tR49` / `48118`, `/tmp/block-r7-quilt.8niFWdEt` / `48251`, and `/tmp/block-r7-quilt.2uppwDeC` / `48375`. The shared Cargo cache remains.
- No network, real game data, extra checkout, Git write or remote, native app launch/input/capture, or Linux/Windows execution. This closes only the targeted headless automated evidence gap; 7-NATIVE remains open.
