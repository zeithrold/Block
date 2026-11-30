# Row 4 projection integration — ESCALATE before product edits

November 28, 2026, macOS ARM64. No candidate entry point, projection, writer, or new tests were shipped. The integration is **not ready for acceptance**. This receipt is the only checkout edit made by this task.

## Decision needed

Define the candidate regular-file rule **inside** the five accepted categories. `modpack/archive.rs::excluded_for` considers `.exe`, `.jar`, `.bat`, `.cmd`, `.ps1`, `.sh` only on direct regular leaves. `game_import/filtering.rs::Exclusion::Archive` handles sensitive names, not script languages. The ordinary archive tests explicitly identify JavaScript as script content and require it to survive ordinary Plain and Modrinth imports (`modpack/archive/tests.rs`, `plain_pack_requires_explicit_target_and_excludes_launcher_state` and `overlays_are_ordered_and_scripts_are_copied_without_server_overrides`). Excluding a top-level `kubejs` or `scripts` directory does not define the treatment of script leaves inside `config` or `saves`. Separating `.jar` from the legacy suffix list is necessary, but insufficient.

This matters **before** any copy: a private directory with only an implicit `config` ancestor and an unclassified regular leaf can count as mutable, block shared fallback, or contribute bytes to an explicitly bound private plan. Giving different answers in the observation pass and the inventory pass would also be incorrect. This finding is from control flow and existing benign tests, not a vulnerability reproduction.

**Question for the contract owner:** Is the promise a defined *filename/path* exclusion (specify the candidate-only script classes and what happens to unknown extensions), or are only recognized *data* types eligible, with an explicit `mods` JAR exception? For the latter, specify whether an unclassified leaf blocks the candidate rather than silently omitting possibly valuable game data. A larger suffix denylist cannot prove that arbitrary payloads are not scripts; a positive list silently chosen by the implementer would change which valid saves and configs can be imported. Neither the source-capacity contract nor the previous projection claim defines this distinction. Do not change ordinary Plain or standard overlays to resolve it.

## Planned edit sites, not applied

Under `crates/block-launcher/src/modpack/`:

- `plain.rs::marker_child` / `CONTENT_FILES`: share just the direct regular-game-file predicate; keep root recognition unchanged.
- `archive.rs::project_plain` / `excluded_for`: factor the legacy suffix decision without changing ordinary behavior; apply the settled category, kind, nested script and launcher-metadata rules only to a candidate record after rebasing.
- `archive/session.rs`, beside `inspect_routes_cancellable`: a separate read-only entry takes rows, index and archive from the same `Session::fresh`. Standard formats and nonconcrete Plain never supply candidate rows. Read the two exact profile members directly under the admitted root, bounded and cancellable with exact length; a read failure is not absence.
- New `batch/projection.rs`: bucket entries by exact root-relative `versions/<id>` and optional `.minecraft` component in one cancellable traversal. Track exact directory existence independently of retained output. Use the same projected records for mutability and inventory; do not credit nested `.minecraft` output to the outer source. Decode both slots, then call `source_association::associate` over all rows. Never implement a second source decision.
- Validate each unique rebased namespace with `PortablePaths::entry`. Inventory explicit index, original path, kind, size and destination; implicit directories have no source index. Enrich an existing implicit ancestor when its explicit record arrives. Exclude the synthetic root. Use `ItemOutput::check` for one source and `check_batch` on selected multiplicities; share one source inventory rather than cloning it per row.
- `candidates.rs::target` and its `enumerate` caller: keep row-3 behavior and apply vanilla-versus-needs-target evidence using the **chosen** inventory's regular `mods` files on this new route. `mod.rs`/archive exports expose only the read-only entry and result. Adjacent benign ZIP tests should compare exact destinations, provenance, totals and per-row reasons.

Wiring detail for the gate: the reviewed matcher returns `operation::GameSource`. That enum lives in `batch/operation.rs` alongside the dormant confirmation/header publisher. It is a direct type dependency, unlike `copy.rs` or `capacity.rs`. No writer call is needed. If the whole operation module must stay uncompiled, moving the shared enum to a read-only owner will require a separately authorized change to reviewed batch code; do not shadow the type. None of those modules were wired here.

## Executed controls and preservation

First check: all 22 distinct paths in `task-3-target-evidence-reviewed-manifest.sha256` matched, `GIT_MASTER=1 git rev-parse HEAD` returned `4b3b845fc7da39ed162ef666538d3b10784df395`, and `GIT_MASTER=1 git diff --cached --exit-code --quiet` exited zero. Repeated after testing. Manifest SHA-256 `2255ed2831dd452729e6223c9d0d5e497f766cb76a28077f45768d287f03d82a`; `Cargo.lock` SHA-256 `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1`.

**Exact reverse delta for reviewed source: empty (zero hunks).** The reconstruction is the identity on all 22 current byte strings. Compared them to the pre-task bytes held in memory and checked each digest against the manifest: 22/22 matched. No source copies on disk, alternate checkout, staging, or commits.

Ran `CARGO_NET_OFFLINE=true cargo test --locked --offline -p block-launcher --lib <name> -- --exact` on each of the following names, prefixed `modpack::archive::tests::`. Each ran **1 passed, 0 failed, 304 filtered out**:

| Test | Verified baseline |
|---|---|
| `plain_pack_requires_explicit_target_and_excludes_launcher_state` | Ordinary Plain preserves its script fixture and mod JAR and excludes the fixture's launcher state. |
| `overlays_are_ordered_and_scripts_are_copied_without_server_overrides` | Ordinary Modrinth overlay behavior. |
| `versions::standard_marker_preempts_a_plain_version_tree` | Standard marker still wins. |
| `versions::repacking_changes_identity_but_not_version_mapping` | Existing concrete row identities and rename behavior. |

These are **row-3 / ordinary controls**, not candidate end-to-end tests. No new explicit/implicit private or shared candidate projection, provenance, aggregate budget, or cancellation result is claimed. No full suite, network, GUI, user data, capacity probe or membership work. Task-owned `/usr/bin/caffeinate -i -t 3600` PID `85716` held `PreventUserIdleSystemSleep`; sent TERM only to that PID. `ps -p 85716` exited 1 with no row; `pmset -g assertions` had no assertion for that PID.
