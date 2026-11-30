# Row 3 repair — ready for independent recheck, not gate approval

Baseline: existing Darwin ARM64 checkout, `main` at `4b3b845fc7da39ed162ef666538d3b10784df395`. Read `task-3-independent-gate.md`; before editing, `shasum -a 256 -c .omo/evidence/add-game-native-parity/task-3-reviewed-manifest.sha256` passed on all 19 rejected-source paths. No Git writes, dependencies, remote, desktop, or extra checkout. Index empty at handoff.

## Three observable changes

| Gate finding | Repair and evidence |
|---|---|
| Unpinned BootstrapLauncher child offered as Vanilla | `chain_target` retains the document that supplied the first effective main, selected loader and build. Plain checks the effective main against supported loader families before returning Ready or NeedsTarget; knowing a class name is not proof of a build. The directory adapter projects the same MC and loader as before. The public regression first returned two Ready Vanilla rows on the rejected code. Now only the Vanilla parent is Ready; the child is blocked at `Garden`. Adding the exact NeoForge library makes the child Ready with build `1.20.1-47.1.106`. Keeping the pin but changing the entry point to Fabric blocks it again. |
| Failed inherited build or entry point blamed on the selected child | The walk tracks where a missing child pin is filled from a same-family parent, independently of the family’s origin. Plain validates an exact build at its evidence document, and entry-point compatibility at the effective main’s document. Before repair the inherited invalid Forge build blamed `Garden`; after repair both rows identify `1.20.1`. Public tests also check a child that independently establishes Forge but borrows its parent’s bad build, and an inherited unpinned LaunchWrapper. No new directory admission rule. |
| Cancellation during reinspection left an operation lock | One token travels from Stop/close or the existing create/extract/install caller through archive admission. Raw record traversal, marker dispatch, per-profile/per-row processing and overlay hashing have cooperative checks. Snapshot acquisition and overlay digesting use the same 64 KiB checked read loop; the snapshot digest covers the bytes delivered to the immutable buffer. Create checks again **after** descriptor preparation and immediately before `create_dir_all`/guard acquisition. Extract retains its check before destination creation. Direct install checks after descriptor reinspection and before the create-enabled resource lease. The existing post-admission stage/publication and install failure handling were not moved or replaced. |

Cancellation is cooperative, not an atomic filesystem transaction: an OS read or bounded per-document parse already in progress can finish before cancellation is observed. The fresh worker now owns an inspection token and still discards mismatched request IDs. Convenience APIs without a token retain their signatures.

## Tests and limits of proof

The two public target regressions were run on the rejected implementation: **both failed for the reported target/origin values** (exit 101). Both passed after repair. The positive pin is a different literal target, not a value computed from the output.

For cancellation after work begins, an ordinary `Write` recipient cancels upon receiving real bytes in the production intake routine. The test requires a nonempty delivered prefix, unread input and a cancellation error rather than a completed digest. A second test cancels after successful actual admission and verifies extraction fails with no destination. Neither uses a sleep, timer or production test hook. These exercise byte intake and the extraction boundary, not a precisely timed end-to-end create. The create-lock claim additionally rests on the now-explicit check immediately before its first effect; the external gate’s two-operation timing probe was **not** rerun here.

| Command | Result |
|---|---|
| `cargo test --locked --offline -p block-launcher --lib modpack` | 94 passed; includes new target and cancellation tests |
| Same command with `game_import` and `library::pack_tests` filters | 21 and 19 passed respectively |
| `cargo test --locked --offline -p block-launcher --test catalog_registration --test catalog_fingerprint` | 15 registration + 2 fingerprint passed |
| `cargo clippy --locked --offline -p block-launcher --lib --tests -- -D warnings` | Passed |
| `cargo check --locked --offline -p block-ui --tests` | Passed; compilation only, no native UI acceptance |
| Scoped `rustfmt --edition 2024 --config skip_children=true --check`, `GIT_MASTER=1 git diff --check`, installed test-junk detector on changed test bodies | Passed. Editor LSP timed out on some patches; compiler and Clippy supplied diagnostics. |

No existing tests were removed. No full workspace run, new native/platform claim, stress test, game launch or independent gate. No change to archive limits, archive identity, schema-1 recovery authority, batch writing or the later selection page.

## Scope for handoff

The following 17 checkout-relative source paths are in receipt order. SHA-256 of the concatenated `sha256`, two spaces, path, newline records for these complete files: `a79cea7f6c7291d356ad801bc18cea58595eecc28c4a4860ee90c87db85ac271`. This is a repair receipt, not permission to stage full mixed files.

```
crates/block-launcher/src/game_import.rs
crates/block-launcher/src/game_import/classification.rs
crates/block-launcher/src/game_import/metadata.rs
crates/block-launcher/src/library.rs
crates/block-launcher/src/modpack/archive.rs
crates/block-launcher/src/modpack/archive/intake.rs
crates/block-launcher/src/modpack/archive/overlay_review.rs
crates/block-launcher/src/modpack/archive/session.rs
crates/block-launcher/src/modpack/archive/tests/versions.rs
crates/block-launcher/src/modpack/archive/tests/versions/targets.rs
crates/block-launcher/src/modpack/candidates.rs
crates/block-launcher/src/modpack/descriptor.rs
crates/block-launcher/src/modpack/mod.rs
crates/block-launcher/src/modpack/plain.rs
crates/block-ui/src/runtime/engine.rs
crates/block-ui/src/games/modpack_import.rs
crates/block-launcher/src/modpack/archive/tests.rs
```

Mixed UI scope verified in memory: `engine.rs` bytes outside `Engine::inspect_pack` matched their pre-repair bytes; the method only takes/passes/checks the token. Full file before/after: `0f2dd8538cb9c1953057b590ebedf8159e8bea8777de18a080acc6495bb0d36c` / `d52a50d2c9461cefb1f21a3dd55321c758fb73233a866ab4da9548dc65c8f3af`. Removing just the begin-inspection token reset, dispatch argument, and Stop call from `modpack_import.rs` reproduced its complete starting bytes: `e819885907de140b6b36f4bc7c640a17168b305ead77600f53c762f2afe0719b` (final `86555ffb2415a1023be6fcb4eded22622d7cfe50623c31ddbbdbeb184bc28109`).

The new intake and target-test owners measure 62 and 75 pure lines. The unchanged responsibility boundaries of already oversized Library, pack parser/descriptor and mixed UI owners were retained rather than repartitioning unrelated work. `classification.rs` (245) and `metadata.rs` (242) are near the size threshold; a further target-policy change should split out the checked-target decision.

Cleanup: the bounded task-owned `caffeinate -i -t 3600`, PID 59177, held `PreventUserIdleSystemSleep`; terminated only that session. `ps -p 59177` and `pmset -g assertions` confirmed its process and assertion were absent.
