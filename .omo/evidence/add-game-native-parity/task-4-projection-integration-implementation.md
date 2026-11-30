# Row 4: candidate projection implementation — independent gate input

November 28, 2026, macOS ARM64. **Projection implemented and exercised via Cargo; not a production session integration or row acceptance.** The product decision is in the current plan: preserve unrecognized config/save leaves, exclude identified scripts and executables. Retention is not a safety or integrity attestation. Original escalation receipt retained, SHA-256 `b4b7cbf3829c7f9909dd984e3377f270f1ba6ed066f0f5cfcca12fef741be1ca`.

## What changed

In `archive.rs`, the existing root-only Ordinary Plain test is factored, not broadened: JAR remains root-excluded there, JavaScript is not newly excluded there. `plain.rs::direct_game_file` shares the old direct regular-file rule, not the broader root marker. `batch/projection.rs::candidate_entry` first uses `project_plain` at the exact source; accepts only a direct game file or a category directory/descendant, retaining original spelling. Existing sensitive-name exclusions apply; nested launcher-private components and regular `.exe`, `.bat`, `.cmd`, `.ps1`, `.sh`, `.js` leaves are excluded. A regular mod JAR survives. No content sniffing or file writes.

`Projection::scan` consumes complete admitted rows/index. After one component-boundary rebase and private-ID lookup per entry, an exact version or `.minecraft` subtree records directory existence (including indexed descendants), validates retained destinations with `PortablePaths::entry`, and constructs its inventory. The two private trees stay disjoint. The synthetic root is not inserted. Implicit ancestors have no index; a later explicit directory upgrades the same destination and preserves provenance. Every explicit leaf retains its original validated entry; only regular lengths are charged. The very same inventory establishes `Mutable`, `has_mods` and exact output. Excluded leaves do not create implicit destination parents.

`associate` calls the reviewed matcher once with complete observations and the decoder result. Shared rows borrow one inventory. Item checks use `ItemOutput::check`; selected distinct keys cost one already-checked item each via `check_batch`; no destination rescan or rows × entries allocation. Work is one pass over at most 100,000 raw records, with cancellation between entries, path-component processing and ordered-map operations. The matcher retains its pre-existing 256-row, two × 256-record bounds. Capacity, streamed length/integrity, copy and publication remain out of scope.

## Tests actually run

`CARGO_NET_OFFLINE=true cargo test --locked --offline -p block-launcher --lib …`, rustc/Cargo 1.99.0 in the existing checkout:

- `candidate_projection_uses_admitted_game_data`: **1/1**. `Session::fresh` admits a harmless six-row ZIP, with vanilla Minecraft 1.20.1 and five inherited children. The fixture passes real archive entries and digest-bound rows, but **supplies the decoder its fixture bytes separately**. It does not claim that the runtime has read the two profile slots. Private A retains `config/garden.weave` and `mods/flower.jar` (7 B / 5 destinations), including late explicit `config` and empty `resourcepacks`. Private B selects implicit `.minecraft` (5 B / 3); E selects explicit empty `.minecraft` (0/0). C's only local leaf is an excluded script: shared fallback. D's unassociated unknown config blocks fallback. Two shared copies contribute 18 B / 8; selected A+B+E+two shared total **30 B / 16**. Exact source indices, relative destinations, full archive paths, kind and size checked. Pre-cancelled scan returns no partial inventory.
- `modpack::batch::`: **14 passed** on final build, including compact input checking one-byte item excess and three shared 2 GiB plans returning a measured 6 GiB batch (no large payload). Decoder, repaired association and budget tests ran unchanged. Operation's existing test compiles because its enum `GameSource` is required; no operation call on projection path. No copy/capacity module wiring.
- `modpack::archive -- --skip rejects_escape_case_conflicts_and_file_directory_conflicts --skip duplicate_zip_entries_are_rejected --skip rejects_archive_symlinks_and_replaced_manifest`: **28 passed**, including benign ordinary Plain, Prism, standard markers and Modrinth override behavior. This run preceded the compact over-budget test addition; no production source changed afterward. No new adversarial archive or exploit reproduction. Scoped `rustfmt --edition 2024 --config skip_children=true --check` passed, test-junk scan reported no findings. Editor LSP timed out; the Cargo test compiler completed, with one existing unused `Header::reopen` warning. No workspace-wide, GUI, remote, or other-platform claim.

## Reversible gate inputs

Verified the original 22 path hashes, expected HEAD `4b3b845fc7da39ed162ef666538d3b10784df395`, empty index **before source edits**. After testing, read `task-4-projection-integration-reverse.patch` (SHA-256 `f24fb0aaf0253e7cda6c0ecc8dbffde9101e0b24ca98df7953e3fd06d09efea2`), applied its hunks **in memory** against the following current bytes, checking context and old/new line counts. Reconstructed all four reviewed originals; the remaining 18 were direct matches. **22/22 matched** `task-3-target-evidence-reviewed-manifest.sha256` (`2255ed2831dd452729e6223c9d0d5e497f766cb76a28077f45768d287f03d82a`). Do not apply the reverse patch to the checkout. All seven pre-existing batch source hashes, original escalation, manifest and lockfile remained unchanged. No staging/commit, source copies or additional checkout. `GIT_MASTER=1 git rev-parse HEAD` and `GIT_MASTER=1 git diff --cached --exit-code --quiet` repeated successfully.

| Path under `crates/block-launcher/src/modpack/` | Current SHA-256 |
|---|---|
| `archive.rs` | `0516fa1790072f6a995b75f605fe77f770060377197a6ab890e13e9c486a8b71` |
| `archive/session.rs` | `2e4fe524daa48646039eb6df9ef0682f45c8c840b64bfc73deb7820250d5966c` |
| `mod.rs` | `8c33ce534a0ea66d3eeccfa4f8d891f3d9b4944d60e64b2af978b9408f18b25c` |
| `plain.rs` | `2a9ab2f77ae42936035bbc42533739817f6d3794ef90609943016845e3c4d826` |
| `batch.rs` | `b0d329fc1b4d33b198f59b4efe0133e3c8e2387bed01f15e0827e96f81703dd0` |
| `batch/projection.rs` | `aaf1ee9d0411ac3e0fa04bd1413cf1389341fd0563b81b2b282e30906d25d8b2` |
| `batch/projection_tests.rs` | `e114e7dde38544b4169fb1c6f968b034af2caab26b505bd3277e986baa3001a9` |

Protected files intentionally not reorganized: archive and Plain were already over 250 lines; mod.rs is 212. The scoped exception allows narrow reversible integration hunks, not unrelated file splitting. Projection is 249 nonblank/noncomment lines: split selected-output accounting before expanding it. New fixture owner 197. No warning suppression.

## Handoff

`batch` currently builds under `cfg(test)`; the only session change is a test using `Session::fresh`. Do not treat the member-intake implementation claim as an independent gate. `profile_members.rs` was not edited, duplicated or wired here. Next integration must obtain its approved complete facts from that same snapshot, return an owned read-only candidate review without dangling index references, and apply chosen-inventory `has_mods` to the target evidence rather than the row-3 common-root flag. Ordinary consumers, archive writers, capacity sampling and membership must remain independent. Test source replacement after admission and real two-slot profile decisions at that boundary. No integrated end-to-end row-4 claim yet.

Task-owned `caffeinate -i -t 3600` PID 86194 held `PreventUserIdleSystemSleep`; terminated only that PID. `ps -p 86194` exited 1 with no row and `pmset -g assertions` had no entry for it.
