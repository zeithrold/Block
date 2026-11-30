# Row 3 implementation — local, unstaged; independent gate pending

**Result:** `block_launcher::modpack::inspect_routes(&path)` returns ordinary pack review, a single concrete version with its review, or multiple concrete versions with shared archive facts. An invalid version remains visible with `ChainError { version, reason }`; invalid archives return an error. The four-document test returns three ready rows and one missing-parent row. A parent need not be selected, registered or downloaded.

**Deliberate handoff limit:** even a ready concrete version is **not** a fresh schema-1 creation request. `inspect` and `inspect_with_review` can represent one valid version; exact-byte revalidated `extract_overrides` can copy its existing permitted projection. `inspect_for_creation`, `Library::inspect_pack(None)` and the descriptor writer refuse to hand the version to the existing single-instance writer. Multi-row or blocked results cannot be converted to a manual `PackInspection`. This is the review-only intermediate state in `task-3-contract.md`, not the row-4 writer or the row-11 page. No descriptor schema, catalog schema or operation manifest was added.

## Admission and bounds

Standard marker and `.mrpack` gates run before Plain detection. The existing raw path/kind/duplicate registry, usable-root selection, exclusions, destination validation and overlay accounting remain in the path. No-tree Plain retains manual configuration. Schema-1 reopen uses only the existing descriptor-authorized Plain root, declarations, saved target and staged overlays; no digest claim is made for historical descriptors.

One regular file is opened per attempt. A live format/root probe determines whether the candidate-only budget applies. For a concrete tree the same handle is rewound and its compressed bytes captured in memory. The **snapshot**, not the probe, is hashed, indexed, validated, enumerated, reviewed and, when applicable, used for copying. A changed probe classification does not become an ordinary offer. Keys contain the full raw SHA-256, exact validated root (`""` at ZIP root), and root-relative document path. Rename preserves keys for compatible offers. Reordering changes byte identity but not the sorted path-to-target/reason mapping. This does not establish authorship or freeze an external writer: the key describes the immutable bytes actually parsed.

| Scope | Inclusive limit and behavior |
|---|---|
| Ordinary, historical or candidate archive | Existing 100,000 raw entries, portable names/kinds and overlay budget remain; no new compressed snapshot ceiling on standard/no-tree/historical inspection. |
| Concrete compressed input | 256 MiB, matching the existing total overlay hashing budget in magnitude but charging **raw ZIP bytes** separately. Check length before reading and actual bytes with a bounded read. Exceeding it rejects the entire inventory: `Plain version archive exceeds 256 MiB`. |
| Candidates | 256 (16 × the existing 16-document depth). Reject the entire inventory rather than return a prefix: `Plain candidate count exceeds 256`. |
| Distinct metadata | At most 32 MiB of document payload admitted for parsing across the whole inventory, one chain-budget worth. Over 8 MiB in an individual document is a blocked `DocumentSize` row without inflation. Other entries are charged before reading, read to declared size plus one, checked against actual size, and parsed once. Aggregate exhaustion: `Plain distinct version metadata exceeds 32 MiB`. This bounds input bytes, **not** a claim of 32 MiB allocator RSS for parsed JSON. |
| Each chain / cumulative work | Shared child-first walk: 16 documents, 8 MiB/document, 32 MiB/chain, unique safe concrete IDs, exact document ID/types and standard `inheritsFrom`. At most 256 × 16 document visits plus terminal failures. Reused valid metadata is charged by logical bytes visited; above 256 MiB (8 chain budgets) no candidate inventory is returned. A row never authorizes an unvalidated parent. |

Directory I/O retains canonical/no-alias and same-file checks, original SHA-1 and SHA-256 witnesses. ZIP lookup stays in its own root and reads by validated entry index. Target resolution shares the directory chain target calculation, with Plain's additional effective entry-point and exact loader build gates. Permitted mod payload does not prove Vanilla; omitted mod files and empty mod directories do not invalidate genuine Vanilla evidence.

Fresh worker inspection no longer constructs a `Library`. Creation admits the actual source and selection **before** creating the parent, operation lock or stage, including on reuse of an operation UUID; stage consumes the admitted input. Existing install looks up the atomically published catalog and rechecks the stored descriptor/source before creating `resources.lock` or persisting `Installing`/`Failed`. Post-admission download and install failures retain the installation’s ordinary retry behavior. No setup storage, new picker/drop path, page or button was added.

## Checkout and exact source scope

Existing Darwin ARM64 checkout, `main` at `4b3b845fc7da39ed162ef666538d3b10784df395`, ahead three against the local tracking ref. Initial `GIT_MASTER=1 git status --short --branch` and `GIT_MASTER=1 git diff --cached --stat` showed mixed pre-existing work and an empty index. Initial entire tracked working diff SHA-256 (`GIT_MASTER=1 git diff --binary | shasum -a 256`): `bdf080c7e5a4db38c783a0040dd71fcf3648a78cdd7da99a739f90b83ac70db8`. No staging, Git write, new checkout, dependency, remote or desktop work.

The ordered source list below is also the scope for `rustfmt --edition 2024 --config skip_children=true --check`. SHA-256 of the concatenated `hex SHA-256`, two spaces, checkout-relative path and newline for each complete file in order: `bf25a25b74a63bf0b833ace56817155d05417de841fbf1070c7304c96350331d`. This includes pre-existing changes in the UI worker; **do not stage that file wholesale**. Removing only the fresh inspection hunk in memory produced exactly the pre-edit worker bytes (both SHA-256 `24c8d30bd062c51550d352211752a793e053f48ccfbda0a5f75dfd9aa6990f57`).

```
crates/block-launcher/src/catalog/storage.rs
crates/block-launcher/src/game_import.rs
crates/block-launcher/src/game_import/chain.rs
crates/block-launcher/src/game_import/metadata.rs
crates/block-launcher/src/library.rs
crates/block-launcher/src/library/pack_tests.rs
crates/block-launcher/src/modpack/archive.rs
crates/block-launcher/src/modpack/archive/overlay_review.rs
crates/block-launcher/src/modpack/archive/session.rs
crates/block-launcher/src/modpack/archive/tests.rs
crates/block-launcher/src/modpack/archive/tests/versions.rs
crates/block-launcher/src/modpack/candidates.rs
crates/block-launcher/src/modpack/curseforge.rs
crates/block-launcher/src/modpack/descriptor.rs
crates/block-launcher/src/modpack/mod.rs
crates/block-launcher/src/modpack/mrpack.rs
crates/block-launcher/src/modpack/plain.rs
crates/block-launcher/src/modpack/prism.rs
crates/block-ui/src/runtime/engine.rs
```

New files: `archive/session.rs`, `archive/tests/versions.rs`, `modpack/candidates.rs` (under launcher `src/modpack`, `src/modpack`, `src`, respectively). The standard format constructors only initialize the private transient candidate binding to `None`. The plan, AGENTS, existing evidence, row-7 installer work, row-8 pages/navigation and untracked prototype were not edited by this implementation.

## Verification

Rust/Cargo 1.99.0, Darwin ARM64, existing checkout. Observed terminal results:

| Command | Result |
|---|---|
| Before change: `cargo test --locked --offline -p block-launcher --lib modpack` | 85 passed |
| `cargo test --locked --offline -p block-launcher --lib` | 298 passed |
| `cargo test --locked --offline -p block-launcher --test catalog_registration --test catalog_fingerprint` | 15 registration and 2 fingerprint passed |
| After the last test-only cleanup: `cargo test --locked --offline -p block-launcher --lib library::pack_tests` | 19 passed, including actual public create/install and historical direct install |
| Same command with filters `modpack::archive::tests::versions` and `modpack::plain` | 5 and 12 passed, respectively (overlapping previous total) |
| `cargo clippy --locked --offline -p block-launcher --lib --tests -- -D warnings`; `cargo check --locked --offline -p block-ui --lib` | Both passed |
| Scoped rustfmt; `GIT_MASTER=1 git diff --check` on the source scope; installed `check-test-junk.ts` on the changed test owners | Passed; detector reported no findings |

The new public test compares full digests against independently hashed file bytes and checks both same-pin child paths; the reordered archive is not expected to reuse the old key. Additional inert tests cover rename, malformed/mismatched/cyclic/missing-parent singleton, marker precedence, stale equal-length metadata at copy, 256 vs 257 rows and chain depth 16 vs 17. Direct creation/retry/install rejection checks catalog and descriptor bytes, no extra operation or resources lock, and no new UUID directory. The original permitted-mod controls still exercise extraction of the actual overlay bytes; they now verify that a detected version cannot enter schema 1, while the paired no-tree manual pack still publishes and reopens.

An intermediate run found the old manual-target archive test included a **concrete malformed** profile (`{}`); it now tests incidental non-profile JSON for the no-tree case, while a separate concrete malformed row must block. Intermediate Clippy failures on `unwrap_err` and test complexity were fixed without suppressions. Some editor LSP requests timed out; actual Rust compilation and scoped Clippy completed. New production owners are under 200 pure lines. Established Library, pack/format parsers, test owners and the mixed UI engine remain oversized; no unrelated repartition or format sweep was performed.

**Limits:** no independent gate, maximum-memory stress run, concurrent file mutation experiment, workspace-wide `just check`, native UI, remote platform, launch or release verification. No new unsafe fixtures. Row 4 still owns any durable candidate-aware writer and row 11 owns selection/navigation.

**Teardown:** the task-owned `/usr/bin/caffeinate -i -t 7200` (PID 40831) held `PreventUserIdleSystemSleep`. Terminated only its session; `ps -p 40831` and `pmset -g assertions` showed no remaining task process/assertion. Final HEAD `4b3b845f`; index empty.
