# Row 2 re-entry — escalated before implementation

Read the full re-entry contract, both cited gate receipts, plan row 2, applicable `AGENTS.md`, and traced the Plain root, descriptor comparison, and public Library handoff. No production or test hunks were applied.

## Unsettled compatibility rule

The contract requires both permitted-only fresh Plain root evidence and unchanged reopen of verifiable schema-1 declarations. It also leaves `library.rs` and later recovery out of scope. `plain::game_root` previously let an omitted descendant supply a root marker; `Library::inspect_pack` calls fresh `modpack::inspect(source)` **before** loading the descriptor. A compatibility exception there cannot currently be confined to an existing instance.

On Darwin ARM64, a stored synthetic `legacy.zip` contained only `mods/.git/HEAD` (inert bookkeeping text) and `readme.txt` (five inert bytes). The only recognized root evidence came from the omitted record; the descriptor and staged output contained only `readme.txt`. With a manually selected Vanilla `1.20.1` target, public `Library::create_pack` succeeded, and a fresh `Library::inspect_pack` reopened it with the same target and byte-identical descriptor. The descriptor had schema 1, exact root `""`, no file or missing-file declarations, and one content declaration `{path:"readme.txt",size:5,directory:false}`. The positive fresh-offer control used `options.txt` in place of the omitted marker and inspected successfully.

Under the requested fresh rule, the first archive has no supported root, so the unchanged Library would reject it before consulting its valid descriptor. This is a contract consequence, not a claimed result from an unbuilt implementation. The existing legacy success was exercised against both locally retained artifacts:

- `target/debug/libblock_launcher.rlib`, SHA-256 `5c838949297072b335205c0887900fa9699d5e7318ea030131cb1485a37f61bc` (rejected-build receipt artifact).
- `target/debug/deps/libblock_launcher-4380a0b0fe9ae223.rlib`, SHA-256 `888ed4ee8042a585cd34e63a5dc8fb5b01edbe8f21af1929dfb1fffd6c940dbe` (older artifact cited in the receipt).

Each `rustc --edition=2024 -L dependency=target/debug/deps --extern block_launcher=<artifact> -o <fixture>/observer -` exited 0; each `<fixture>/observer <fixture>` exited 0. The observer was compiled from stdin with rustc 1.99.0 and used a disposable explicitly located Library. No product source was copied. No new production red/green, Cargo suites, formatting or lint were run.

**Decision:** either define older descriptors whose roots lack permitted evidence as outside the compatibility promise, or authorize a narrowly scoped descriptor-aware reopen for already accepted sources after independently validating their exact root and permitted declarations. Recommend the latter if schema-1 compatibility is meant to include this fixture; do not give fresh offers an omitted-root fallback.

## Scope and cleanup

Initial and final `GIT_MASTER=1 git --no-optional-locks status --porcelain=v1 --untracked-files=all -- <19 saved-patch paths, shared filtering path>` exited 0 with no output. Final `GIT_MASTER=1 git --no-optional-locks diff --cached --stat` exited 0 with no output; `GIT_MASTER=1 git rev-parse HEAD` returned `97f62126e1513c2399c0ab9224a63db456d20f25`. Pre-existing checkout changes were left alone. No protected files, rows 7/8, UI, recovery scope, Git state, credentials, or user data were changed.

Both disposable fixture trees and the temporary debug journal were removed and absence verified. Bounded task-owned `/usr/bin/caffeinate -i -t 1800` PID 30498 was terminated and reaped (`wait` reported `-15`); `ps -p 30498 -o pid=,comm=` returned exit 1 with no output. No permanent power setting changed. This evidence note is the only durable task write; it is not a DoneClaim.
