# Row 7 — ordinary ZIP import and recent versions · November 28, 2026

**Disposition: open.** By source inspection, the ordinary ZIP import does not call the recents writer. No ordinary ZIP import was executed in this attempt: neither catalog admission and Pending publication nor terminal success and unchanged recents were observed. The earlier independent gate's disk comparison was for existing-directory registration (`Engine::import_games`), not ZIP import.

## Where the offline proof stops

- The ordinary pack wizard calls `Engine::install_pack` (`crates/block-ui/src/games/modpack_import.rs:1351–1382`). For a new operation, the engine stages the selected archive and persists a member via `Library::create_pack`, then emits `PackCreated` and sends a catalog snapshot before calling `Library::install_pack`. It sends another snapshot and the request-correlated `PackFinished` after that call returns (`crates/block-ui/src/runtime/engine.rs:420–493`). The new pack attachment and target start Pending (`crates/block-launcher/src/catalog/creation.rs:184–211`). `PackCreated` is not terminal success.
- After reopening the descriptor and revalidating the archive, install sets the target Installing, prepares pack content, and resolves the managed target. Success persists both the target and pack attachment Ready; an error in prepare or target installation persists a Failed target instead and returns the error (`crates/block-launcher/src/library.rs:248–321`; `crates/block-launcher/src/catalog/storage.rs:166–192`). A missing selected CurseForge file would intentionally fail before target resolution; it would not prove completed installation. A pre-cancelled request fails before new pack admission (`library.rs:182–187`).
- Even a vanilla ZIP with only local contents reaches the same `RecipeSource::Mojang` resolution (`library.rs:423–441`). The engine creates the real `Library` using persisted `DownloadOptions` (`engine.rs:1539–1559`); `Library::with_options` constructs its store with `offline = false` (`library.rs:72–88`). `DownloadOptions` has no offline selector (`crates/block-download/src/lib.rs:60–81`). The Mojang parser reads the index at its fixed official URL (`crates/block-launcher/src/resolution/resolver.rs:26,41–74`). `Store::metadata_policy` uses the disk cache only in offline mode; the online branch sends the request even with a populated metadata cache (`crates/block-download/src/lib.rs:490–542`). Cargo offline mode does not change that application behavior.
- The benign UI `write_plain_pack` fixture is a plain ZIP containing a synthetic `options.txt`. It provides an archive, not runtime metadata (`crates/block-ui/src/runtime/test_support.rs:27–43`). The adjacent plain-ZIP UI test injects completion events (`modpack_import.rs:4936–4988`); the adjacent test that actually invokes the engine starts pre-cancelled and tests stale-event routing, using `.mrpack` (`modpack_import.rs:4990–5034`). The reusable engine harness has an isolated root and real message receiver, but does not override the store (`engine.rs:3034–3057`).
- Core has a genuine offline CurseForge ZIP success fixture and a verified-cache Modrinth success fixture (`crates/block-launcher/src/library/pack_tests.rs:1368–1469`). Both explicitly replace the library's private `store` **and** `executor` in the launcher unit test via `use_offline_manifest`, which seeds synthetic metadata and verified objects (`pack_tests.rs:1028–1066`). That helper is not reachable through the ordinary engine constructor. The plain-archive launch fixture is also not an ordinary engine install: it prepares local content separately and seeds a local manifest (`pack_tests.rs:1482–1586`). None of these core fixtures exercises the UI-owned recent-versions preference. The ordinary game-create branch, by contrast, calls `Preferences::record_created_version` only after `library.install(...).await?` (`engine.rs:828–844`; `crates/block-ui/src/settings/appearance.rs:60–68`).

No approved offline fixture reaches `PackFinished { result: Ok(()) }` through the ordinary engine without changing a shared construction contract. I stopped before source or test edits. No changes to app behavior, endpoint/policy substitution, Pending-only run, simulated terminal message, or unrelated verification were used as substitutes.

## Safe follow-up

If a shared dependency seam is separately approved, let the integration harness supply the existing offline store/executor fixture to the ordinary pack operation while retaining the current production constructor and operation behavior. Reuse the benign plain ZIP and run one exact `block-ui --lib` regression. Use a disposable home/data/cache/library, seed and reload an ordered nonempty recents list (for example `["1.21.4", "1.20.6", "1.19.4"]`, importing `1.20.1`), and drain real messages with a deadline until the matching `PackFinished(Ok(()))`. Require the matching `PackCreated` first; reopen the catalog to check the expected operation ID, version, and Ready target and attachment; reload preferences and assert exact list equality in order. No Ready state or terminal event should be inserted by the harness. A separately authorized Pending-only test would establish only admission and unchanged recents at that earlier boundary.

## Commands, reviewed bytes, and cleanup

Existing macOS arm64 checkout, `main`, HEAD `4b3b845fc7da39ed162ef666538d3b10784df395`. Read-only searches and file reads inspected the paths below and the Row 7 dispatch entry in `.omo/ulw-execute/ledger.jsonl`. Git invocations (with `<paths>` the 12 entries below, in order):

```sh
GIT_MASTER=1 GIT_OPTIONAL_LOCKS=0 git rev-parse HEAD
GIT_MASTER=1 GIT_OPTIONAL_LOCKS=0 git branch --show-current
GIT_MASTER=1 GIT_OPTIONAL_LOCKS=0 git status --short -- <paths>
GIT_MASTER=1 GIT_OPTIONAL_LOCKS=0 git diff --no-ext-diff --binary HEAD -- <paths>
/usr/bin/caffeinate -i -t 30
```

Python `hashlib.sha256` computed these file hashes and the raw scoped diff hash `9c6bb41a69d1bdae1a33556dd27722608f2a3312469e367af85349ab24f41ff5`. HEAD, scoped diff, and these inputs matched at the final read-only check. The gate note was untracked and thus covered by its file hash, not by the diff hash.

```text
dd6bcf1f84f962a2d5cf23d8b01318d614367598f9daab8f88cb6099793f6b93  .omo/plans/add-game-native-parity.md
9102f2ca8e0d17b9cf0dc80b807af3e3d2017222fcfc2221a2a85235b9d50c6d  .omo/evidence/add-game-native-parity/task-7-gate-attempt-2.md
d52a50d2c9461cefb1f21a3dd55321c758fb73233a866ab4da9548dc65c8f3af  crates/block-ui/src/runtime/engine.rs
86555ffb2415a1023be6fcb4eded22622d7cfe50623c31ddbbdbeb184bc28109  crates/block-ui/src/games/modpack_import.rs
8952a158270ab17e78133b02f10ae88bdcd06458a879d465a42eddb2c6fc8a37  crates/block-ui/src/runtime/test_support.rs
d048bf27bd178fe33997213554cb017512ad5b8dc871d1d07dc3dd4f4a820bc8  crates/block-ui/src/settings/appearance.rs
c51c8797acaa40ee8f1a763d895ac52f538f5cbde27c5464bcd185412624a02b  crates/block-launcher/src/library.rs
6d53b96dc007b9ed5692cf75517391ab435389a59198b5aec0158178e260c593  crates/block-launcher/src/library/pack_tests.rs
ed322deee4d0567aa61467c01eecb501d470fff1139ae8c86969ed17b51fb64f  crates/block-launcher/src/resolution/resolver.rs
4cb5bfe6e9a3fd1e92830a2cc75acb3602a309844c5940c4e48ce6cc8b960f57  crates/block-download/src/lib.rs
aa245676ef1f280e60a484b2fa428f3bcb053cf325ea4a77b6bab6db53db3b80  crates/block-launcher/src/catalog/creation.rs
a3e82c3901fca6d2dacf9115b578788cbf1a2f86e9a4c91e915befbd16dbd1f1  crates/block-launcher/src/catalog/storage.rs
```

The task-owned inhibitor for the final snapshot check was PID `53793`, terminated and reaped (`-15`, no stderr). No background build/import was started, so no terminal test or pack event was awaited or received. No disposable home/cache/library was created and no archive, descriptor, catalog or preferences were written or reopened by an import. No Cargo/test/formatter command, native QA, network, Git write, separate checkout, or access to player data or credentials. This note is the only authored file.
