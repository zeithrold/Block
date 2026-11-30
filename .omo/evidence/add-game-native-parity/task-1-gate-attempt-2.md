# Row 1, attempt 2 — launcher core approved; consumer gate pending

- **recommendation:** APPROVE for the assessed `block-launcher` scope. **AdversarialVerify:** `confirmed` (core only), high confidence. **blockers:** `[]` for that scope. This is not a `FullyDone` decision for row 1.
- **originalIntent:** A player can register a reference to the local installation they reviewed. They need not register its parent or let Block modify their files.
- **desiredOutcome:** Save only the selected child of an unchanged, supported chain. With missing review evidence, changed bytes or an unsupported dependency, explain the failure and leave the catalog alone.
- **userOutcomeReview:** All three prior findings are closed in the public core API. Both children with unresolved inherited Fabric now identify the actual parent. Adding the loader build to that same parent changes the outcome to exactly one Registered child. It remains Pending, not verified launchable.
- **Separate consumer gate:** no UI verdict. The executor records two failing `engine.rs` success fixtures at `task-1-add-game-native-parity.txt:232–240`. At inspection, `crates/block-ui/src/runtime/engine.rs:3044–3069` constructed a bare version ID. The UI owner must supply a fresh result for the success, stale/invalid, cancellation, failed-save and persisted-state assertions; do not weaken them or reopen bare-ID acceptance. The first-run fixture in plan line 92 is also a consumer check, not a core result. This reviewer neither edited nor ran UI tests.

## Independent manual QA: what actually landed on disk

Only checkout: `/Users/zeithrold/Documents/Develop/Native/Block`, Darwin arm64, `main` at `04e1477e3192c7d7ce0cbf850025284140461d0b`. `P=/tmp/block-st_01a21e85.N1o9Kvsq` was created by `mktemp -d /tmp/block-st_01a21e85.XXXXXXXX`. Each case had separate `$P/<case>/game` and initially empty `$P/<case>/catalog`. No real game files, credentials or game execution.

I compiled a separate observer from stdin against the launcher rlib (no copy of Block). It used `discover(DiscoveryRoots { adjacent_minecraft: Some(root), official_launcher: None })`, selected the exact `version_id`, read the initial snapshot, and called public `Catalog::register_existing` with Shared data at the source root. For negative cases I inspected `ChainError.reason` **and** `.version`, not formatted prose. A **second invocation** opened the catalog and read ownership, target, concrete source and count; it did not rediscover or register anything.

| Case / plan criterion | Discovery and deliberate change | Public registration | Separate-process reopen / `block.toml` |
|---|---|---|---|
| `reviewed` — R1-SNAPSHOT | Vanilla `1.20.1`, `{"id":"1.20.1","comment":"A"}`. Keep its receipt; change only `A` → `B` (29 bytes both times). | `Changed("1.20.1")` | 0 → 0; absent |
| `bare` — R1-SNAPSHOT | Same discovery and same edit; replace only `candidate.version_id` with `Some("1.20.1".into())`. | `MissingReview("1.20.1")` | 0 → 0; absent |
| `numeric` — R1-FORMAT / R1-CAUSE | `1.21.1` inherits `1.20.1`; parent has Fabric `KnotClient` main class, no build. Unedited offer: not importable, no loader, `UnsupportedFormat("1.20.1")`. | Same typed cause and parent; no Vanilla target | 0 → 0; absent |
| `custom` — R1-CAUSE | `my-install` in place of numeric child; same parent. Unedited offer: not importable, no loader, `UnsupportedFormat("1.20.1")`. | Same typed cause and parent, not `my-install` | 0 → 0; absent |
| `pinned` — positive control | Same numeric child and same parent main class; add parent library `net.fabricmc:fabric-loader:0.15.11`. Unedited offer: importable, Fabric `0.15.11`. Parent never registered. | Saved UUID `fa42d745-f99c-48fb-8014-d34bc7e0beea`. | 0 → **1**; same UUID, `Registered`, `Existing { version_id: "1.21.1" }`, `fabric-0.15.11`, `Pending`; both directories `/private/tmp/block-st_01a21e85.N1o9Kvsq/pinned/game`. Catalog SHA-256 `313e715cad8c532d58766043e0c429119f80ec6e0651bac576b5d32d8e4fd423`. |

Observer commands (each invocation exited 0; returned outcomes above, not exit codes, decide the gate):

```sh
rustc --edition 2024 --crate-name gate_observe -L dependency=target/debug/deps --extern block_launcher=target/debug/deps/libblock_launcher-733803e88281db30.rlib -o "$TMPDIR/observe" -  # observer on stdin; TMPDIR=$P
# mode/id = reviewed/1.20.1, bare/1.20.1, numeric/1.21.1, custom/my-install, pinned/1.21.1
find "$P/$mode/game" -type f -exec shasum -a 256 '{}' +
"$P/observe" "$P/$mode" "$id" "$mode"
"$P/observe" "$P/$mode" "$id" reopen
find "$P/$mode/game" -type f -exec shasum -a 256 '{}' +
```

The standalone source changed only as deliberately written: SHA-256 `f063af2633120f69d2f62d6f95402e21a8e2448a01a5791b7aed3cd9b663e927` → `66a5772ce3be59d5b13f498ceb878f7cc7ee8d0dba5184f360c09054c419e3ce`. All files in the three parent/child cases had identical before/after hashes: unresolved parent `1e2e3ba698d648d3451ce676af671ae7d36ccfd701530624b33ef50333118fb3`, pinned parent `73966c33f53bca264d13ddd7bd7fe9d75d0f247ef5cff286f4902032d4f5bba7`, numeric child `4a174adf79c617959d10571d25644a89f754a9dc5a64ddfb0d5267727ffec448`, custom child `58044790b9b4c49c934d62b44205d5ca3c8c8254deef0e6dbde28bdd254caa49`. The first two unresolved fixtures match the prior gate's file hashes.

## Reproduced locked core checks

All commands ran with `CARGO_NET_OFFLINE=true`, `TMPDIR=$P`, the existing Cargo target, and task-scoped `caffeinate -i`. All exited 0, no failures or ignored tests. Counts with filters show passed / filtered; repeats are not additional unique coverage.

| Exact command | Outcome |
|---|---|
| `cargo check --locked -p block-launcher --lib` | passed |
| `cargo test --locked -p block-launcher --test catalog_registration` | 15 / 0 |
| `cargo test --locked -p block-launcher --test catalog_registration -- --nocapture` | 15 / 0 |
| `cargo test --locked -p block-launcher --test catalog_fingerprint` | 2 / 0 |
| `cargo test --locked -p block-launcher --lib game_import` | 17 / 261 |
| `cargo test --locked -p block-launcher --lib resolver::existing` | 20 / 258 |
| `cargo test --locked -p block-launcher --lib modpack` | 78 / 200 |
| `cargo test --locked -p block-launcher --lib storage::tests` | 17 / 261 |
| `cargo test --locked -p block-launcher --test catalog_registration inheritance_registration -- --test-threads=1` | 4 / 11 |
| `cargo test --locked -p block-launcher --test catalog_registration review_identity -- --test-threads=1 --nocapture` | 4 / 11; includes deserialized review on **unchanged** disk returning `MissingReview` |

**Chain and source preservation.** The materialized empty catalog hash was `71b8c385ea2335f7f86f4ee65379a331b697b17059ab4271fb476479ac1dc2ff`. Removed parent, same-length replaced parent and added-after-review edge each left that file byte-identical and reopened empty. Unchanged chain reopened one Registered `Inherited`; catalog hash `8e46642721669b195a3d55f4b18e63ecf01639645cd8210b48ecbe8055a9ca12`. In all four cases every source file enumerated just before submission had the same digest afterwards: mod config `1c34218e4c6acf38b22b90bfce9493d1e6619653ff01cf55ad8d448e5c3f0e51`, Fabric child `5c0ade34f8c7227c47ac01dff385c0b93d869de697ca9acf1971142241f3df3b`, and parent at the applicable A/B digest above or absent. Config containing `extends` was left alone; `extends` in the version chain was rejected.

**Paths, limits and fingerprint.** Valid controls registered at 16 documents, exactly 8 MiB/document and exactly 32 MiB/chain. The 17th document returned `Depth("1.20.16")`, 8 MiB + 1 byte `DocumentSize("1.21.1")`, a fifth document beyond 32 MiB `ChainSize("1.20.4")`. Invalid JSON/object/field types, ID mismatch, non-string parent, parent traversal, self/two-node cycles and Unix directory alias all rejected; snapshot empty and no persisted catalog. Shared/Isolated selection, external isolated directory surviving deletion, canonical directory lock identity, and absent alternate root not materialized still have their original behavioral assertions. Existing fingerprint still changes on parent-content change and rejects post-registration cycle, traversal and oversize; managed fingerprint coverage unchanged. No regression observed in these checks.

## Artifacts, code review and evidence gaps

- Read row 1 `.omo/plans/add-game-native-parity.md:84–93`, `.omo/evidence/add-game-native-parity/task-1-gate.md` in full (SHA-256 `8583eaf00261ca47151c013f41d407a6add01b81ae202267e4883afb42c4868a`), `task-1-add-game-native-parity.txt` in full (`8b52cdce5849e5f87c0103e232894f4b84155b4f0034f5303c50da787c911079`), `wave1-baseline.txt` and `.omo/ulw-execute/ledger.jsonl:62–70`. Used the requested report path: `agentToolkit.status()` in Bun JS eval returned `ULW_LOOP_PLAN_MISSING`, `currentAttemptDir` undefined.
- Reviewed working files and tracked diff under `crates/block-launcher/`: `src/game_import.rs`, `src/game_import/{chain,classification,discovery,metadata}.rs`, `src/catalog/{registration,fingerprint}.rs`, `src/resolution/existing/manifests.rs`, `tests/{catalog_registration,catalog_fingerprint}.rs`, `tests/common/{mod,chain_boundaries,inheritance_registration,review_identity}.rs`; supporting read `src/catalog/storage.rs::transaction`. Checked actual new/untracked modules, not just `git diff`. Tracked scope `GIT_MASTER=1 git diff --binary HEAD -- <scoped paths>` SHA-256 `4ede2e3ae5a18d802c518583834aa308d4a0d713ef82b824b3430e8df7ad5acb`. All 14 source/test hashes rechecked OK. Independent build: `target/debug/deps/catalog_registration-e6665cdfd78e164f` SHA-256 `656b1b03ddde054149d8c4f68567192d115715081c640e8fafa049f767bf0366`; rlib `libblock_launcher-733803e88281db30.rlib` `62e0c796295bfe4c87a08d4662b28dfa594a3c8b1fb6de5d7a0ef3ead6c22699`; observer `9525f65f4f0e7d8439d2f21a89fac9b4e35cb65ab4292b91f1671709d55db697`. Did not substitute the executor's executable hash for this run's.
- Mechanism: discovery creates a receipt for the canonical root plus ordered IDs and SHA-256 of the bytes actually parsed. Deserialization cannot restore the document receipt. `Catalog::register_existing` propagates a discovered Invalid cause; a saving call re-reads and checks the receipt, loader and MC under the catalog transaction before insertion. An inherited numeric ID alone is not evidence of an explicit Vanilla override. `launch_identity` tracks the origin of its effective loader; a recognized compatible build can supply the version. Fingerprint and resolution consume the same bounded walk; the SHA-1 fingerprint update order and parent-to-child merge remain intact. The registration path performs no write to source or launch.
- **Direct skill pass:** consulted `remove-ai-slops`, `programming`, Rust and the testing/junk-class guides. Retain existing 5 path/persistence, 4 inheritance, 2 boundary, 4 review-identity and 2 fingerprint tests. Numeric and custom negatives share one fixture but catch different old behaviors (false save vs wrong cause). Pinned positive guards against blanket rejection. No deletion-only/change-certificate, implementation-mirroring, mock-echo, excessive or tautological *test* identified. One redundant `result.is_err()` after extracting its error in `inheritance_registration.rs` adds no evidence. The new positive regression asserts the saved loader but not the selected child source; the independent reopen supplies that missing observation. Shared parsing has four genuine consumers; no config crawler or test-only production seam. Maintenance notes, not blockers: double normalization of `data_directory()` in registration, and a deserialized `Reviewed` value representing missing evidence via an empty vector. Scoped `rustfmt --edition 2024 --check --config skip_children=true` and `GIT_MASTER=1 git diff --check` passed. `bun run <programming>/scripts/typescript/check-test-junk.ts` on the six listed test files found nothing. All 14 files 71–240 pure LOC; `classification.rs` (240), `catalog_registration.rs` (220), `metadata.rs` (211), `game_import.rs` (200) should not grow unrelated responsibilities.
- **Report coverage/gaps:** attempt 1's gate explicitly covered the skill perspectives, but predates `review_identity.rs` and the repair. No separate attempt-2 code-review report, notepad path or external QA matrix was supplied. The executor evidence does not explicitly cover every overfit/slop criterion; this review's direct pass and matrix above do. These are not product failures. No source mutation to recreate attempt 1; compared its recorded failures with new observations on the repaired bytes. No all-consumer, full-workspace, native UI, cross-platform or game-launch claim.

## Nine ultraqa classes and cleanup

| Class | Assessment |
|---|---|
| `malformed_input` | Tested: unresolved loader on two children vs recognized parent control; malformed chain, escape, cycle, aliases, exact/over limits above. |
| `prompt_injection` | N/A: metadata is data; no model or instruction interpreter here. Config with `extends` did not change the registration result. |
| `cancel_resume` | N/A to this synchronous catalog call. UI cancellation is a separate consumer test. |
| `stale_state` | Tested: reviewed/bare contrast on identical single-byte changes; parent loss/replacement and added edge; no instance after failure. |
| `dirty_worktree` | Read-only Git inspection; empty index before/after, same HEAD, prototype hash unchanged (`67f24b6f3dc2f7b56551a951201daed7b685c918c56aea6af0c50b91e8744c5e`). Concurrent installer/UI work is not reviewer work; no whole-tree immutability claim. |
| `hung_or_long_commands` | Core sequence completed through final serial result; exact acceptance rerun completed in 8.19s. No lingering task or timeout observed. |
| `flaky_tests` | Full registration passed independently with/without capture, both 15/15. Two 4-case groups passed again serially in fresh roots. Not a general stability claim. |
| `misleading_success_output` | Checked actual downcast causes, independent pre/post source hashes, physical catalog presence and separate-process reopened targets. Build/test success was not used as evidence of UI success. |
| `repeated_interruptions` | No persistent multi-stage/resumable operation in row 1. No kill/power-loss simulation or crash durability claim; reopen tests persistence only. |

Teardown: removed only `$P`; `test ! -e "$P" && test ! -L "$P"` passed. Prior worker/reviewer roots `/tmp/block-row1.fzgnOsA6`, `/tmp/block-row1b.kC14aKIn`, `/tmp/block-st_01a21e78.rcT5OXU8`, `/tmp/block-row1-gate.1fKJ0u83` also absent without touching them. After commands returned, `ps -p 78558,78878,83581 -o pid=,comm=` and `pgrep -x caffeinate` both returned no match (1). No copied source, additional checkout, Git stage/commit/push, UI edit or retained fixture. Only reviewer artifact retained in the checkout is this report. **Final AdversarialVerify: `confirmed` for the repaired core; leave row 1 open for consumer evidence.**
