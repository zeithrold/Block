# Row 7 — ordinary ZIP admission and recent versions · November 28, 2026

**PASS for admission and the expected failure only.** The ordinary ZIP worker saved the pack, then stopped with the expected missing-file error. Its saved pack attachment remained Pending, its target was Failed, and the disk-reloaded recent versions were unchanged. There was no terminal installation success, Ready state, native QA, or Row 7 closure. The earlier `task-7-pack-import-recents-claim.md` advisory is unchanged.

## Boundary exercised

The adjacent regression `crates/block-ui/src/runtime/engine_pack_tests.rs` writes a benign synthetic CurseForge ZIP, modeled on `crates/block-launcher/src/library/pack_tests.rs:234–268`. It contains exactly `manifest.json` and `overrides/config/example.toml` (`value`). The manifest declares vanilla `1.20.1` and one required, ID-only file (`projectID: 101`, `fileID: 202`); no URL, credentials, or executable content.

The test calls `inspect_for_creation`, seeds disposable preferences, subscribes through the existing `fixture_engine` receiver, and calls the real `Engine::install_pack`. It neither fabricates messages nor writes catalog state. Before execution, source inspection established the no-network path:

- CurseForge inspection parses IDs into missing declarations (`modpack/curseforge.rs:61–101,151–173`). Required IDs are always selected, even for a default `PackSelection` (`modpack/mod.rs:238–244`; `modpack/descriptor.rs:121–130`). No artifact download is present in this fixture.
- `Library::create_pack` reopens and stages the local archive, then commits the catalog member (`library.rs:173–240`; `modpack/descriptor.rs:292–315`). The engine emits `PackCreated` only after that commit and calls `Library::install_pack` (`engine.rs:420–493`).
- Installation reloads the descriptor, reinspects the local source, and persists the target as Installing. `has_missing_selected()` rejects this fixture before `prepare` or managed-version resolution. The error branch persists Failed, leaving the attachment Pending (`library.rs:248–321`; `modpack/descriptor.rs:208–210`). Installing is inferred from that production path, not separately observed as an intermediate disk snapshot.
- As defense in depth only, preferences in the isolated data root set an explicit HTTP proxy at `127.0.0.1:0` with zero retries; no listener or network probe was started. The explicit proxy suppresses system proxy discovery (`crates/block-download/src/lib.rs:352–359`). No defaults or trust policy changed.

## Terminal and disk observations

| Assertion | Result |
|---|---|
| Real events within the five-second deadline | Exactly one matching `PackCreated`, with the requested instance ID and `Curse Pack`; then matching `PackFinished(Err("pack files cannot be verified from their CurseForge IDs"))`. |
| Reopened catalog | Exactly one member under the requested ID, `Curse Pack`, Minecraft `1.20.1`; pack attachment Pending, target Failed with the expected error. |
| Published staged material | `.block-pack/overrides/config/example.toml` had exact bytes `value`; `.block-pack/pack.json` recorded exactly `(101, 202)` required and selected. |
| Reopened preferences before and after the operation | Exactly `["1.21.4", "1.20.6", "1.19.4"]`, in order. The ZIP's `1.20.1` was not in the seed list. |

## Commands, provenance, and cleanup

macOS ARM64, existing checkout, `main` at `4b3b845fc7da39ed162ef666538d3b10784df395`. The subscribed PTY runner executed:

```sh
CARGO_NET_OFFLINE=true cargo test --locked -p block-ui --lib \
  engine::pack_tests::ordinary_zip_admission_preserves_recents_when_required_file_is_unavailable \
  -- --exact
```

The runner set `HOME` and `TMPDIR` to separate subdirectories of `/tmp/block-r7zip-_n75fdea` with the existing Cargo/Rustup caches, and bounded Cargo to 225 seconds. `tempfile::tempdir()` kept the source, application data/cache, and managed library inside that disposable tree. **Exit 0; 1 passed, 0 failed, 0 ignored, 640 filtered out; test 0.06s; build 12.64s.**

| Scope | SHA-256 |
|---|---|
| Existing `engine.rs` before test-only wiring | `d52a50d2c9461cefb1f21a3dd55321c758fb73233a866ab4da9548dc65c8f3af` |
| `crates/block-ui/src/runtime/engine.rs` with test-only module declaration | `f7cdbbf6cf3680552b1fbd2a5de71121a671f6142b47efce7d00427e1363a1a5` |
| `crates/block-ui/src/runtime/engine_pack_tests.rs` | `da80288b375812e2a21118743ea65a7bf9ccab82d5eb48e04c2ee07cd88f1a79` |
| Embedded ZIP (416 bytes, independently decoded and inspected) | `ee6c121e76f6f327d49b44446d1dcec496496b1e7d8d8d9618b3e414d47afa08` |
| Tested `target/debug/deps/block_ui-1fe09623da226e98` | `138765eed7e9f4b982bfe2336b670c7b85fb00d3fab2505e46e3f3cc642e8a53` |
| Original advisory receipt | `63effb48af11877e406c1e4b754202f2339ea467ba195c61c796e996b2b2e1dd` |

Read-only verification used `GIT_MASTER=1 GIT_OPTIONAL_LOCKS=0` with `git rev-parse HEAD`, `git status --short -- <scoped paths>`, `git diff --check HEAD -- crates/block-ui/src/runtime/engine.rs` (clean), and `git diff --no-ext-diff --binary HEAD -- crates/block-ui/src/runtime/engine.rs` (diff SHA-256 `d6c611c815592287e0424889709ddaa6006280c708392bd7450ea0a9b8e00b26`). In-memory byte comparison confirmed the pre-existing mixed engine hunks remained identical after subtracting only the new test module declaration. The oversized existing engine was not refactored; the new test module contains 118 pure lines.

The runner terminated and reaped its task-owned `/usr/bin/caffeinate -i -t 240` (PID `54144`, `-15`). The subscribed run reported `ROW7_CLEANUP root_absent=True`; an independent path check confirmed absence, and `/bin/ps -p 54144 -o pid=,comm=` found no process. The shared build cache was retained. No Git writes, separate checkout, production mutation, broad formatter, native QA, remote calls, permission changes, or real player data/credentials. Automatic LSP diagnostics timed out; the exact Cargo test compiled and ran the changed test. Broader lint, mutation testing, and workspace verification were not run.
