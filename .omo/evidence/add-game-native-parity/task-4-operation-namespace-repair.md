# NS-ALIAS repair: first creation in unprovisioned default storage only

**Disposition (November 28, 2026): ready for independent re-review, not an acceptance of row 4.** The old procedure tried to prove containment for arbitrary existing directories using one canonical spelling. The full rejection receipt (`task-4-operation-namespace-gate.md`, SHA-256 `c9b794ad6a0b15261ec3416b26932422fbdae667aeb9e9353027076f75d239dd`) is the source evidence for that defect. Its host observation was not repeated.

## When can mkdir now happen?

1. The existing bounded exclusive storage lock is held; any entry at the migration journal name denies first creation. The real catalog read takes `catalog.lock` in the existing order. A nonempty snapshot denies without examining the members' filesystem paths.
2. The persisted `Locations` must have **neither** an explicit cache **nor** library path. This decision uses the decoded settings before normalization, so a custom spelling cannot normalize into permission. Ordinary storage validation still applies to the accepted defaults.
3. The default library entry (`instances`) and **every** protected default cache tree (`storage::CACHE_TREES`) must be absent under the same data root. The default cache uses the control root for its base; the protected data are its named trees. `symlink_metadata` must report `NotFound` for each: any entry, even an empty directory or dangling link, or any other error denies. These are fixed direct children with names distinct from `.block-operations-v1`, not arbitrary paths.
4. With the lease still held, the original nonrecursive, non-replacing mkdir creates only `.block-operations-v1`. There is no pre-existing directory adoption, marker read or write, returned path, or reopen.

**Separation argument:** there are no catalog game/resource selections; there is no custom path to adjudicate; and none of the fixed sibling library/cache entries exists to contain the destination or point elsewhere. Creating the one distinct child cannot create those siblings or place it in one of their trees. Another spelling for the root does not require enumerating its ancestors. The proof is for the current storage topology under the existing cooperating-writer lease, not for concurrent external filesystem changes, hostile filesystems, or future location selections. It uses neither device inequality nor a list of known alternate prefixes.

**Availability cost:** even perfectly disjoint existing games, custom roots, and already-created default trees now deny *this new API only*. The user need not remove, move or reconfigure anything to keep using ordinary games. No ordinary validator, writer, lock or relocation policy changed; there is no production caller. `same-file` returns to its pre-prototype Windows-only manifest scope. Supporting populated installations is **not implemented**. Neither durable ownership, writer, publication, capacity nor restart is claimed.

## Checks on the repaired bytes

macOS ARM64, existing checkout, private target and fixture `TMPDIR`, `CARGO_NET_OFFLINE=true`, `CARGO_PROFILE_TEST_DEBUG=0`. `cargo test --locked --offline -p block-launcher --lib storage::operation_namespace::tests:: -- --test-threads=1 --skip refuses_live_and_dangling_links --skip rejects_prospective_cache_library_and_game_locations`: **6 passed, 0 failed**.

- The unprovisioned default control created the literal `.block-operations-v1` empty, refused a repeat, and preserved `block.toml`.
- Separate benign unused custom library/cache settings and empty existing default `instances`/`objects` entries denied creation. A real member with separate ordinary resource/game paths also denied creation; settings, synthetic save and identity survived, and ordinary settings save still worked.
- The old-Library/restored-config test still reported busy, then succeeded after release. Existing file/empty directory/marker and malformed catalog/journal preservation controls also passed.

No failing provisioning scenario was constructed or executed. No alias fixture ran, mount was created, player folder was probed, or exploit test was developed. No mutation run against the rejected decision. No full workspace or other-host run. `cargo check --locked --offline -p block-launcher --lib` and `cargo clippy --locked --offline -p block-launcher --lib -- -D warnings` passed. Scoped rustfmt, Rust no-excuse and test-junk checks passed. Editor LSP diagnostics timed out; the compiler and Clippy completed. Skill counts: manifest 43, namespace owner 40, tests 194 pure lines.

## Preimages and cleanup

Reverse the repair **in memory** using `task-4-operation-namespace-repair-reverse.patch` (`83ec5bbadef397c8effe852b3a4ef47f12b30f8a0fdb6ba9455aba13253145a3`), then follow the unchanged implementation/gate lineage. Verified all 3 sections and 8 hunks, their context, offsets and lengths, and exact recovered contents:

| Path under `crates/block-launcher/` | Repaired SHA-256 | Rejected preimage SHA-256 |
|---|---|---|
| `Cargo.toml` | `603c0a21b50aa33b8abad30edcfe019150268e9547d2433816e866494c684049` | `90db7e32387985d87cf9d643c03049f6f682d3af7cb33b284f56b91a81d7d7ce` |
| `src/persistence/operation_namespace.rs` | `d86835917e72abaf9fbaf709e4c3b3f889197d1cb7dd5b8aeda69679f3a0d09e` | `a4bc54157796f9e03799acf62a5649171afd9429d9024a4db7f2acadd6e22136` |
| `src/persistence/operation_namespace/tests.rs` | `d08f0573e678097eabe72d603b3f311ace4b0caa773bf123c9b4528de42caf36` | `5fb093c846a6c5c2ed8dda8c644f68c29615724cf91dee0f425c19b8c11cf229` |

The three predecessor namespace receipts, `storage.rs`, and `Cargo.lock` matched their entry bytes. HEAD `4b3b845fc7da39ed162ef666538d3b10784df395`; unrelated tracked diff fingerprint `cb342d67111cc26077f0299101922c2bdde0ab64fe11ff6ad2c196246e5f061d`; staged diff empty. All Git reads prefixed `GIT_MASTER=1`. No Git writes, remotes, checkout or source copy.

Verified task-owned `/usr/bin/caffeinate -i -t 1800` PID 30024 held `PreventUserIdleSystemSleep`. Released only its session; `ps -p 30024` returned 1 with no row, and `pmset -g assertions` succeeded without that PID. Fixture TMPDIR was empty after tests. Removed `/private/tmp/block-namespace-repair-x3_9el9v` (build, logs and fixtures) and verified it absent.
