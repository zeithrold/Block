# Row 2 directory producer — blocked before implementation

`ESCALATE: deep-high`. No `DoneClaim`. Existing Block checkout only, Darwin arm64, 2026-11-27; HEAD `97f62126e1513c2399c0ab9224a63db456d20f25` (`Require reviewed local versions to register existing games`). Only this evidence file was written in the checkout.

## Boundary and decision

Read AGENTS.md, plan rows 1/2/8/11, the wave-one baseline and row-one gate/repair/commit handoff, discovery and registration consumers and fixtures, and `modpack/review.rs`. No shared DTO field change is needed: `ImportReviewSource::Directory`, `GameDataEvidence`, `ReviewFact`, and `ImportReviewStatus::Unsupported { reason }` already model the source path, isolation, unknown facts and a denied/stale offer. For an existing discovered source, use its actual evidence path, not `GameCandidate::data_directory(policy)`, which may propose a not-yet-existing destination. Keep the row-one receipt and registration transaction boundaries; a directory review must not mint receipts, accept a changed chain, consume an editable selection, or revisit archive routing.

The open decision is whether to authorize a platform filesystem seam to implement **no symlink following during directory enumeration**, or explicitly accept unavailable counts on targets lacking that seam. With the current write scope I found no stable safe Windows handle-relative enumeration primitive:

- Installed Rust `1.99.0`: public `std::fs::Dir::open` rejected by a compile probe (`E0658`, unstable `dirfd`). Installed `std/src/sys/fs/windows.rs::readdir` passes a pathname plus wildcard to `FindFirstFileExW`; its handle is not a previously validated directory handle. `symlink_metadata` plus `read_dir` still has an interval where a checked directory or ancestor can be replaced with a symlink/junction. A later identity check cannot undo enumeration.
- `cargo tree --locked -p block-launcher -e features --invert rustix --depth 4` showed `rustix 1.1.5` with `fs` unified via `tempfile` on this Unix target. The launcher declares `rustix` only under `cfg(unix)`. The Windows direct dependencies are `same-file` and `widestring`; neither supplies handle-relative directory iteration. Workspace lints forbid unsafe code.
- Path-based traversal would skip links in a static tree but would weaken the literal no-follow invariant. Returning `Unknown` for inventory on unsupported targets would keep the guarantee but change which Windows users can get resource counts, including for provably empty installs. A safe cross-platform directory-capability dependency or an approved platform seam requires scope beyond `game_import.rs` and owner-local review modules. Do not fold that change into the archive worker's separately authorized Cargo changes. No DTO, archive, filtering, Cargo, registration, or UI edit was made.

## Locked baseline and gap

With `CARGO_NET_OFFLINE=true`, existing target, per-command `caffeinate -i`, and owned `TMPDIR`:

| Command | Result |
|---|---|
| `cargo test --locked -p block-launcher --lib game_import` | 17 passed, 265 filtered, exit 0 |
| `cargo test --locked -p block-launcher --test catalog_registration` | 15 passed, exit 0 |

These are pre-change results, not row 2 verification. The existing wave-one archive baseline was 78 passing `modpack` tests; not rerun for this directory lane. A Rust stdin consumer linked against the baseline launcher rlib and imported `game_import::{GameCandidate, inspect_directory}`; `rustc --emit=metadata` exited 1 with `E0432` on `inspect_directory`. Production discovery reaches usable candidate and data paths, but the shared review producer isn't exposed. There was no sibling Cargo blocker during either requested baseline check.

## Disposable filesystem QA — discovery baseline only

Two stdin observers linked the baseline launcher rlib and called production `discover` with `DiscoveryRoots::official_launcher`; no source copy, registry call, Java run, registration or editable draft. The fixture labels below are not used to infer path policy. No directory review invocation was possible; mod/resource counts, overlays, publication and shared-review status were not observed.

| Fixture | Actual baseline discovery result |
|---|---|
| Two profiles using one external `files/external` with a config file | `one` and `two`: same actual `Shared { directory }`; MC `1.20.1` and `1.21.1`, both Vanilla, both importable |
| External `fixtures/isolated` with dummy `mods/unproven.jar` | `Isolated source`: `Isolated` at that exact path, MC `1.20.1`, Vanilla, importable; no mod fact emitted |
| Empty external `fixtures/empty` | `Empty source`: `Isolated` at that exact path, MC `1.20.1`, Vanilla, importable; no zero fact emitted |
| `fixtures/launcher` with `extends`-only `denied` | `Denied source`: actual root `Shared`, no MC/loader, not importable, reason `Unsupported or unknown launcher format: "denied"` |
| External `fixtures/shared` used by only one version | `Shared source` was its fixture label, but actual evidence was `Isolated`. The two-version fixture above is the valid external Shared control. |

Both observers exited 0. Sorted complete SHA-256 manifests compared byte-for-byte equal before and after discovery (`cmp` exit 0). Each row lists the digest observed **both before and after**; empty directories had no file digest.

| Root and file | SHA-256 (before = after) |
|---|---|
| `fixtures/launcher/versions/denied/denied.json` | `114de2518ccaf4ae2dc1c059eb8056204e8b5a774a19159ced6ff2f00bde3d5c` |
| `fixtures/isolated/mods/unproven.jar` | `1f0f631427194028bfeca05414b146420645a4c0ede4b3692c1afc9633557b08` |
| `fixtures/launcher/versions/1.20.1/1.20.1.json` | `4b3ce8e2af9e89e2c6ec2c1a60a179a833c2f14f05079734214be2d9a9564ce7` |
| `fixtures/launcher/launcher_profiles.json` | `a5ce4b96e12abb13e0b1565c0edb57354e5253e294d0cb3814d002b2795eee07` |
| `fixtures/shared/config/example.toml` | `ac1669f8625e3039381fb5be5ff642712c11297a502ecbe287f8c7e0805cafee` |
| `files/launcher/versions/1.20.1/1.20.1.json` | `4b3ce8e2af9e89e2c6ec2c1a60a179a833c2f14f05079734214be2d9a9564ce7` |
| `files/external/config/example.toml` | `ac1669f8625e3039381fb5be5ff642712c11297a502ecbe287f8c7e0805cafee` |
| `files/launcher/launcher_profiles.json` | `b4a536487917e0710b0048c74447aa2fa12a10d4207a7aa76ee777b940aabd81` |
| `files/launcher/versions/1.21.1/1.21.1.json` | `baea1e435198364e6b66866db7e1ba2c3dfa2a3189858cba29fb03c7502ef317` |

## UltraQA dispositions

| Class | Result |
|---|---|
| `malformed_input` | Baseline denied unsupported `extends`; directory allowlists, dedup, symlinks and scan limits not implemented or QA'd. |
| `prompt_injection` | N/A to production discovery; fixture metadata was data only. No credential contents in fixtures. |
| `cancel_resume` | N/A to these synchronous discovery calls; no directory/UI cancellation result. |
| `stale_state` | Locked baseline registration includes removed, changed, and added chain edge tests; new review stale/rescan status unverified. |
| `dirty_worktree` | Started dirty with sibling edits. Owner paths still clean, unchanged HEAD, empty index before/after. No staging or Git history writes. |
| `hung_or_long_commands` | Initial Git pager awaited input and was dismissed; both Cargo commands and both observers finished within their budgets. |
| `flaky_tests` | Single pre-fix run per target, no stability claim. Independent discovery observations used separate roots. |
| `misleading_success_output` | Called production discovery, checked actual typed outcomes and all source-file digests; missing public review reproduced at compile time. Baseline greens do not certify row 2. |
| `repeated_interruptions` | No persistent/resumable operation was exercised; no crash/restart claim. |

Verified `/tmp/block-row2-directory-base.TI1xKlGo`, `/private/tmp/block-row2-directory-probe.jwSpxpnS`, and `/private/tmp/block-row2-shared.vHnxC1jk` absent as both filesystem entries and symlinks. No `caffeinate` process remained. No extra worktree, clone, source copy, remote use, or sibling edit.
