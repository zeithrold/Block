# Row 2 archive gate — attempt 3

**recommendation: REJECT (archive producer only).** Both attempt-2 counterexamples have the correct result in this build. One different case fails row 2: a file the importer deliberately leaves out changes its decision about the user's launch target. No verdict on directory import, native interaction or the whole row.

**originalIntent:** `.omo/plans/add-game-native-parity.md:95–102` asks for source facts derived from permitted entries, separate from draft choices, and an accurate import status. **desiredOutcome:** a user can review a local pack, choose a separate instance name, and hand the reviewed source to creation without missing content, guessing a mod count, or being asked to supply a target already established by the allowed data. **userOutcomeReview:** name persistence, alias handoff, classified counts and the four format controls worked in the exercised cases. Two archives with identical Vanilla evidence and identical imported bytes do **not** get the same submission decision.

## Blockers

| violatedCriterion | Observed failure and acceptance check | evidencePointer |
|---|---|---|
| **2-FACTS — derive loader/mod evidence and submission status from permitted ZIP entries** (plan line 97) | With the same exact Vanilla profile and `options.txt`, adding only the omitted `mods/.git/HEAD` changes `Ready` to `NeedsTarget`. The review still correctly reports zero client mods; extraction yields only `options.txt` in both cases. Unedited public `Library::create_pack` succeeds on the control and refuses the other. The same occurs for `modſ/.git/HEAD`. Count only **permitted** mod evidence when deciding whether the proven Vanilla target needs manual selection; preserve `NeedsTarget` for the permitted, unverified JAR control. | `crates/block-launcher/src/modpack/plain.rs:71,220–223,258–272` scans raw entries, versus `src/modpack/archive.rs:301–323`, `src/modpack/archive/overlay_review.rs:38–49` and `src/game_import/filtering.rs:30–34` under the same crate. Public refusal: `src/library.rs:170–175`. See receipt 1 and its deterministic inputs below. |

### Receipt 1 — the only failing criterion

Each real Plain ZIP has `versions/1.20.1/1.20.1.json` = `{"id":"1.20.1","mainClass":"net.minecraft.client.main.Main"}` and `options.txt` = `settings`. Both inspection APIs returned equal inspections. Extraction did not require changing a draft. Handed the *original* inspection to `Library::create_pack` with an independent valid name and distinct operation IDs in the private library:

| Additional entry | Public `has_mods`; review loader / client mods / status | Actual extracted files | Unedited submission |
|---|---|---|---|
| None | false; `Known(None)` / `Known(0)` / `Ready` | `options.txt` only | OK, `Stock game` published |
| `mods/.git/HEAD` = `placeholder` | true; `Unknown` / `Known(0)` / `NeedsTarget` | `options.txt` only | `select the pack's Minecraft and loader target`; no operation dir |
| `modſ/.git/HEAD` = same | true; `Unknown` / `Known(0)` / `NeedsTarget` | `options.txt` only | same error; no operation dir |
| `mods/example.jar` = `unverified` | true; `Unknown` / `Unknown` / `NeedsTarget` | JAR bytes and `options.txt` | status control; not submitted |

All four report MC `Known("1.20.1")` and four known-zero resource categories. `.git` here is inert fixture data, not a real checkout. The omission is intentional: the archive path filter delegates to `is_excluded_entry`. `plain::has_mods`, also used in `resolve_target`, instead accepts *any* non-directory descendant of `mods` in the raw ZIP. This is not a request for more Unicode rules, or a UI inference. It is a refusal at the existing public create boundary. Fixture SHA-256: control `f5128604c20174a7c2ba30bc8af3b55a51b456b75115e984e7e978f5361e67e1`; excluded `2ffbf327d08ba769b5970dd998a5eeef31c2acba18407c3e4a26299ded5cea80`; alias `4cb328da8c797a0e7fddeeaf47df8f01c60910f21748f4d21dfc387b15379db8`; real permitted-file control `a99d6d4114dc1c445ec5bb08cdbdf9624e6c9b7238c46fc324c8fa076d6403a7`.

## Previously rejected cases and archive QA matrix

| Check | Independent observations on this source/build |
|---|---|
| Attempt 2: false zero categories | Exact `category.mrpack` (`46187d457ca2bcb7985a8af50214fb0323bd960a586159d98611e72e5c170c53`): now one save, remaining resources zero, client mods **Unknown**, two overlays. Extracted `modſ/sample.jar` and ASCII lookup `mods/sample.jar`: same inode **58322181**, `unknown` (7 B, SHA-256 `b23a6a8439c0dde5515893e7c90c1e3233b8616e634470f20dc4928bcf3609bc`). `ſaves/World/level.dat` and `saves/World/level.dat`: inode **58322184**, `world` (5 B, `486ea46224d1bb4fb680f34f7c9ad96a8f24ec88be73ea8e5a6c65260e9cb8a7`). ZIP spellings retained. Two older local binaries returned zero saves and `Known(0)` despite the same extracted bytes; these are not the attempt-2 binary. |
| Other categories/exclusions | `classes.zip` has real resource/shader/config/save files and an `options.txt`; `logſ`, `CONFIG/ſession.lock`, `aſſets`, `.blocK-notes` are omitted. Resources returned `(1,1,1,1)`; mods `Known(0)`. Walked output: `CONFIG/settings=c`, `reſourcepackſ/r=r`, `ſhaderpackſ/s=s`, `ſaves/world/data=w`, `options.txt=settings`, nothing else. The relevant distinction is **count by permitted destination, preserve spelling**. |
| Attempt 2: caller-supplied Plain label persisted | Exact `clean.zip` (`fac2406951006258b0eab472a42e9f7098f56aa3f618a9f799ac5ad519d9a54b`), same bytes, after target selection: set public `name = "Changed by caller"`, separate instance name `My instance`. Final public create returned `pack name changed; inspect it again`, and `.../games/10000000-0000-4000-8000-000000000002` did not exist. This re-ran the offending call; see the historical-red limit below. |
| Alias, create, resume, reopen | `same.zip → clean.zip` and `cross.zip → actual.mrpack`: review kept `same`/`cross`; locator equalled the canonical target. Extracted both offered and returned paths, reading `A` and `B` each time. Direct fresh offers `actual.mrpack` and `fresh.mrpack → clean.zip` both failed the Modrinth gate. Created **from the returned locator** for `cross.zip`; repeated create resumed the same ID. After changing inspection name, that same-operation resume rejected it without changing descriptor bytes. A *separate process* opened a fresh `Library` and reselected through `cross.zip`: source `cross`, target `1.21.1`, empty selection, catalog instance `My independent instance`. Python separately parsed the file: schema 1, `name:"cross"`, `format:"plain"`, `content:{format:"plain",root:""}`, 2 `(path,size,directory)` declarations, SHA-256 `4c8461925ea4adf0f7d4b6259507358a3143744d95c4e2fe8a6729f3c517e21c`. No persisted provenance or digest fields. |
| Old descriptor (not a handcrafted JSON facsimile) | An actual older library (`libblock_launcher-4380a0b0fe9ae223.rlib`) created `clean.zip` with the same instance settings in a different root. Final library reopened it in a new process: label `clean`, MC `1.21.1`, empty choices, independent catalog name. Schema-1 `pack.json` remained byte-identical (`bfaae4b75ed006e18945b5dca7378ee4114acc2b4c77ea497033498d6f9e0435`). No migration or compatibility claim for unsafe descriptors. |
| Equivalent and distinct destinations | Both inspection APIs rejected `München` vs `Mu\u0308nchen` leaf, implicit parent, and cross-layer collisions. Explicit extraction using the earlier clean inspection on each replacement failed specifically on equivalent spellings **before destination creation**. Contrast `config/München=A` and `config/東京=B`: two distinct reviewed configs, two extracted files. |
| Exact override, declarations, stale bytes | Wrapped Modrinth with client stored first, then base, and exact optional declaration: one effective `config/München=client` (6 B, `948fe603f61dc036b5c596dc09fe3ce3f3d30dc90f024c85f3c82db2ccab679d`), one config, one declared resource pack, no server overlay. Optional key accepted; required toggle rejected. Same-size small overlay replacement rejected before creating a destination. |
| Reserved optional identity | Unselected `.BLOCK-notes/readme` rejected at inspection and extraction; no destination. `config/.block-notes.txt` permitted, created, reselected unselected. Replacing that one path *in the disposable persisted descriptor only* caused fresh library inspection to reject it during load as reserved; source unchanged. |
| Four format gates | Modrinth above; CF optional ID 1/2 keeps counts Unknown and flips from `Ready` to `UnverifiedSelectedFiles` when selected, extracted `config/c=cf`. Prism `Local Prism`, 1.21.1 / known Vanilla, one config, read `config/p=prism`. Plain `clean`: unresolved target, no guessed author, zero client mods, two configs; selecting a target changed the draft to Ready, not the original snapshot. Broken CF marker with valid Plain config rejected with manifest parse error. All successful replayed archive reviews had isolation N/A and publication Unknown. |

## Source and review checks

Checked `.omo/plans/add-game-native-parity.md:95–102`, `docs/modpack-import.md`, `.omo/evidence/add-game-native-parity/{task-2-archive-claim,task-2-archive-gate-attempt-2,task-2-archive-repair-attempt-3}.md`, actual Git diff against `97f62126e1513c2399c0ab9224a63db456d20f25` on `main` and complete untracked archive additions. Followed `crates/block-launcher/src/modpack/{mod,archive,plain,descriptor,mrpack,curseforge,prism,review}.rs`, `archive/{paths,overlay_review,tests}.rs`, `archive/tests/identity.rs`, `game_import/filtering.rs`, `library.rs`, `library/pack_tests.rs`, manifest and lockfile. The lockfile adds the existing `icu_normalizer` dependency to the launcher list; `cargo tree` showed 2.4.0 also used by `idna_adapter` 1.2.2.

**Direct `programming` / `remove-ai-slops` pass:** Read both installed skills and Rust/testing authoring and junk-class references. `component_key` is used for collision checks, category keys, excluded components, Plain root/mod vocabulary, reserved roots, markers and extensions; it is not used to rewrite actual destinations. `PortablePaths` owns entry/overlay/declaration policy across archive and descriptor. Private offered-name evidence is set only by the Plain parser; extraction and descriptor creation both call `source_name`. No second archive extractor, parser, stored schema, guessed metadata or test-only seam was introduced to solve the two previous problems. There **is** duplicate evidence selection: `has_mods` scans raw entries (twice for the Vanilla case) while overlay projection filters them. Its effect is measured in receipt 1. Repeated component normalization and the adapter `selected_path` add some cost, not an independent blocker.

**Tests:** Retain category/exclusion readback, target/extension controls, canonical leaf/parent & alias handoff, reserved declaration, stale equal-size payload, exact precedence, descriptor validation and Library label regression: these check real status, rejected input, storage or bytes. No deleted assertions, deletion-only tests, removal certificates, self-comparisons, mocks, implementation-mirroring or proven useless/duplicated suite. The two target cases (permitted mods vs none) do *not* cover a wholly omitted mod subtree. Generic `.is_err()` on extraction after source replacement could pass on a stale mismatch; independent replay confirmed the actual collision reason. No edits/mutation of product or tests for this gate. Static junk scan: no findings. Pure LOC per prescribed awk: archive 413, plain 712, prism 431, mrpack 623, curseforge 354, descriptor 940, mod 177, review 63, overlay_review 180, paths 85, archive/tests 427, identity 156, library/pack_tests 1496. Existing large owners are maintenance notes, not rejection criteria.

**Report coverage:** the earlier independent gate explicitly covers both skill perspectives and the overfit classes for its then-current diff. The attempt-3 repair claim discusses real red/green behaviors, parser/normalization ownership, persistence and the test-junk command, but is not a separate code-review report and does not explicitly cover every slop class. No separate attempt-3 code review or notepad path supplied/found (`find .omo ...`); manual data evidence is embedded in the reports. This is a disclosed evidence gap, not an additional product failure.

## Commands, evidence limits, and cleanup

Host Darwin 27 arm64; Cargo 1.99.0. Existing dirty checkout and shared Cargo target, no second worktree/source copy. JS SDK status command `node --input-type=module -e 'const env=k=>process.env[k],print=console.log; const { agentToolkit } = await import(`${env("OMO_AGENT_TOOLKIT_SDK_ROOT")}/sdk.js`); const s = await agentToolkit.status(); print(s.result?.currentAttemptDir)'` returned `undefined`; `.omo/evidence/ulw` absent. Used explicitly assigned subgate report path.

```sh
Q=/tmp/block-archive-gate3.whqcGPCQ   # from mktemp -d /tmp/block-archive-gate3.XXXXXXXX
export Q TMPDIR="$Q" CARGO_NET_OFFLINE=true
GIT_MASTER=1 git status --short
GIT_MASTER=1 git rev-parse HEAD
GIT_MASTER=1 git diff HEAD -- Cargo.lock crates/block-launcher/Cargo.toml crates/block-launcher/src/{library/pack_tests.rs,modpack} > "$Q/diff"
GIT_MASTER=1 git diff --staged --stat
GIT_MASTER=1 git diff --check -- Cargo.lock crates/block-launcher
cargo tree --locked --offline -p block-launcher -i icu_normalizer
# Arguments used inside command-scoped caffeinate -i sh -ec wrappers:
cargo build --locked -p block-launcher --lib
for f in modpack library::pack_tests::create_pack_ long_pack_name_can_be_replaced_without_changing_the_original_descriptor; do cargo test --locked -p block-launcher --lib "$f" > "$Q/$f.log" 2>&1; done
# qa.py and probe.rs: verbatim fenced blocks of those names in gate-attempt-2's appendix, inspected before running.
uv run --offline --no-project "$Q/qa.py"
shasum -a 256 "$Q"/in/* > "$Q/in.sha"
rustc --edition=2024 -L dependency=target/debug/deps --extern block_launcher=target/debug/libblock_launcher.rlib "$Q/probe.rs" -o "$Q/current"
"$Q/current" "$Q" final > "$Q/final.out"
for x in 4380a0b0fe9ae223 dd887ea569ef13e5; do rustc --edition=2024 -L dependency=target/debug/deps --extern block_launcher=target/debug/deps/libblock_launcher-$x.rlib "$Q/probe.rs" -o "$Q/old-$x"; "$Q/old-$x" "$Q" "old-$x-data" > "$Q/$x.out"; done
rustc --edition=2024 -L dependency=target/debug/deps --extern block_launcher=target/debug/libblock_launcher.rlib "$Q/evidence.rs" -o "$Q/additional"
rustc --edition=2024 -L dependency=target/debug/deps --extern block_launcher=target/debug/deps/libblock_launcher-4380a0b0fe9ae223.rlib "$Q/evidence.rs" -o "$Q/prior"
"$Q/additional" facts; "$Q/prior" create-old; "$Q/additional" reopen-old; "$Q/additional" create-new; "$Q/additional" reopen-new
rustc --edition=2024 -L dependency=target/debug/deps --extern block_launcher=target/debug/libblock_launcher.rlib -o "$Q/submit" -   # stdin driver described in receipt 1
"$Q/submit"
bun run /Users/zeithrold/.omo/binary-runtime/5.1.84/plugin/skills/programming/scripts/typescript/check-test-junk.ts crates/block-launcher/src/{modpack/archive/tests.rs,modpack/archive/tests/identity.rs,library/pack_tests.rs,modpack/descriptor.rs}
shasum -a 256 -c "$Q/source.sha"; shasum -a 256 -c "$Q/in.sha"; shasum -a 256 -c "$Q/extra.sha"
```

Build passed. `modpack`: **84 passed**, 0 failed/ignored, 205 filtered (8.83s); `create_pack_`: **4 passed**, 285 filtered (0.05s); manifest-name control **1 passed**, 288 filtered (0.02s). Current linked rlib SHA-256 `5c838949297072b335205c0887900fa9699d5e7318ea030131cb1485a37f61bc` matches the claimed repair build; independently compiled probe `904042295409825194643ab17cad2b494680001021d647b08f77b3122953a8a0`. Additional driver source `3f58ba21215543ede8dd7a5e69df7a764eab29a4aa78cb5438142efb25e25134`. The gate-2 replay transcript hash for final is `2825ce121ccd0ea1787a5e7d07862a6123fd0a605f239151bacf68922d93f207` (inode-dependent).

**Historical-red limit:** the attempt-2 `f17a54…` rlib was not among retained launcher rlibs examined. The older `4380…`/`dd88…` binaries (`888ed4ee…`/`33fcc773…`) demonstrate the category red, but predate the mutable-name regression and reject that create. Both exact failure *inputs and operations* ran independently against final, including `create_pack` and direct readback. The bad-name **historical success** is reported by gate 2 and executor; this run cannot independently attribute that historical output to the missing binary. No reconstructing old sources or substituting a handwritten old descriptor. No native desktop, Windows/Linux, provider fetch, install/launch, power-loss tests, clippy, `just check`, full workspace, or new digest-budget stress run. No claim about the other row-2 lane.

### Nine UltraQA dispositions

| Class | Disposition |
|---|---|
| malformed_input | Both inspection APIs and explicit extraction reject equivalent-path and reserved cases, malformed recognized marker doesn't fall back. |
| prompt_injection | N/A; data files only, no instructions interpreted by an agent or executed. |
| cancel_resume | Locked pre-cancel and staging failure tests passed; canonical alias create → same-operation resume succeeded, edited name rejected without descriptor mutation. No install/recovery claim. |
| stale_state | Small equal-size change rejected before destination; final actual locator reusable, fresh offer distinct. New archive recheck not evidence of persisted content hashes. |
| dirty_worktree | 17 scoped source/manifest checksums and all 21 offered-file checksums verified; all 3 symlink targets unchanged. Scoped diff check clean, staged diff empty; other lanes may change independently. No Git/product writes. |
| hung_or_long_commands | Foreground commands bounded (Cargo 180s, replay 160s, round-trip 100s, create comparison 90s); returned. No service started. |
| flaky_tests | Isolated roots and deterministic ZIPs; independent suite and byte/JSON comparison. No statistical flake claim. |
| misleading_success_output | All 89 focused tests passed; receipt 1 still failed at actual submission. Used filesystem bytes, inode comparisons, fresh library processes and JSON parsing; review Ready is not installed. |
| repeated_interruptions | N/A to immediate archive review/hand-off. No repeated interruption or crash-durability assertion. |

<details><summary>Independent inputs and round-trip observer for replay</summary>

In a fresh `$Q` containing gate-2's generated `in/`, create extra fixtures as follows (ordinary stored ZIPs and fixed `ZipInfo` times):

```sh
uv run --offline --no-project - <<'PYFIX'
from pathlib import Path
from zipfile import ZipFile,ZipInfo
import os,json
p=Path(os.environ['Q'])/'inputs';p.mkdir();profile=('versions/1.20.1/1.20.1.json','{"id":"1.20.1","mainClass":"net.minecraft.client.main.Main"}')
for name, extra in [('vanilla',[]),('excluded',[('mods/.git/HEAD','placeholder')]),('permitted',[('mods/example.jar','unverified')]),('alias-filter',[('modſ/.git/HEAD','placeholder')]),('classes',[('reſourcepackſ/r','r'),('ſhaderpackſ/s','s'),('CONFIG/settings','c'),('ſaves/world/data','w'),('logſ/latest.log','skip'),('CONFIG/ſession.lock','skip'),('aſſets/meta','skip'),('.blocK-notes/memo','skip')])]:
 with ZipFile(p/f'{name}.zip','w') as f:
  for k,v in [profile,('options.txt','settings'),*extra]: f.writestr(ZipInfo(k),v)
PYFIX
```

`evidence.rs` (disposable observer, no copied product source):

```rust
use std::{env,fs,path::PathBuf,sync::Arc};
use block_launcher::{library::Library,storage::Locations,modpack::*,catalog::InstanceConfiguration};
fn main()->Result<(),Box<dyn std::error::Error>>{
 let q=PathBuf::from(env::var("Q")?).canonicalize()?; let mode=env::args().nth(1).unwrap();
 if mode=="facts" {for n in ["vanilla","excluded","permitted","alias-filter","classes"] {let p=q.join(format!("inputs/{n}.zip"));let (i,r)=inspect_with_review(&p)?;assert_eq!(i,inspect(&p)?);let dest=q.join(format!("output-{n}"));extract_overrides(&p,&i,&dest,&Default::default())?;println!("{n}: mc={:?} loader={:?} has_mods={} client={:?} counts={:?} status={:?} overlays={:?}",r.minecraft_version,r.loader,i.has_mods,r.client_mods,r.resources,r.status,match r.overlays{ReviewFact::Known(v)=>v.into_iter().map(|x|x.path).collect::<Vec<_>>(),_=>panic!()});}return Ok(());}
 let legacy=mode.ends_with("old");let root=q.join(if legacy {"roundtrip-old"} else {"roundtrip-new"});fs::create_dir_all(root.join("games"))?;if !root.join("block.toml").exists(){fs::write(root.join("block.toml"),format!("[storage]\nlibrary = {:?}\n",root.join("games").to_str().unwrap()))?;}let locations=Locations::load(&root)?.validate(&root)?;assert_eq!(locations.library(&root),root.join("games"));assert_eq!(locations.cache(&root),root);
 let lib=Library::new(root.clone(),Arc::new(|_|{}),Arc::new(|_|{}))?;let id="10000000-0000-4000-8000-000000000003";let offered=q.join("in").join(if legacy {"clean.zip"} else {"cross.zip"});let desc=root.join("games").join(id).join(".block-pack/pack.json");let label=if legacy {"clean"} else {"cross"};
 if mode.starts_with("create") {let (mut i,r)=inspect_with_review(&offered)?;assert_eq!(r.name,label);let ImportReviewSource::Archive{file,..}=r.source else {panic!()};assert_eq!(file,offered.canonicalize()?);i.select_target("1.21.1".into(),None)?;let cfg=||InstanceConfiguration{name:"My independent instance".into(),..Default::default()};let create=|i:&PackInspection| lib.create_pack(id,&file,i,&PackSelection::default(),cfg(),&Default::default());let v=create(&i)?;assert_eq!(v.name,"My independent instance");assert_eq!(v.resource_directory,root.join("games").join(id));assert_eq!(fs::read(v.resource_directory.join(".block-pack/overrides/config/東京"))?,b"B");let before=fs::read(&desc)?;
 if !legacy {assert_eq!(create(&i)?.id,id);i.name="Replacement".into();let err=create(&i).unwrap_err();println!("edited same-operation resume: {err:#}");assert!(err.to_string().contains("pack name changed"));assert_eq!(fs::read(&desc)?,before);}
 println!("{mode} canonical={} descriptor={} schema text={}",file.display(),desc.display(),String::from_utf8(before)?);
 } else {let before=fs::read(&desc)?;let (i,s)=lib.inspect_pack(&offered,Some(id))?;assert_eq!(i.name,label);assert_eq!(i.minecraft_version.as_deref(),Some("1.21.1"));assert!(s.optional_files.is_empty()&&s.optional_curse_files.is_empty());let snap=lib.catalog().snapshot()?;assert_eq!(snap.instances.len(),1);assert_eq!(snap.instances[0].name,"My independent instance");assert_eq!(fs::read(&desc)?,before);println!("{mode} fresh Library returned source={} instance={} target={:?} choices={s:?} descriptor unchanged",i.name,snap.instances[0].name,i.minecraft_version);}
 Ok(())
}
```
</details>

**Teardown (verified):** Removed only `/tmp/block-archive-gate3.whqcGPCQ`, including generated sources, all fixture/instance trees, probe binaries and logs. `test ! -e "$Q"; test ! -L "$Q"` passed. `ps -p 92322,92324,92406,92809,93045 -o pid=,comm=` returned no rows; no task-path-matching `caffeinate` remained. All observed jobs had returned; no server or watcher started. Shared Cargo cache retained. This report is the sole durable gate write.
