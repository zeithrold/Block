# Row 4 production read-only review — November 28, 2026

Implementation claim, not independent acceptance of this integration or completion of row 4. Entry: `block_launcher::modpack::batch::inspect(path, cancel)`. Existing callers do not opt in automatically.

## Gate inputs and scope

- `task-4-projection-integration-gate.md` (`5b6f24d97e7ea87acf10e1cf16ded6ce9b1086bf626d2df406b6119824df0d67`): APPROVE projection only. It verified exact retained destinations and provenance, source choice, and independent-copy arithmetic against supplied evidence, not production profile intake.
- `task-4-profile-members-gate.md` (`214d940e2bfab0a7925b7034ad45657a6b1436054771c62953fc57abaafbfcc3`): APPROVE intake only. Exact direct launcher and Microsoft Store slots from an already admitted reader/index/root, atomic failure; not proof its caller supplied one snapshot.
- `.omo/plans/add-game-native-parity.md`, rows 3/4 and later consumers; `task-4-source-capacity-contract.md` rules 1–5 and output envelope. No plan status change. Inspected session/admission, candidates/target, review types and archive routes, the batch owners, and creation/legacy callers. UI engine creation still calls `inspect_for_creation_cancellable`, not this API.

The entry calls `Session::fresh` once. Its concrete Plain admission reparses the immutable compressed snapshot, computes the digest and rows there, then passes its open archive, full validated entries and checked row root to the reviewed intake. Intake failure discards the review. Association uses all rows, before selection; it neither reopens a path nor borrows results from a closed session. Ordinary reviews skip candidate intake. Known chain failures carry the original `ChainError`; attributable source reasons remain typed per key. Over-budget plans stay visible with measured/allowed output, and selecting one refuses the selection.

The public map owns keys, destination spellings and explicit entry metadata (implicit directories have no entry). Shared rows reference one `Arc<Inventory>`; each selected key nevertheless costs one independent output. `CandidateTarget::with_game_data` owns the existing two-way Vanilla/no-pin decision. Both enumeration with common-root evidence and this new entry with chosen-inventory evidence call it. Pinned and blocked chains are not reclassified. No second loader detector, profile decoder, target validator, or file matcher. A plan is not authority to write and declared sizes are not verified payload integrity.

`GameSource` moved to the batch module with its existing serde representation; operation persistence remains test-only, as before. No production header, copy, capacity, publisher, library, UI, manifest or dependency wiring. The existing large archive owner changed only for the re-export and entry visibility; the large operation owner only for the enum move. Candidate/projection, intake, test and session files near the size threshold should be split by responsibility if expanded, not reformatted or reorganized for this slice. Public plan/selection types live outside the scanner. No warning suppressions.

## Local verification

macOS 27.0.1 (26A434), arm64, Rust/Cargo 1.99.0. Existing checkout, initially empty private `CARGO_TARGET_DIR`, private `TMPDIR`, `CARGO_NET_OFFLINE=true`, `CARGO_PROFILE_TEST_DEBUG=0`. Pre-edit baseline: exact prior session projection fixture passed. Final executable SHA-256 `7be97cf968ac948326e05da945c841015ce84a6e807e5dd1930d5b754daad5db`; lock SHA-256 `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1`.

- `cargo check --locked --offline -p block-launcher` and `cargo clippy --locked --offline -p block-launcher -- -D warnings`: passed for normal non-test code. Initial strict check flagged the size of the ordinary variant; boxed that variant rather than silencing Clippy. Scoped `rustfmt --edition 2024 --config skip_children=true --check` passed; test-junk detector reported no findings. Editor diagnostics unavailable (local rust-analyzer missing/timeouts); Cargo diagnostics above ran.
- `cargo test --locked --offline -p block-launcher --lib modpack::batch::`: **19 passed**. The only test-build warning was the pre-existing unused `Header::reopen` (also observed before edits). Did not wire or invoke persistence to remove it.
- Ten exact runs with the same Cargo test command and `-- --exact`, **1 passed each**:
  - `modpack::archive::tests::versions::batch_review_keeps_admitted_profiles_after_offer_replacement`
  - `modpack::archive::tests::versions::standard_marker_preempts_a_plain_version_tree`
  - `modpack::archive::tests::plain_pack_requires_explicit_target_and_excludes_launcher_state`
  - `modpack::archive::tests::overlays_are_ordered_and_scripts_are_copied_without_server_overrides`
  - `modpack::archive::tests::prism_archive_rejects_disabled_loader_and_keeps_enabled_loader`
  - `modpack::archive::tests::wrapped_standard_pack_keeps_its_override_root`
  - `modpack::archive::tests::versions::repacking_changes_identity_but_not_version_mapping`
  - `modpack::archive::tests::versions::invalid_singleton_is_reviewable_but_never_a_manual_target`
  - `library::pack_tests::legacy_plain_retry_uses_original_staged_bytes_only`
  - `library::pack_tests::changed_version_source_is_rejected_before_creation_or_install_effects`

Real ZIP via the public API: launcher slot binds A, Store slot binds B and E. A's local mod changes a clean common-root Vanilla chain to NeedsTarget. A = 7 bytes / 5 destinations, B = 5/3, E = 0/0. C and the base share one inventory (9/4 each); five selections = **30/16**. D has `CompetingLocalData`; lost retains `Missing` for parent `absent`; both are distinct from available siblings. Pre-cancellation produced no review. Harmless replacement witness: after admission rename the original, create a valid ordinary ZIP at the prior path, then finish the production session method. Its Store-bound mod-free private tree remained Ready Vanilla despite the original common mod, with 5 bytes of local data. A separate fresh public call returned the replacement's ordinary review. Standard marker priority also compared the new ordinary result with the existing route. This is not a concurrent mutation stress test. Compact planner inputs (not multi-GiB ZIPs) retained typed row and selection excess, 2 GiB + 1 vs 2 GiB and 6 GiB vs 4 GiB; no crafted malformed archives or exploit development.

## Reconstruction and cleanup

`task-4-production-review-reverse.patch` SHA-256 `67719da6bb7c7cf51b7ff35f4c68b953d868070d85c7a670125ac7acb2da650a` contains only changed source hunks. Parsed its stored bytes in memory; validated source and target offsets, counts, context and removed bytes and recovered all **12/12** pre-edit source files byte for byte. Then parsed `task-4-projection-integration-reverse.patch` (`f24fb0aaf0253e7cda6c0ecc8dbffde9101e0b24ca98df7953e3fd06d09efea2`) against that memory map; its four reconstructed files plus 18 direct matches satisfy **22/22** distinct named paths in `task-3-target-evidence-reviewed-manifest.sha256` (`2255ed2831dd452729e6223c9d0d5e497f766cb76a28077f45768d287f03d82a`). Neither patch was applied to the checkout; no reconstructed sources on disk. File hashes for independent replay (relative to `crates/block-launcher/src/modpack`):

| File | Before | After |
|---|---|---|
| `archive/session.rs` | `2e4fe524daa48646039eb6df9ef0682f45c8c840b64bfc73deb7820250d5966c` | `3319cc0b74d3c91795a7e7509945ccc76f65b3e7c0695aecd1f7f2a0863a3b3f` |
| `archive/tests/versions.rs` | `00559a573accd0eabe6ee4d1eb7e989cc46f6b7672dc546901a210867db9b59c` | `b49c1ad35fc989a7486b35208cafd8946f785bd81e606e4ef1b94c098e9ac834` |
| `archive.rs` | `0516fa1790072f6a995b75f605fe77f770060377197a6ab890e13e9c486a8b71` | `58de8fccb5996e966783c3bf6c0862abbd5a53c9b3cc8302efcb487a3a4ee720` |
| `batch/budget.rs` | `8543ac9bb226c0220a4488b55663f47c30d01eac6141f8a263adafa5d78b3b23` | `850a92b240b3bbdd07624098c8f2970952a8cfe8abc33acdd46e570580b4a0d6` |
| `batch/operation.rs` | `0c25f56e3621ea90e11e167ffe50bbf8dddaf44ab116f37ab7cbf19f59abba39` | `143ac88005a1050380eee55c9fcc2dc97377ffa2b8075eaece142a473f047970` |
| `batch/profile_members.rs` | `2efb59843f497a83dc84d95b6abdb01cf0f380922ea2834087a49e70611f3e02` | `451096b4f609d266b050d92910a870378aad0ffc8b799f2975882b21fcd6b5a3` |
| `batch/projection.rs` | `aaf1ee9d0411ac3e0fa04bd1413cf1389341fd0563b81b2b282e30906d25d8b2` | `7e49cda6b58f78bd8c7a3d7fe1b787da90a3eacac8262baa6a52717826d6f3ac` |
| `batch/projection_tests.rs` | `e114e7dde38544b4169fb1c6f968b034af2caab26b505bd3277e986baa3001a9` | `e3371d56b287e955c4f4a3f4047aa93ab174c13b2d56c764d3d93d8dcb853cae` |
| `batch/source_association.rs` | `6460372f4b9fc8d450075e7ca6696fa945e8d27a86abd944c6cbc13c112078e1` | `f74de4c6aa9433902349363e77b6c17f7081512e740663a58934a9689a843286` |
| `batch.rs` | `b0d329fc1b4d33b198f59b4efe0133e3c8e2387bed01f15e0827e96f81703dd0` | `a797275cb29d8cb363239a8a96221b3063a63dab6bfc5d21ba07401192a620b8` |
| `candidates.rs` | `39e187d12140e92b138808193888e15ade07aebbb742a73b41f483d2d8985386` | `26a744c4b3733ffb6b93b6f5ce96665e55bf6a643da4443c72dd6b2e8415116b` |
| `mod.rs` | `8c33ce534a0ea66d3eeccfa4f8d891f3d9b4944d60e64b2af978b9408f18b25c` | `6ff52e62d90912759c618aa5b48414d0c3413f2c5981792534530b14845ddf08` |

`GIT_MASTER=1 git rev-parse HEAD`: `4b3b845fc7da39ed162ef666538d3b10784df395`; `GIT_MASTER=1 git diff --cached --exit-code --quiet` exited 0 before/after. Pre-existing dirty checkout retained. `/usr/bin/caffeinate -i -t 3600`, owned PID 91652, observed with PreventUserIdleSystemSleep; terminated only the owned session. `ps -p 91652` exited 1/no row and `pmset -g assertions` exited 0 without that PID. Private `/private/tmp/row4-review-ny3hv59q` removed; fixture temp directory empty beforehand.

## Still open

Candidate confirmation and writer re-admission, bounded integrity-checked streaming, independent on-disk copies and publication, real per-volume identification/free-space and staging peaks, ENOSPC handling, durable operation/catalog reconciliation and restart/idempotence remain unintegrated. No full workspace, native UI, cross-platform, restart, remote or independent integration gate runs. No staging or commits.
