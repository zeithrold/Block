# Row 2 — archive-only DoneClaim

2026-11-27 · macOS arm64 · existing checkout on `main`, HEAD `04e1477e3192c7d7ce0cbf850025284140461d0b`. This does not close row 2: the directory producer and `game_import.rs` were not edited. No UI, installer, provider, credentials, or remote metadata work.

## Files and handoff contract

- `crates/block-launcher/src/modpack/mod.rs`: additive exports; draft `PackInspection::review_status(&PackSelection)` validates the same optional keys as descriptor creation.
- `crates/block-launcher/src/modpack/review.rs`: shared URL-free `ImportReview`, source/status, fact, dependency and digest types. A directory producer can populate `Directory { game_directory }`, use existing `GameDataEvidence`, and set overlays to `NotApplicable` for references.
- `crates/block-launcher/src/modpack/archive.rs`: additive `inspect_with_review(&Path) -> anyhow::Result<(PackInspection, ImportReview)>`; preserves the offered filename/extension gates while reporting the resolved source file. Extraction compares bounded content evidence before creating a destination.
- `crates/block-launcher/src/modpack/archive/overlay_review.rs`: client-layer precedence and exact normalized destinations; resource counts are file counts by category, not pack/world identity counts. Counts cover declared client-capable destinations plus permitted overlay files, including optional declarations, not the current draft. Category and overlay counts overlap (e.g., one config file is one member of each view, not two files). A path under `mods` is not proof of a mod; unresolved CF file IDs also prevent classification. No guessed author or pack publication link. The CF IDs in dependencies are declarations, not the pack's own verified publication.
- `crates/block-launcher/src/modpack/descriptor.rs`: shares optional-key rules; descriptor schema 1 is unchanged and transient hashes are not stored. Existing `inspect`, `extract_overrides`, `select_target`, `PackSelection`, `Library` and UI call shapes are unchanged.
- `crates/block-launcher/src/modpack/archive/tests.rs`: strengthens the existing precedence regression against exact review destinations/hashes and adds the same-size stale replacement regression.
- This evidence file.

Hash scope: SHA-256 of permitted uncompressed overlay bytes, up to 32 MiB/file and 256 MiB total per scan, in stable path order. Over-budget digests are `Unknown`, not an empty hash. Same-size changes are detected for hashed overlays during immediate revalidation, not claimed for over-budget content or persisted schema-1 reselection. Whole-archive generation identity and persistent stale handling remain rows 3/4. `Ready` means only that the current review has no target or selected ID-only blocker, not that downloads, setup, or launch succeeded.

## Commands and observed results

All Cargo commands used `CARGO_NET_OFFLINE=true`, `TMPDIR` in the owned root, and an inhibitor tied to the task's command.

- Unchanged `cargo test --locked -p block-launcher --lib modpack`: 78 passed, 0 failed (8.77s); re-run because the dirty checkout had changed game-import code on the Plain call path since the wave receipt.
- Red before production edits: `cargo test --locked -p block-launcher --lib same_size_overlay_replacement_requires_reinspection`: exit 101, `Error: a same-size replacement was accepted` (`old` → `new`, same path and size). Green after the fix in the command below; rejects before destination creation.
- First compilable checkpoint following the temporary E0583, communicated immediately: `cargo check --locked -p block-launcher --lib` exited 0 (1.73s).
- `cargo test --locked -p block-launcher --lib modpack`: 79 passed, 0 failed (8.99s), including descriptor round-trip, selection, format gates and cancellation. `cargo build --locked -p block-launcher --lib`: exit 0 (7.88s).
- Scoped `rustfmt --edition 2024 --config skip_children=true` on the six listed Rust files; `GIT_MASTER=1 git diff --check -- crates/block-launcher/src/modpack` passed. Programming skill `check-test-junk.ts` on `archive/tests.rs`: no findings. This test runs the real archive/selection boundary, compares exact paths and hashes of fixture bytes, and needs no test-only production seam. LSP diagnostics could not run (rust-analyzer unavailable / daemon timeout); used Cargo instead. Full `just check`, cross-platform and UI acceptance were not run.
- Size check (nonblank and excluding lines beginning with comments or attributes, counter includes the file header): `mod.rs` 166, `archive.rs` 464, `descriptor.rs` 952, `archive/tests.rs` 408, `archive/overlay_review.rs` 180, `review.rs` 63. Existing oversized archive, descriptor and test owners carried to avoid unrelated splits in the shared checkout; new hashing/projection ownership is split into its own module.

## Manual data QA — public launcher API, not a dry run

`python3 scripts/modpack-fixtures.py "$Q/fixtures"`; supplemental ZIPs built by Python `zipfile` (no author: `config/local.cfg`, `resourcepacks/fixture.zip`, `shaderpacks/fixture.zip`, 33,554,433-byte inert save; CF optional-only: manifest v1, project/file 9/10, optional, no overlays). Linked a disposable Rust driver with `rustc --edition=2024 -L dependency=target/debug/deps --extern block_launcher=target/debug/libblock_launcher.rlib "$Q/probe.rs" -o "$Q/probe"`; invoked it on the seven archives below. It called public `block_launcher::modpack::inspect_with_review` for every file and `review_status` for selection checks. No payload server or external request. `shasum -a 256` over the same ordered inputs before and after; `diff -u "$Q/before" "$Q/after"` returned 0. Python `zipfile` + `hashlib.sha256` independently checked all non-budget-skipped overlay hashes, including the distinct base-layer config hash `708529b2b31c18a2b0d044b0daab483c346ad67bcb093e5fce4a00dc48335256`.

All six successful results reported their actual file at `/private/tmp/block-row2-archive.bnrcgb7y/fixtures/<filename>`, publication `Unknown` (no author or official pack link) and source isolation `NotApplicable`. Resources below are `(resource_packs, shader_packs, configs, saves)`.

| Filename | Observed identity and target | Client mods; resources; overlay count | Observed draft/selection |
| --- | --- | --- | --- |
| `required-optional.mrpack` | Modrinth, `Block Required and Optional Fixture`, `1.0.0`, MC `1.20.1`, known Vanilla, Manifest | Unknown; `(0,0,1,0)`; 2 | Ready; `mods/fixture-required.jar` required and rejects a toggle; `mods/fixture-optional.jar` selectable, remains Ready; client-unsupported file omitted |
| `curseforge-blocked.zip` | CurseForge, `Block CurseForge Blocked Fixture`, `1.0.0`, MC `1.20.1`, known Vanilla, Manifest | Unknown; Unknown; 1 | UnverifiedSelectedFiles by default for required `990001/9900011`, whose toggle is rejected; optional `990002/9900021` can be selected without clearing the blocker |
| `prism-valid.zip` | Prism, `Block Prism Valid Fixture`, no pack version, MC `1.20.1`, known Vanilla, Manifest | known 0; `(0,0,1,0)`; 2 | Ready; no dependency rows |
| `plain-dotminecraft.zip` | Plain, `plain-dotminecraft` (source file stem only), no pack version, MC hint `1.20.1`, loader Unknown, NeedsSelection | Unknown despite a JAR; `(0,0,1,1)`; 4 | NeedsTarget; choosing Vanilla `1.21.1` changed draft to Ready, source MC/status stayed `1.20.1`/NeedsTarget |
| `plain-bad-standard.zip` | Rejected: `Modrinth pack has no dependency list` | No review emitted | Does not fall back even with Plain data |
| `local-no-author.zip` | Plain, `local-no-author`, no pack version, MC and loader Unknown, NeedsSelection | known 0; `(1,1,1,1)`; 4 | NeedsTarget; chosen draft `1.21.1`/Vanilla becomes Ready; source remains MC Unknown and NeedsTarget |
| `optional-id-only.zip` | CurseForge, `Optional only`, no pack version, MC `1.20.1`, known Vanilla, Manifest | Unknown; Unknown; known empty overlays | Ready with optional `9/10` absent; selecting it becomes UnverifiedSelectedFiles |

The stale optional path `mods/not-current.jar` was rejected for every successful fixture. Exact emitted overlays (`path | bytes | sha256`):

```text
required-optional.mrpack
config/block-fixture.cfg | 23 | c0a4522c04fa07205b9160d602b3e5042f4e758deb026e35a723961c2e1dcd5f
kubejs/scripts/block-fixture.js | 69 | 4550a5315ce7bbbc63599d75c387a04d115dfd60d648ce0217680404f0c406cf
curseforge-blocked.zip
config/block-fixture.cfg | 28 | 028da4a04d707bde70b1a252a2ec99d8c034f7e5d7aa0faad0af42228102154a
prism-valid.zip
config/block-fixture.cfg | 21 | 19908b9fe90ebc89eba098de9ec27dd516bae13ea86749c621aae34874ab77ab
options.txt | 15 | e55c58f544e006ef37a2dc4cc1e1f7d6dd1fba8e3c7a59b109079535cb33b1af
plain-dotminecraft.zip
config/example.txt | 24 | 1e22156e3a29189cdd79c3fc70d99ea9ea26b4e2c1f460fbe58719454fae4740
mods/example.jar | 36 | 0db25033918941c65b1406602e6a16e84a1609279c9f999fc95442698480bd6b
options.txt | 15 | e55c58f544e006ef37a2dc4cc1e1f7d6dd1fba8e3c7a59b109079535cb33b1af
saves/Synthetic World/level.dat | 23 | c79988b7871422115a3ee74638d284a7eddb8944a6aa5659b1c2a531c90a808b
local-no-author.zip
config/local.cfg | 10 | 1b7e7551cf863aeb662de3154a7b3059ea32699182b4f88b8c43743a840b0282
resourcepacks/fixture.zip | 22 | 95c868a0679281a1d5faea8898eb61862348937da85f80021ab3f76755291bdb
saves/example/level.dat | 33554433 | Unknown
shaderpacks/fixture.zip | 20 | 3f65737eea6fd96fbe1adda79104456823a68175c3c44aec912d198036ab7200
```

Archive SHA-256 before **and** after (the hash at each side of the comparison was identical):

```text
a0760db943e9ec114866b86c96c0014e213f3946c85691fc421ad9b187108fb8  required-optional.mrpack
72c14d6a2c1da25ccee39818ea00cb1c55ee02596975f1dfd92c65adadaf05f2  curseforge-blocked.zip
a822d270b1d39064874ad8c68d207e334ec02e688e80dc7f8c64dd2ed9f54384  prism-valid.zip
3280dfb4d6b1c6a1b580f42482620761855c1e8fb918e4c28eff195db37d34ff  plain-dotminecraft.zip
a2960a0d2e06dfb1727e36d534e342a8886d7023995cf147cbe3d152b2489de6  plain-bad-standard.zip
6a3b25781c836a9a45ddbc198cea92eb69dec35616a52af1f97f7c3cde44c42c  local-no-author.zip
233d5a79bfb2777886c3277db57fa18f9af22d3db9297ac1958dda9f6443c917  optional-id-only.zip
```

## Nine UltraQA classes and teardown

| Class | Result |
| --- | --- |
| `malformed_input` | Manual recognized-marker rejection with valid Plain content; focused suite also rejects escapes, conflicting paths, duplicate entries, symlinks, disabled/unsupported formats. |
| `prompt_injection` | N/A: no instruction/model surface; scripts are bytes, not executed by inspection. |
| `cancel_resume` | Inspection is synchronous; existing extraction cancellation and descriptor staging retry tests passed. No row-4 resume claim. |
| `stale_state` | Same-path/same-size overlay change demonstrably red then green; stale selection rejected at public boundary. Over-budget and persisted digest exclusions documented above. |
| `dirty_worktree` | Read-only Git; starting worktree dirty, no modpack edits at intake. Same branch/HEAD, empty index, scoped diff check, prototype SHA-256 `67f24b6f3dc2f7b56551a951201daed7b685c918c56aea6af0c50b91e8744c5e` unchanged. No claim over parallel lanes' files. |
| `hung_or_long_commands` | Monitored baseline, expected red, checkpoint and final sequence all exited. Inhibitors scoped to those commands. |
| `flaky_tests` | Baseline and final focused suites completed; tests/QA used independent temp paths. Not a statistical flake campaign. |
| `misleading_success_output` | Actual public call returned the facts above, independently corroborated by fixture byte hashes; measured unchanged source archives and distinguished inspection readiness from installation. |
| `repeated_interruptions` | N/A to read-only inspection; no crash or power-loss simulation and no recovery durability claim. |

Removed `/tmp/block-row2-archive.bnrcgb7y` (driver, fixtures, and scratch output); checked both `test ! -e` and `test ! -L`. Post-run `ps -p 84071,84145,84862,85032 -o pid=,comm=` found none of the four task-owned caffeinate PIDs. No checkout/source copy, stage, commit, or push. Retained only the scoped Rust changes and this receipt.
