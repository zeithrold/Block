# DoneClaim — archive repair attempt 3

**2026-11-27, macOS arm64, existing checkout at `97f6212`.** This repairs the two remaining archive findings from `task-2-archive-gate-attempt-2.md`, not the whole row or directory/UI producer.

## Red and green at the public boundary

Replayed **the gate’s own** `qa.py` and `probe.rs` from its reproducibility appendix, without changing the inputs or assertions. The retained attempt-2 rlib matched the gate's SHA-256 (`f17a54baa246f3c4f9c824c849a2716ea8d8cac5d83077689eae5dde7378459e`); the rebuilt rlib was `5c838949297072b335205c0887900fa9699d5e7318ea030131cb1485a37f61bc`. Separate disposable library roots were used for red and green.

| Input and operation | Attempt 2 replay | Attempt 3 replay |
|---|---|---|
| `category.mrpack`, SHA-256 `46187d457ca2bcb7985a8af50214fb0323bd960a586159d98611e72e5c170c53`; inspect, then extract | `mods=Known(0)`, `saves=0`. `modſ/sample.jar` and `mods/sample.jar` both read `unknown`, inode **58271257**; `ſaves/World/level.dat` and `saves/World/level.dat` both read `world`, inode **58271260**. | `mods=Unknown`, `saves=1`; other resource counts zero. Same two exact reviewed names and extracted bytes. Raw/ASCII path pairs had the same inodes **58299907** and **58299910**, respectively. SHA-256s of the reviewed bytes: `b23a6a8439c0dde5515893e7c90c1e3233b8616e634470f20dc4928bcf3609bc` (7 B) and `486ea46224d1bb4fb680f34f7c9ad96a8f24ec88be73ea8e5a6c65260e9cb8a7` (5 B). |
| `clean.zip`, SHA-256 `fac2406951006258b0eab472a42e9f7098f56aa3f618a9f799ac5ad519d9a54b`; edit public inspection name, call `Library::create_pack` with independent `My instance` | Succeeded. Independently opened `red/state/games/10000000-0000-4000-8000-000000000002/.block-pack/pack.json`: `name="Changed by caller"`. | `pack name changed; inspect it again`; the corresponding green operation directory **did not exist**. |

**Persistence and compatibility:** A second driver opened the *attempt-2-produced* instance with the final library. `Library::inspect_pack(clean.zip, Some(id))` returned `clean`, Minecraft `1.21.1`, empty optional selection. `pack.json` was byte-identical before/after. This is read compatibility, not a migration of the old bad label. Then it offered `cross.zip → actual.mrpack`, created from the DTO's canonical locator, and resumed the same operation successfully. Independent JSON readback: `schema_version:1`, `format:"plain"`, `name:"cross"`, `content:{"format":"plain","root":""}`, two config entries, no new provenance field. The instance name was `My instance`. A second resume with edited inspection label was rejected; descriptor bytes unchanged.

## Decisions and verified controls

* `archive/paths.rs::component_key` supplies **one** component comparison key. It emits lowercase ASCII for the existing category and exclusion vocabulary; this changes the key representation, not which comparison spellings are equivalent. `archive/overlay_review.rs::review` uses it for both overlays and declared destinations. `archive.rs::{excluded,excluded_for}` compare keys, including when delegating each component to the existing credential filter. The root `.block-` guard, projected path index, and Plain root/content/mod checks use the same key. The original ZIP spelling remains the review/selection/output spelling.
* `archive/tests/identity.rs` uses a real Plain ZIP: `modſ` is unclassified mod content, `ſaves` counts once; `logſ`, nested `ſession.lock`, `aſſets` and `.blocK-notes` are absent. The exact review list is `config/kept`, `modſ/sample.jar`, `ſaves/World/level.dat`; the extracted root has three children. Separate Plain control: Vanilla profile alone is Ready; with the unverified `modſ` entry the target needs selection; without the version profile that directory alone still identifies a Plain game root.
* Key-based marker lookup **rejects** noncanonical marker names; it does not dispatch to a parser for an alias or silently fall back. `archive/tests.rs` checks a noncanonical `manifeſt.json` with valid CF bytes and Plain content; the `.mrpacK` Plain negative control also rejects. The exact Modrinth/CF/Prism marker paths and the offered extension remain the gates. The public replay retained both successful alias pairs (`same.zip`, `cross.zip`, offered and returned paths), two negative fresh `.mrpack` offers, all four format controls, exact client precedence, canonical leaf/parent/cross-layer rejection, reserved declaration rejection, and stale-byte rejection before destination creation.
* **Plain evidence is transient:** `PackInspection` privately retains the offered stem set by `plain::parse`; standard constructors and descriptor test constructors initialize it as absent. `PackInspection::source_name` checks the public field against that private value for Plain. `archive::extract_overrides` uses the checked label and still parses actual standard names from bytes. `descriptor::from_inspection` uses that same check, covering both `library.rs` create paths (new staging and existing descriptor comparison). The schema-1 `PackDescriptor`, `PackContent`, serialization and existing Plain reselection comparison are unchanged. No production Library, directory-lane or Cargo file edits for this attempt. No `game_import` rule copy or additional case-folding implementation.

## Reproduction and verification commands

`Q=/tmp/block-archive-repair3.OTA4XJIU`. Commands used `CARGO_NET_OFFLINE=true`, command-bound `caffeinate -i`, and the shared checkout target.

```sh
uv run --offline --no-project "$Q/qa.py"
shasum -a 256 "$Q"/in/* > "$Q/before"
rustc --edition=2024 -L dependency=target/debug/deps \
  --extern block_launcher=target/debug/libblock_launcher.rlib "$Q/probe.rs" -o "$Q/probe"
"$Q/probe" "$Q" red
cargo test --locked -p block-launcher --lib portable_categories_and_exclusions
cargo test --locked -p block-launcher --lib create_pack_keeps_the_plain
# After production repair:
cargo check --locked -p block-launcher --lib
cargo test --locked -p block-launcher --lib modpack
cargo test --locked -p block-launcher --lib library::pack_tests::create_pack_
cargo test --locked -p block-launcher --lib long_pack_name_can_be_replaced_without_changing_the_original_descriptor
cargo build --locked -p block-launcher --lib
# Rerun the rustc command above against the rebuilt library.
"$Q/probe" "$Q" green
rustc --edition=2024 -L dependency=target/debug/deps \
  --extern block_launcher=target/debug/libblock_launcher.rlib "$Q/reopen.rs" -o "$Q/reopen"
"$Q/reopen" "$Q"
shasum -a 256 "$Q"/in/* > "$Q/last"; diff -u "$Q/before" "$Q/last"
```

The two new primary regressions each compiled and exited **101 before production edits**: `Known(0)` versus `Unknown`, and `published an edited source label`. Final public driver SHA-256 `0da7abe6715d7afb21b6ca58bff597496c79b998a3c6c3236b0c56a8b9c127a9`. Both locked check and build passed. Final locked suites: **84/84 modpack** (9.06 s; 205 filtered), **4/4 create_pack** and **1/1 manifest-name control**. The create regression also loaded the newly written descriptor, asserted `name=clean`, schema 1 and independent instance name, then reselected through `Library::inspect_pack`. During an extra suite repeat the scratch directory was removed before the wrapper read its log; that wrapper exited 1, not counted as verification. Reran the full focused suite independent of that directory; exit 0 and the final 84/84 above.

Scoped rustfmt check, `GIT_MASTER=1 git diff --check`, and programming `check-test-junk.ts` over the three touched test files passed. LSP daemon timed out; Cargo provided compiler verification. All 16 source-path SHA-256s matched before/after; the symlinks still pointed to `clean.zip`, `actual.mrpack`, `clean.zip`. Manifest SHA-256 `8bb5a9df9956b4b900cd4e238393d851baa5cce00cc46c6cfdaacd5553e66ae6` and lock SHA-256 `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1` matched intake.

**Cleanup and limits:** `test ! -e "$Q"` and `test ! -L "$Q"` passed. After the final suite, `ps -p 90315,90316,90632,90633,91557,91558,92070,92071,92161,92162 -o pid=,comm=` returned no rows (exit 1). No network, stage, commit, extra checkout, or persistent process; shared Cargo cache retained. Prior cancellation/resume regressions ran in the focused suites. No crash campaign, other-OS, provider, install, UI, full workspace or independent acceptance claim. Digest scope/limits are unchanged and were not rebenchmarked.
