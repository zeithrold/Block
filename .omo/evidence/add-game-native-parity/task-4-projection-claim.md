# Row 4 candidate projection — ESCALATE before implementation

November 28, 2026 · **No projection delivered.** This receipt is the only checkout file added by this task. No `batch/projection.rs`, product edit or module wiring. Row 4 remains open.

## What `modpack::batch::projection` can actually call

Paths below are relative to `crates/block-launcher/src/`. The source-capacity and recovery contracts require one already-resolved, contained `batch::operation::GameSource` per candidate. The selected root is not a search hint: review, accounting and copy must use the same exact indexed entries, without merging shared and private trees.

- `modpack/archive.rs` exposes `Entry` and its index, exact path, kind flag and size to `modpack` descendants. `relative_path` rebases at a component boundary; `project_plain` returns `Projected { entry, destination }` after applying the ordinary Plain exclusions. Neither a new entry DTO nor access to archive internals is needed.
- `modpack/archive/paths.rs::PortablePaths::entry` is reachable through `archive::PortablePaths` and checks the rebased namespace, including implicit ancestors. Use `entry`, not overlay semantics. Its internal map is private; projection should own its destination inventory and explicit-entry provenance, not a second portable validator. Implicit directories have no archive index.
- `game_import.rs` reexports `ComponentKey`, `GameCategory` and `Exclusion` crate-privately. Category recognition and archive sensitive-name checks are usable. `modpack/plain.rs:27–31,169–183` has a *private* `CONTENT_FILES` list containing `options.txt`. Its broader root-marker predicate is not a candidate allowlist.
- `batch/budget.rs` can check per-item counts with `ItemOutput::check` and selection multiplicities with `check_batch`. Neither enumerates destinations. `batch/copy.rs::ProjectedFile` consumes an already-charged length and a reader; it cannot establish that the right source was chosen. `batch/operation.rs::GameSource` records a decision; it does not resolve it.

## Why this cannot be a disjoint Rust addition

`archive.rs:316–365`: `project_plain` calls `project_entry`, then private `excluded_for`. Its last rule considers only regular files directly at the root. It groups `.jar` with executables and script suffixes. The `.block-` prefix check there likewise considers the first component. `game_import/filtering.rs::Exclusion::Archive` covers sensitive names, not a nested script classifier. A top-level category allowlist alone cannot impose the required candidate rules inside a category. Calling the root rule on every leaf would change its meaning and reject ordinary mod JARs. Copying its name/suffix rules, or relaxing privacy in a test crate, would not meet the reuse requirement. This finding is from reading control flow, not an archive reproduction.

**Smallest proposed integration, not applied:**

1. In reviewed `modpack/archive.rs`, factor the existing suffix classification so ordinary Plain keeps its exact root-only behavior and JAR treatment. Provide a `pub(super)` candidate-entry projector returning `Option<Projected<'_>>` for one `Entry` and one resolved root. Build on `project_plain`; add the candidate-only category/type gate, nested script/executable exclusions and nested launcher-private component exclusion there, without a second suffix or sensitive-name list. Keep ordinary `projection`, `plain::game_root`, standard overlays and Registered imports on their current paths.
2. In reviewed `modpack/plain.rs`, expose a `pub(super)` regular-game-file predicate backed by `CONTENT_FILES`. Use it both in `marker_child`'s regular-file branch and in the candidate projector for a direct regular leaf. Do not expose the broader marker predicate or admit an `options.txt` directory or its descendants.
3. Re-review those two protected owners. No visibility change is needed in `archive/paths.rs` or `game_import/filtering.rs`. The new `batch/projection.rs` can then consume that projector, retain original entries, validate and inventory unique destinations, and submit exact checked totals to the approved budget. Production module declarations and a caller using that one plan for both review and copy are later integration, not an alternative to the two policy changes.

## Verification boundary

On macOS ARM64, compiled the actual launcher owners with `rustc --edition=2024 --test -C debuginfo=0`, using stdin to compose the real `lib.rs` and `modpack/mod.rs` with only `mod batch { mod budget; mod copy; mod operation; }` added. No copied source files on disk. `CARGO_NET_OFFLINE=true`; 27 cached rlibs matched the dependency fingerprints in `block-launcher-c9b76f06690073ff/test-lib-block_launcher.json` (SHA-256 `8cb7a2259d1cc8cc44ab2c8df22029a5557c9c43f58b69989090751e7ff4a28d`). `Cargo.lock` matched `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1`. One unused-function warning for unwired `Header::reopen`; not suppressed.

`modpack::batch::budget::tests::`: **4 passed, 0 failed, 311 filtered out**. These are baseline arithmetic tests on supplied counts, not proof of projection. No candidate fixture or copy test ran. Shared versus each private source, explicit/implicit and empty directories, empty output, excluded metadata, exact provenance, file bytes and aggregate counts derived from a real listing remain unverified. No parser, admission, archive fix, writer, catalog, network, GUI, user data or Git operation.

Before and after verification all 22 paths in `task-3-target-evidence-reviewed-manifest.sha256` matched. The manifest, `archive/paths.rs`, `game_import/filtering.rs`, `Cargo.lock` and all four existing `batch/*.rs` files also retained their initial hashes. Removed the private baseline executable and its directory `/private/tmp/row4-projection-aKkzYa`. Released only task-owned `caffeinate -i -t 1800` PID `81235`; `ps` returned 1/no row and `pmset -g assertions` had no entry for that PID.
