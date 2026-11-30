# Row 2 directory review gate — st_01a21eb9

**recommendation: REJECT — one directory-product blocker on Darwin arm64.** Windows: the non-Unix implementation deliberately returns unknown inventory, including for empty installs. Accept that conservative limitation for this lane; **no Windows count parity, build or runtime pass**. No verdict on archive repair, UI, or row 2 as a whole.

**originalIntent:** Row 2 of `.omo/plans/add-game-native-parity.md:95–102` asks for a read-only review of the source the user actually picked, not their proposed instance settings. **desiredOutcome:** show proven metadata and permitted resources from the discovered game data, distinguish empty from unknown and not-applicable, and explain a denied or stale offer without changing the source. **userOutcomeReview:** normal shared and isolated installs, stale receipts, and uncertain facts worked. On an actual external install the preview counted three explicitly excluded entries as configuration resources. Both requested test suites passed despite this defect.

## Blockers

| violatedCriterion | Observation and acceptance condition | evidencePointer |
|---|---|---|
| **2-PERMITTED-FACTS** — inspect only permitted directories/entries; give accurate classified counts (row 2, line 97) | A profile with **one permitted config** returns `Known(ResourceCounts { resource_packs: 0, shader_packs: 0, configs: 4, saves: 1 })` twice. Three additional file paths resolve to `config/session.lock`, `config/.ssh/n`, and `config/secrets/f` on the observed filesystem. The scanner not only counts the leaves, but enumerates the two excluded directories. Apply exclusions before descending, using an identity that recognizes those actual aliases; keep the one allowed config and one save, and keep the unproven mod count Unknown. | `crates/block-launcher/src/game_import/directory_review/inventory.rs:74–90` passes the raw name to `game_import/filtering.rs:1–7,24,29–34,43–48`, which uses ASCII-only lowercasing. **Portable receipt** immediately below. |

### Portable receipt (public API, no archive)

Created exactly these six files in external `portable`: `config/good.toml`, `config/ſession.lock`, `config/.ſsh/n`, `config/ſecrets/f`, `modſ/one.jar`, `ſaves/world/level.dat`. The character `ſ` is U+017F. Each file contained just byte `x`. No symlinks or duplicate directory entries in this install. Official-profile discovery returned Known Isolated at that actual directory. The review was Ready for 1.20.1 Vanilla; `client_mods=Unknown`, `configs=4`, `saves=1`, `resource_packs=shader_packs=0`. Immediate second review of the same offer returned identical fields.

`os.path.samefile` returned true for every pair (observed inode, same volume):

| On-disk relative spelling | Other lookup of the very same file | inode |
|---|---|---:|
| `config/ſession.lock` | `config/session.lock` | 58302642 |
| `config/.ſsh/n` | `config/.ssh/n` | 58302644 |
| `config/ſecrets/f` | `config/secrets/f` | 58302646 |
| `modſ/one.jar` | `mods/one.jar` | 58302636 |
| `ſaves/world/level.dat` | `saves/world/level.dat` | 58302639 |

This distinguishes native category lookup (correct here) from filtering enumerated names (incorrect here). No regular-file content read by inventory, credential disclosure or source write is alleged. These were synthetic names and bytes. The finding needs neither Windows nor a hypothetical name collision. Retest with these inputs and the ASCII exclusion control below. A change that only fixes the displayed number but still walks the excluded subtrees would not meet the criterion.

## Reproduction and independent QA

Single existing checkout, HEAD `97f62126e1513c2399c0ab9224a63db456d20f25`. Offline `caffeinate -i cargo build --locked -p block-launcher --lib` selected `target/debug/libblock_launcher.rlib` (normal dev profile, SHA-256 `5c838949297072b335205c0887900fa9699d5e7318ea030131cb1485a37f61bc`). Built a caller **from stdin** with `rustc --edition 2024 -L dependency=target/debug/deps --extern block_launcher=target/debug/libblock_launcher.rlib`, rustc/cargo 1.99.0, host `aarch64-apple-darwin`. Observer SHA-256 `8bf067a8dc6a433082d3ac0b2be2b6f4a280fce6ef7a065fb9c4f5e599aa82b3`. It called `discover(&DiscoveryRoots { official_launcher: Some(root), ..Default::default() })` once and called public `inspect_directory(&candidate)` on request while holding those original offers. No manufactured candidate, registration, UI, or editable draft in this probe.

**Actual API matrix.** `@` = `/private/tmp/block-dir-r2-gate.8UeFZEfx/input`; tuples below are **(configs, resource packs, shader packs, saves)**, all known unless `?`. All 14 final offers had Directory kind, original profile name, overlays `NotApplicable`, dependencies `[]`, publication `Unknown`. No source author/URL inferred. Unless specified, status Ready, source version/MC `1.20.1`, loader `Known(None)` (Vanilla).

| Offer/phase | Actual source / isolation | Client mods; resources; result |
|---|---|---|
| `one`, `two` | `@/shared`, Known Shared by **two different versions**, 1.20.1 / 1.21.1 | `0; (2,1,1,1)` both. Counted `config/alpha`, `config/N/beta`, `resourcepacks/R.zip`, `shaderpacks/S.zip`, `saves/world/level.dat`; did not count `config/.env.salt`, `config/.ssh/ignored`, `config/n/tokens/ignored`, `.ignore/unrelated`. |
| `isolated` | `@/isolated`, Known Isolated | `?; (0,0,0,0)`. `mods/not-proof.jar` is not proof of one client mod. Source `1.20.1-fabric-0.16.10`, MC 1.20.1, Known Fabric build `0.16.10`. |
| `empty`, `linkroot` before exchange | `@/empty`, `@/linked/parent/root`; both Known Isolated | `0; (0,0,0,0)` each. |
| `unknown`, `missing` | `@/launcher`, Unknown isolation | `?; ?` both. First had no `gameDir` and discovery data Unknown; second had discovery Isolated `@/absent` but no such directory. The latter was still absent at teardown. |
| `denied` | `@/launcher`, Known Shared | `0; (0,0,0,0)`; source `invalid`, MC/loader Unknown, `Unsupported` with `Unsupported or unknown launcher format: "invalid"` (`extends`-only manifest). |
| `catlink`, `nested` | `@/catlink`, `@/nested`; Known Isolated | `mods` link to populated `@/outside`: `?; (0,0,0,0)`. `config/N` link there: `0; ?`. |
| `alias` at discovery | `@/outside`, Known Isolated | `?; (1,0,0,0)`, from real `config/OMITTED` and `mods/OMITTED`. Original **configured** link `@/explicit-alias` was resolved by discovery before inspection. Not an end-to-end ban on the user selecting a directory alias. |
| `portable` | `@/portable`, Known Isolated | `?; (4,0,0,1)`; expected `?; (1,0,0,1)`; see blocker. |
| `budget` | `@/budget`, Known Isolated | 8,192 `mods/{0..8191}` + 8,192 `config/{0..8191}` files: `?; (8192,0,0,0)`. Add `config/over`: `?; ?`, no partial count. |
| `depth` | `@/depth`, Known Isolated | Category plus 15 nested `n` directories and `file`: `0; (1,0,0,0)`. Add populated `deeper` at depth 17: `0; ?`. |
| Version changed after discovery | Same actual paths and inventory | Add one space to `versions/1.20.1/1.20.1.json`: `one` and Fabric child `isolated` now `Unsupported: Rescan required: Version metadata changed: "1.20.1"`; unrelated `two` remains Ready. No re-discovery for these calls. |
| `linkroot`, after discovery | Leaf replaced by link to populated `@/outside`; independently, ancestor `parent` replaced by link with populated `outside/root/config/new` | Both probes returned `@/launcher`, Unknown isolation, `?; ?`, still Ready for unchanged launch metadata. No substituted counts. Restored both fixture layouts. |

An initial run using `../<name>` in `gameDir` returned 14 **Unknown data** offers: `catalog/validation.rs::validate_directory` rejects parent components. This run did **not** exercise external inventory. Repeated with absolute fixture paths and confirmed actual discovery evidence, not labels, for every row above.

**Source integrity.** Independently compared sorted full lists of `(relative name, F/D/L, SHA-256(bytes)/empty/link text)` before/after discovery/review, including empty directories; no descent through links. Digests of compact JSON lists below. All per-phase lists compared equal, not just file counts. Deliberate fixture changes were made outside the producer.

| Phase | Files / dirs / links | Before = after SHA-256 |
|---|---:|---|
| Corrected initial corpus and final restored corpus | 16408 / 55 / 3 | `7504bcbf92c6d4e65a1152a553365606232ca0aec7b12b55e5b18c41aa8968ab` |
| Stale version only | 16408 / 55 / 3 | `b827226ba0f609174be093080995f7c9ceb3ff7089106f53cfb8b5877620f960` |
| Both bounds exceeded | 16410 / 56 / 3 | `ee06f74dc70c7cd0289b45556c6df359874a60b80ed19e511bb5e392b37010c0` |
| Root leaf exchange | 16408 / 55 / 4 | `bc6b7351002cab7610047cd7fb083e5318a7d320150813f562cd32e5f42e84dc` |
| Root ancestor exchange | 16409 / 57 / 4 | `8d0b3ed3212887b58d1e10a251740deab7d0ce4041a36218284347b66b273244` |

File SHA-256: corrected `launcher_profiles.json` `4a2dc4ad39319e22f74b1f1f2c132d0b384f768fc9515922e0cebd88e3c435d8`; 1.20.1 `92aac9ea61ce5dcebb98acf6125e79dc28b3904788b856189714d6037d23ac05` (changed `d4a70bba66f3c8bdb4516a5e38afa4235370e281ced0e26f37d56c12e44759e8`); 1.21.1 `e8f5d07b21237bed86455b27357129e75b024ee1fce30b29e5dcd3b3176ad716`; Fabric child `6ae98e5787388dec3f877678b8bfc5fc71582a344fe8805a5a54ce2a93e88f69`; `invalid` `5d04ec14bb802073483966bf4d9ad194f1353c7bfaaff75e8eb170a535983061`; every dummy payload `2d711642b726b04401627ca9fbac32f5c8530fb1903cc4db02258717921a4881`.

## Source audit, platform and build limits

- `game_import/profiles.rs` uses `catalog/directory_path.rs::normalize_directory`: canonicalizes the existing ancestor and may append nonexistent components. Root equality establishes Shared; `game_import/discovery.rs` promotes an external path used by distinct versions to Shared. An unknown location is not a license to enumerate the launcher's root or an editable `data_directory(policy)` destination. Seen in actual outputs above. `game_import.rs::verify_review`, `game_import/{metadata,chain}.rs` and `directory_review.rs::status` retain the distinction between a reviewed version and a bare selection. Ready is not a transaction receipt for future file contents.
- `inventory.rs:18–46,64–94`: Unix anchor `/`, one normal component per `openat`, `DIRECTORY|NOFOLLOW|RDONLY|CLOEXEC`. Each category is opened at the established data handle. Nested `statat(SYMLINK_NOFOLLOW)` and `openat` use one directory entry name and the **enumerated parent's descriptor**. Registry source `rustix-1.1.5/src/backend/libc/fs/dir.rs:55–67,90–94`: `Dir::new` takes the FD into `fdopendir`; `fd()` uses `dirfd`. No pathname reopen for enumeration, no open of regular inventory files. A substituted symlink cannot redirect an existing descriptor, nor be followed at the next one-component open. Missing category is zero; incomplete traversal invalidates the fact. Per-parent native-name sets count paths, not inodes or world IDs; no extraction. Non-dot entries, including exclusions and duplicates, consume one shared budget before classification; an overflow entry is looked at but not processed.
- **TOCTOU boundary:** handle-relative no-follow applies to the supplied *discovered canonical path* and below, not to how that evidence was obtained. Enumeration is not an atomic snapshot or an identity pin on a previously seen real directory. Renames/real-directory replacements and files changing during inspection have no consistent-time guarantee. Existing manifest receipt checks use bounded pathname opens and identity/digest validation (`game_import/chain.rs:115–147`); not a claim that discovery, version reads or all of `inspect_directory` are race-free. No timing-based race test used as proof.
- **Windows verdict:** `directory_review.rs` compiles the Unix inventory only for `cfg(unix)`. The other branch uses `symlink_metadata`/`is_dir` only, returns both facts Unknown or no established inventory root, never iterates inventory by pathname. Not a proof of ancestor/junction rejection or exact Windows isolation behavior. No Windows native, Linux native, cross-build, remote machine or UI run. Did not repeat the executor's reported `ring`/missing MSVC `assert.h` error. The conservative Unknown decision is not the rejection reason.
- **Features:** `Cargo.lock:6361–65,7238–46` pins rustix 1.1.5/tempfile 3.27.0, not a resolved feature declaration. `cargo tree --locked -p block-launcher -e normal,features -i rustix --depth 6` and `-e normal,build,features` show `rustix/fs` via **normal** `tempfile` (also normal through `block-download`); `tempfile-3.27.0/Cargo.toml:91–93` requests `fs` on Unix. Launcher `Cargo.toml:33,40–45` requests only `rustix/process` itself; the duplicate dev `tempfile` is **not** required for `fs`. Normal build succeeded. Indirect feature reliance is a maintenance note, not a current locked production failure.
- `CARGO_NET_OFFLINE=true caffeinate -i cargo test --locked -p block-launcher --lib game_import`: **21 passed, 0 failed, 268 filtered** (not the repair report's 267), executable `target/debug/deps/block_launcher-c9b76f06690073ff`. `... --test catalog_registration`: **15 passed, 0 failed, 0 filtered**, `target/debug/deps/catalog_registration-80d7970a8a89664f`. Both exited 0; transient package-cache lock wait, no archive-worker compile error. Scoped rustfmt check and tracked `git diff --check` passed. No full workspace, clippy rerun, archive test, or cross-platform verification claimed.

## Direct code-quality review and evidence coverage

Checked full row 2, `.omo/evidence/add-game-native-parity/task-2-directory-{claim,repair}.md`, dispatch/scope in `.omo/ulw-execute/ledger.jsonl:87,91,93`, DTO `crates/block-launcher/src/modpack/review.rs`, discovery/receipt/filter/registry/manifest paths above, plus sibling portable-category test `modpack/archive/tests/identity.rs` for comparison only. Exact owner scope below (root `crates/block-launcher/src/`); scoped tracked diff plus full contents of untracked files, not just a diffstat:

| File | Actual change | Pure LOC (skill awk) | SHA-256 |
|---|---|---:|---|
| `game_import.rs` | +2: module and public re-export only | 202 | `d8409bd44695f3bc04feb2e18147ac0115dbf0a17d0f85ddffbf939935c616c6` |
| `game_import/directory_review.rs` | new DTO producer and status | 85 | `71a54cbb932dc6327890aeca4f9c5c8d01c7c80ad5150d4c6c22ebc91856f0c8` |
| `game_import/directory_review/inventory.rs` | new Unix bounded inventory | 89 | `ea1d9e89e12adb576a4ea216a4e7ef22821446218e3dd7755b2f4c649a85d381` |
| `game_import/directory_review/tests.rs` | four new behavior tests | 105 | `53434670ff95f7697e1cd4451f893be7863deb8d5ee0caa0781e535a5dfde933` |

Consulted `remove-ai-slops`, `programming`, Rust and testing/junk-class references. Direct review: **R** missing path vs known empty, **R** changed receipt vs Ready, **R** permitted counts at actual external root, **R** nested link vs independent mod fact. Distinct public results through production discovery; no deletion-only/removal certificate, source grep, tautology, mock echo, implementation-mirroring assertion, useless test-only seam, or excessive test replay. One weak assertion uses the production `UNKNOWN` tuple as its expected value instead of two independent `ReviewFact::Unknown` values; this reduces protection if that constant changes, although the test also asserts path, isolation, status and absence. Existing exclusions test only ASCII; the demonstrated regression goes green. `check-test-junk.ts` reported no findings; that did not override the field result. No production test mutations (source writes forbidden). No unnecessary extraction, archive normalization, content parsing or extra destination IO. Error-to-Unknown conversion is the product contract; it is not a successful count. The 202-line public module gained only wiring; keep subsequent behavior in its owner. Two ASCII lowercasing passes per name are a maintenance observation, not a separate blocker.

**Evidence gaps:** no separate directory code-review report or notepad path was supplied/found (`.omo/notepads` absent). The executor repair report gives measures, manual matrix and test results, **not** an explicit two-skill/overfit-class review. Cannot confirm that earlier coverage; direct pass recorded above. Combined `task-2-add-game-native-parity.txt` and archive/UI acceptance belong to later/other gates. Toolkit JS `status()` returned `ULW_LOOP_PLAN_MISSING`, `currentAttemptDir` undefined; used the task's explicit watcher path. No independent frozen ZIP/Windows library research, syscall trace, cross-volume case-sensitive runtime or native junction proof is represented by this gate.

## Nine adversarial classes and cleanup

| Class | Disposition |
|---|---|
| malformed_input | **FAIL** on equivalent excluded names, see blocker. Unsupported version, absent data, unproven jar, static links and bounded/incomplete inventories exercised separately. |
| prompt_injection | N/A: names and dummy payloads are data, no model/tool dispatch or execution in the directory producer. |
| cancel_resume | N/A: synchronous read-only review; no resumable operation created. |
| stale_state | PASS for reviewed manifest change, including inherited child; unrelated version stays Ready. Leaf/ancestor substitution produced unknown inventory, not outside counts. |
| dirty_worktree | Pre-existing dirty checkout with sibling archive/UI/Cargo edits. HEAD unchanged and index empty at check; no source, Git history, ledger or sibling writes by reviewer. |
| hung_or_long_commands | Bounded Cargo/probe commands returned; cache wait did not block completion. Per-command inhibitors released. |
| flaky_tests | Each locked target ran once. Repeated exact portable offer reproduced the failure; invariant and target-specific conclusions only, not a suite stability claim. |
| misleading_success_output | 36 passing tests, process exit 0, and initial Unknown-only fixture were insufficient. Checked actual DTOs, native file identity and full source manifests. |
| repeated_interruptions | No persisted work or commit-on-interrupt path; repeated review from retained offers had no fixture side effects. No product crash/power-loss/restart claim. |

Verified disposable `/private/tmp/block-dir-r2-gate.8UeFZEfx` (including observer and all fixtures) and `/private/tmp/block-dir-gate-tests.Dr0jbX3i` absent as entries and symlinks. Observer exited, `pgrep -fl '^caffeinate'` empty at cleanup. Shared Cargo target retained. No extra checkout, source copy, clone, remote/test-host access, Git staging or repair. This report is the only durable reviewer-authored artifact.