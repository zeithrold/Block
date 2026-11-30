# Row 2 archive producer — independent gate, attempt 2

**recommendation: REJECT. AdversarialVerify: FAIL (archive review/hand-off only, on macOS arm64).** All three specific attempt-1 repros are fixed. The user can now reopen the reviewed file and extract unambiguous content; however, the preview still makes false known-zero claims, and the alias fix regresses the original-name check at the existing public creation boundary. Neither finding depends on a remote provider or an unfinished directory/UI implementation.

**originalIntent:** `.omo/plans/add-game-native-parity.md:95–102`: show what the selected local source actually contains, separately from what the user chooses for the new instance. **desiredOutcome:** an accurate review of permitted, normalized destinations; honest known/unknown/NA facts; original identity preserved through local hand-off; four existing format gates intact; no source writes. **userOutcomeReview:** normal archives and the requested repaired edge cases work. The two blockers below were observed in real returned facts or persisted schema-1 data, not inferred from test counts. Criterion IDs below label clauses of the row, not new requirements. No verdict on directory import, the native UI, installation, or row 2 as a whole.

## Blockers

| violatedCriterion | Observation and recheck | evidencePointer |
|---|---|---|
| **2-FACTS — accurate classified resources and unknown ≠ zero** | The public Modrinth review for `category.mrpack` says `saves: 0` and `client_mods: Known(0)`. The extracted `saves/World/level.dat` actually reads `world`, and `mods/sample.jar` reads `unknown` (unverified inert bytes). These are the **same inodes** as the ZIP spellings `ſaves/World/level.dat` (58269022) and `modſ/sample.jar` (58269019); no ASCII duplicate is present. The repair already treats long-s as `s` for collision detection, but the counter uses ASCII lowercase on the original spelling. An accepted review must count **one save file** and must not assert zero client mods for this unverified mod destination; preserve the original overlay spellings. This defect is also present in the previous binary; the current row explicitly promises those facts. | `crates/block-launcher/src/modpack/archive/overlay_review.rs:104–125` versus `archive/paths.rs:7–25` in the same module. See **Public receipts A**, fixture SHA-256 `46187d457ca2bcb7985a8af50214fb0323bd960a586159d98611e72e5c170c53`. |
| **2-SOURCE — original source name separate from editable instance settings; preserve existing caller check** | No symlink or move is needed: inspect `clean.zip`, select a target, set its public `PackInspection.name` to `Changed by caller`, pass the *same unchanged file* and a separate `InstanceConfiguration.name = "My instance"` to `Library::create_pack`. Previously the call rejected the changed inspection and published no operation directory. Now it succeeds and schema-1 `pack.json.name` is **`Changed by caller`**, not the reviewed source label `clean`. Revalidation uses the editable name as its own expected source name, making equality on that field self-confirming. Preserve the **offered** Plain label independently of both the mutable field and the reopening locator; reject a changed source label or persist the original one. Keep both successful alias cases. This is an API/storage regression, not a claim the native rename control mutates this field. | `crates/block-launcher/src/modpack/{archive.rs:410–429,mod.rs:44–58,descriptor.rs:95–104,264–290}`, `crates/block-launcher/src/library.rs:193–209`; **Public receipts B**, file SHA-256 `fac2406951006258b0eab472a42e9f7098f56aa3f618a9f799ac5ad519d9a54b`. |

### Public receipts A / B

**A.** Both inspection entrypoints succeeded with equal `PackInspection`. The report listed both paths and their correct digests. After public extraction:

```text
category.mrpack: Ready mods=Known(0) resources=Known(ResourceCounts { resource_packs: 0, shader_packs: 0, configs: 0, saves: 0 })
modſ/sample.jar         7 B  b23a6a8439c0dde5515893e7c90c1e3233b8616e634470f20dc4928bcf3609bc
ſaves/World/level.dat   5 B  486ea46224d1bb4fb680f34f7c9ad96a8f24ec88be73ea8e5a6c65260e9cb8a7
fs mods/sample.jar "unknown" ino=58269019 == raw modſ/sample.jar ino=58269019
fs saves/World/level.dat "world" ino=58269022 == raw ſaves/World/level.dat ino=58269022
```

Confirmed separately with `stat -f '%i %N' "$Q"/green/category.mrpack/{mods/sample.jar,modſ/sample.jar,saves/World/level.dat,ſaves/World/level.dat}`. The assertion concerns the real host and the application's own comparison rule, not whether every filesystem aliases the names.

**B.** Both binaries first returned `Plain`, source name `clean`, MC and loader `Unknown`, `NeedsTarget`; after choosing `1.21.1`/Vanilla only the draft was Ready. Both extracted the same two files before the name edit. In separate fresh private libraries, same caller/program and archive:

```text
prior:   create rejected: pack metadata changed; inspect it again (manifest or overlay content differs)
         red/state/games/10000000-0000-4000-8000-000000000002 absent
current: green/state/games/10000000-0000-4000-8000-000000000002/.block-pack/pack.json
         { "schema_version": 1, "format": "plain", "name": "Changed by caller", ... }
```

The descriptor was independently reopened and its name parsed with Python. This is not a complaint that Rust allows mutation of a local copy: the stored original identity actually changed. The `.zip` bytes and original review did not.

## Rechecked behavior

| Case | Prior binary → current public observable result |
|---|---|
| Ambiguous leaf `München` / `Mu\u0308nchen`; same differently-spelled implicit parent with children `x`/`y` | Prior leaf preview counted 2 but wrote only `B`; prior parent merged to one directory. Now both inspection APIs reject both ZIPs with `pack paths have equivalent spellings`; explicit `extract_overrides` using an accepted inspection and these replacement bytes gives the same error **before creating the destination**. Same result for different spellings projected from two Modrinth layers. |
| Distinct Unicode | Clean Plain retained **two** reviewed configs, sizes 1/1, hashes of `A`/`B`; real readback `config/München=A`, `config/東京=B`, no rewritten names. |
| Exact client/base/declaration | Wrapped `layers.mrpack`: client `config/München=client` stored *before* base `=base`; optional declaration also names the exact destination. One reviewed config and one effective overlay, 6 bytes, SHA-256 `948fe603f61dc036b5c596dc09fe3ce3f3d30dc90f024c85f3c82db2ccab679d`, exactly one config on disk with those bytes. Server layer absent. Other required declaration counted in resource packs; selecting it explicitly rejected, optional selection allowed. |
| Accepted alias, same/different extension | `same.zip → clean.zip` and `cross.zip → actual.mrpack` retain labels `same`/`cross`; `Archive.file` equal to the canonical target each time. Previous binary failed both canonical extractions; repaired binary extracted unchanged `A` and `B` via **both offered and returned** paths. Fresh `actual.mrpack` and `fresh.mrpack → clean.zip` correctly fail both inspections: `Modrinth pack metadata is missing`. |
| Unselected reserved declaration, persisted validation | `reserved.mrpack` previously reported Ready; now `.BLOCK-notes/readme` rejected by both inspection APIs and explicit extraction, no destination. `nested.mrpack` containing `config/.block-notes.txt` was Ready, created a real local instance, and reselected with empty optional selection. Schema-1 persisted `required:false, selected:false`. In the private derived descriptor only, replacing that nested path with the very same root-reserved name caused `Library::inspect_pack` to fail during descriptor load: `pack metadata is invalid: pack declares a file reserved for launcher or credential data`, not a later archive mismatch. The unmodified source was never patched. |
| Format/draft controls | CF optional-only 1/2: Ready initially, `UnverifiedSelectedFiles` on selection, unclassifiable counts Unknown; extracted `config/c=cf`. Prism: MC 1.21.1, known Vanilla, Ready, one config; read back `config/p=prism`. Broken CF marker with real Plain config rejected, no fallback. Successful sources had no guessed publication and archive isolation N/A. |
| Stale and external consumers | Same-sized 1-byte replacement `A→Z` with same paths rejected (`inspect it again`), no destination. Three **external owner** `library::pack_tests::create_pack_` tests and `long_pack_name_can_be_replaced_without_changing_the_original_descriptor` passed. The latter uses a **manifest** name and the actual instance-name setting: it does not cover Plain provenance (B). `Library::inspect_pack`/`install_pack` freshly inspect a newly supplied path; canonical extraction is not proof a new `.mrpack` offer can bypass its gate, nor a full install/restart guarantee. |

## Artifacts and commands

- Original row, archive subcriterion, initial gate and repair artifact read in full: `.omo/plans/add-game-native-parity.md:95–102`, `.omo/evidence/add-game-native-parity/{task-2-archive-gate.md,task-2-archive-repair.md}`. Also checked `task-2-archive-claim.md`, `wave1-baseline.txt`, `docs/modpack-import.md` (original versus instance name, four gates). Scoped production/test files: `crates/block-launcher/src/modpack/{archive.rs,archive/{paths,overlay_review,tests}.rs,archive/tests/identity.rs,descriptor.rs,mrpack.rs,mod.rs,review.rs}`. Followed Plain naming and root detection, `game_import/filtering.rs`, descriptor store/load, `library.rs`, `library/pack_tests.rs`, `storage::Locations` and existing UI consumers in `crates/block-ui/src/games/modpack_import.rs`. UI source inspection only. No additional checkout/source copy.
- Existing main at `97f62126e1513c2399c0ab9224a63db456d20f25`; `GIT_MASTER=1 git status --short`, `GIT_MASTER=1 git diff HEAD -- Cargo.lock crates/block-launcher/Cargo.toml crates/block-launcher/src/modpack`, plus full reads of untracked Rust files. Lockfile diff is **one insertion**: `"icu_normalizer"` in block-launcher's dependency list. Launcher manifest adds only `icu_normalizer = { version = "2.4.0", default-features = false, features = ["compiled_data"] }`. `CARGO_NET_OFFLINE=true cargo tree --locked --offline -p block-launcher -i icu_normalizer` resolved **2.4.0**, now reached both directly and via the existing `idna_adapter 1.2.2`. No new package record, version/checksum/source changes or other edge updates. Scoped diff check clean; scoped index empty.
- `.omo/evidence/ulw` absent. JS eval of SDK status via `node --input-type=module -e 'const env=k=>process.env[k],print=console.log; const { agentToolkit } = await import(`${env("OMO_AGENT_TOOLKIT_SDK_ROOT")}/sdk.js`); const s = await agentToolkit.status(); print(s.result?.currentAttemptDir);'` printed `undefined`; used the explicitly assigned subgate path.
- Local Darwin 27 arm64, Cargo 1.99.0. `Q=/tmp/block-archive-gate2.PtAfeKzI`; shared existing target, `CARGO_NET_OFFLINE=true TMPDIR="$Q"`, task-bound `caffeinate -i sh -ec '…'`. Commands below are the arguments run inside the bounded shells (170 s build/test, 130 s A/B, 100 s consumer tests):

```sh
cargo build --locked -p block-launcher --lib
cargo test --locked -p block-launcher --lib modpack > "$Q/suite" 2>&1
cargo test --locked -p block-launcher --lib library::pack_tests::create_pack_
cargo test --locked -p block-launcher --lib long_pack_name_can_be_replaced_without_changing_the_original_descriptor
uv run --offline --no-project "$Q/qa.py"
shasum -a 256 "$Q"/in/* > "$Q/before"
rustc --edition=2024 -L dependency=target/debug/deps --extern block_launcher=target/debug/libblock_launcher.rlib "$Q/probe.rs" -o "$Q/now"
"$Q/now" "$Q" green > "$Q/green.out"
rustc --edition=2024 -L dependency=target/debug/deps --extern block_launcher=target/debug/deps/libblock_launcher-5111421781a58ac1.rlib "$Q/probe.rs" -o "$Q/old"
"$Q/old" "$Q" red > "$Q/red.out"
shasum -a 256 "$Q"/in/* > "$Q/after"; diff -u "$Q/before" "$Q/after"
```

Build passed. Row suite: **82 passed, 0 failed, 0 ignored, 200 filtered**, 8.89 s. Consumer groups: **3/3** and **1/1**. Driver SHA-256 current `df482ec7ea5dd4986115a99b22a688c8514a83ea8b225973e1d9838d67b4007a`, prior `9d6c594862abc4e154e981b5615f6236f8de9f56da8272151606f3b4162ae6ad`. Linked current rlib `f17a54baa246f3c4f9c824c849a2716ea8d8cac5d83077689eae5dde7378459e`, prior `7b2496aa93b2d4663e960f5fb586af5598b6af41df4f04f2628faa659e7f9b26`, exact matches for repair and first-gate receipts. Prior results are from the retained **binary**, not a checkout or a new build of old sources. All 16 offered-path whole-file digests matched before/after (diff exit 0); all three `readlink` targets remained unchanged. Sources, QA program, and digest map below for replay. `green.out` SHA-256 `9bb3601dff7874ceaf8d504b97a7f35912fab9014fe9c58db9245adb3117372c`; `red.out` `93b33bbe3eef10501941d1c3c97e420a3f3089f93e8d151bf993fbb92064c6a3` (includes host-specific inodes).

## Programming / remove-ai-slops check

Read installed `programming` and `remove-ai-slops`, Rust language and testing authoring/junk criteria. Directly checked the tracked diffs and new producer/tests; `bun run <programming>/scripts/typescript/check-test-junk.ts crates/block-launcher/src/modpack/archive/tests.rs crates/block-launcher/src/modpack/archive/tests/identity.rs crates/block-launcher/src/modpack/descriptor.rs` reported **no findings**.

- **Retain:** precedence test asserts actual effective digest/real extraction; stale test changes same-length bytes; alias test checks both locators and a negative fresh offer; equivalent-destination test contrasts a real positive control with leaf and parent rejection; reserved test compares an ordinary nested destination with two distinct invalid forms. Additional cross-layer rows in the conflict test and equivalent-declarations row in the stored JSON test target different boundaries. No removed assertions, deletion-only/change-certificate tests, mocks, source greps, output-derived expectations, implementation mirrors, or proven duplicate/useless suites. One weakness: the changed-archive extraction `.is_err()` in `identity.rs` could be an ordinary stale mismatch; the independent runs above checked the actual reason. No mutation of shared production code or new permanent tests.
- Portable comparison is warranted for raw ZIP paths, projected destinations and persisted declarations. It does not need a second extraction engine. The **same decision is not used for classification** (A). Plain revalidation **uses the public claim as the oracle** (B); this is false confidence despite a full-struct equality check. `mrpack::files` path syntax validation, `declaration`/`record`, and declaration reinsertion for the union repeat some checks; the union itself is necessary. No alternate format parser or wholesale filename rewriting needed. These maintenance observations are not extra blockers.
- Nonblank/noncomment count using skill's `awk`: archive 413, paths 83, overlay_review 180, archive/tests 423, identity tests 87, descriptor 938, mrpack 622, mod 166, review 63. Existing oversized owners are notes, not row-2 rejection criteria. The repair report discusses sizing, real output assertions, mocks/change certificates/test-only seams, and duplicate parser/normalization decisions. **No separate row-2 code-review artifact or row-specific notepad supplied or present in `.omo`; no explicit full second-review overfit ledger.** First gate covered skill perspectives on an earlier diff. Neither substitutes for this pass; missing paperwork is not a product blocker.

## Nine UltraQA classes and limits

| Class | Disposition |
|---|---|
| malformed_input | Both entrypoints and explicit extraction reject canonical collisions and the optional reserved destination. Four format controls and broken recognized marker exercised. |
| prompt_injection | N/A — parser treats archive content as data. No payload executed. |
| cancel_resume | Existing pre-cancel/staging and real library cancel/retry/same-operation tests passed. No mid-hash interruption or restart guarantee inferred. |
| stale_state | Bounded 1-byte replacement rejected before destination; A/B exposed loss of Plain name revalidation. Accepted alias and new offer tested separately. No generation guarantee outside hash budgets. |
| dirty_worktree | Read-only Git; hashed Cargo.lock, launcher manifest and all nine changed archive Rust files before/after. No edits/staging of other lanes, no claim over their concurrent activity. |
| hung_or_long_commands | All suites, both binaries and command-bound inhibitors returned within deadlines. No background service/watcher. |
| flaky_tests | Independent current 82-test run; deterministic stored ZIPs and separate prior/current roots, real byte readback. Not a stress or statistical flake campaign. |
| misleading_success_output | 82 green tests **plus** four consumer checks coexist with both failures. Compared DTOs to filesystem bytes/inodes, and independent schema-1 readback; Ready is not installed. |
| repeated_interruptions | N/A to this snapshot/hand-off recheck; no repeated power-loss or recovery claim. |

**Evidence gaps:** no directory producer, actual native UI, cross-host run, provider fetch, install/launch, full `just check`, clippy, or full workspace suite. Did not re-run attempt 1's 32 MiB/256 MiB budget exhaustion probes; budgeting code inspected, over-budget digests explicitly unknown. No repo mutation run and no verdict on unrelated paths or entire row. The consolidated row-2 evidence is not due from this lane. All QA paths/processes disposable; cleanup receipt follows replay material.

## Reproducibility appendix

<details><summary>before</summary>

```text
fac2406951006258b0eab472a42e9f7098f56aa3f618a9f799ac5ad519d9a54b  /tmp/block-archive-gate2.PtAfeKzI/in/actual.mrpack
33d8240331430c9667e1b198a20b40a795ff33768a487045091412904be9da55  /tmp/block-archive-gate2.PtAfeKzI/in/bad.zip
46187d457ca2bcb7985a8af50214fb0323bd960a586159d98611e72e5c170c53  /tmp/block-archive-gate2.PtAfeKzI/in/category.mrpack
2bafd80e0f06699e5d0a0627eb099322e150478818335ba9838e53c6b6b4f7bc  /tmp/block-archive-gate2.PtAfeKzI/in/cf.zip
ba3f32c6d70ec88ecac3b6d2d983da43017c2954414540097f4080192e8d1b5b  /tmp/block-archive-gate2.PtAfeKzI/in/changed.zip
fac2406951006258b0eab472a42e9f7098f56aa3f618a9f799ac5ad519d9a54b  /tmp/block-archive-gate2.PtAfeKzI/in/clean.zip
fac2406951006258b0eab472a42e9f7098f56aa3f618a9f799ac5ad519d9a54b  /tmp/block-archive-gate2.PtAfeKzI/in/cross.zip
4c37d8e4e499154269e2ac14255683d91ecd47a379e9073a63e3278729f26ca1  /tmp/block-archive-gate2.PtAfeKzI/in/crosslayer.mrpack
fac2406951006258b0eab472a42e9f7098f56aa3f618a9f799ac5ad519d9a54b  /tmp/block-archive-gate2.PtAfeKzI/in/fresh.mrpack
b9509e5e2ae2c19ef62e418b27e69c4d131c9fab13f45145e3c8bf8d961a2312  /tmp/block-archive-gate2.PtAfeKzI/in/layers.mrpack
de6d0d2297f9f7589f94c40e977a10482fac6b840a10d2c3cdec523dc947cdcb  /tmp/block-archive-gate2.PtAfeKzI/in/leaf.zip
34aaf02cf96c9535912f42ddea515cc0a8d915d308684933900ba4ea94f08251  /tmp/block-archive-gate2.PtAfeKzI/in/nested.mrpack
793783d36195764088fd5fe6242c0fd2d599a3af872d90811840ed0d9d2cc5b6  /tmp/block-archive-gate2.PtAfeKzI/in/parent.zip
aa3145ff9b7cb03b78ff81ceeb2a5ab65eea854d68561e2a904108b2fdf434c2  /tmp/block-archive-gate2.PtAfeKzI/in/prism.zip
196b6e4f70436c621a7e1ef95a83fe664932b36e0a7550c999470f3baede01d5  /tmp/block-archive-gate2.PtAfeKzI/in/reserved.mrpack
fac2406951006258b0eab472a42e9f7098f56aa3f618a9f799ac5ad519d9a54b  /tmp/block-archive-gate2.PtAfeKzI/in/same.zip
```
</details>

<details><summary>qa.py</summary>

```python
# /// script
# requires-python = ">=3.11"
# dependencies = []
# ///
from pathlib import Path
import json,hashlib,zipfile
q=Path(__file__).parent
p=q/'in'; p.mkdir()
def pack(n, entries):
    with zipfile.ZipFile(p/n,'w') as z:
        for name,data in entries: z.writestr(zipfile.ZipInfo(name),data)
def decl(path,side):
    return dict(path=path, fileSize=1, hashes={alg:hashlib.new(alg,b'D').hexdigest() for alg in ('sha1','sha512')},downloads=['https://fixture.invalid/unfetched'],env={'client':side})
def mr(n,files,entries=()):
    doc=dict(formatVersion=1,name='Review gate',versionId='r1',game='minecraft',dependencies={'minecraft':'1.20.1'},files=files)
    pack(n,[('w/modrinth.index.json',json.dumps(doc)),*[(f'w/{name}',data) for name,data in entries]])
pack('leaf.zip',[('config/München','A'),('config/Mu\u0308nchen','B')]);pack('parent.zip',[('config/München/x','A'),('config/Mu\u0308nchen/y','B')]);pack('clean.zip',[('config/München','A'),('config/東京','B')]);pack('actual.mrpack',[('config/München','A'),('config/東京','B')]);(p/'same.zip').symlink_to('clean.zip');(p/'cross.zip').symlink_to('actual.mrpack');(p/'fresh.mrpack').symlink_to('clean.zip')
mr('layers.mrpack',[decl('config/München','optional'),decl('resourcepacks/D','required')],[('client-overrides/config/München','client'),('overrides/config/München','base'),('server-overrides/config/s','server')]);mr('reserved.mrpack',[decl('.BLOCK-notes/readme','optional')]);mr('nested.mrpack',[decl('config/.block-notes.txt','optional')]);mr('category.mrpack',[],[('overrides/modſ/sample.jar','unknown'),('overrides/ſaves/World/level.dat','world')]);mr('crosslayer.mrpack',[],[('client-overrides/config/München','A'),('overrides/config/Mu\u0308nchen','B')]);pack('changed.zip',[('config/München','Z'),('config/東京','B')]);pack('bad.zip',[('manifest.json','{'),('config/value','A')]);pack('prism.zip',[('mmc-pack.json',json.dumps({'formatVersion':1,'components':[{'uid':'net.minecraft','version':'1.21.1'}]})),('instance.cfg','[General]\nname=Local Prism\n'),('minecraft/config/p','prism')]);pack('cf.zip',[('manifest.json',json.dumps(dict(manifestType='minecraftModpack',manifestVersion=1,name='CF fixture',minecraft={'version':'1.20.1'},files=[dict(projectID=1,fileID=2,required=False)]))),('overrides/config/c','cf')]);
```
</details>

<details><summary>probe.rs</summary>

```rust
use block_launcher::{modpack::*,library::Library,catalog::InstanceConfiguration,storage::Locations};
use std::{env,fs,path::{Path,PathBuf},sync::Arc,os::unix::fs::MetadataExt};
fn run(p:&Path, i:&PackInspection, d:&Path){let x=extract_overrides(p,i,d,&Default::default());println!("  extract {} => {x:?}; exists={}",d.file_name().unwrap().to_string_lossy(),d.exists());if x.is_ok(){walk(d,d);}}
fn walk(d:&Path,root:&Path){let mut items=fs::read_dir(d).unwrap().map(|x|x.unwrap().path()).collect::<Vec<_>>();items.sort();for p in items{if p.is_dir(){walk(&p,root)}else{println!("    {}: {:?}",p.strip_prefix(root).unwrap().display(),String::from_utf8_lossy(&fs::read(&p).unwrap()));}}}
fn main()->Result<(),Box<dyn std::error::Error>>{let q=PathBuf::from(env::args_os().nth(1).unwrap()).canonicalize()?;let src=q.join("in");let d=q.join(env::args().nth(2).unwrap());fs::create_dir_all(&d)?;let root=d.join("state");fs::create_dir_all(&root)?;fs::create_dir_all(root.join("games"))?;fs::write(root.join("block.toml"),format!("[storage]\nlibrary = {:?}\n",root.join("games").to_str().unwrap()))?;let l=Locations::load(&root)?.validate(&root)?;assert_eq!(l.library(&root),root.join("games"));assert_eq!(l.cache(&root),root);let lib=Library::new(root,Arc::new(|_|{}),Arc::new(|_|{}))?;let clean=inspect(&src.join("clean.zip"))?;
for name in ["leaf.zip","parent.zip","clean.zip","same.zip","cross.zip","actual.mrpack","fresh.mrpack","layers.mrpack","crosslayer.mrpack","nested.mrpack","reserved.mrpack","category.mrpack","cf.zip","prism.zip","bad.zip"]{let p=src.join(name);let legacy=inspect(&p);let pair=inspect_with_review(&p);assert_eq!(legacy.is_ok(),pair.is_ok());let (mut i,r)=match pair{Ok(v)=>v,Err(e)=>{println!("{name} rejected: {e:#}"); if ["leaf.zip","parent.zip","crosslayer.mrpack","reserved.mrpack"].contains(&name){run(&p,&clean,&d.join(name));}continue;}};assert_eq!(i,legacy?);let ImportReviewSource::Archive{file,..}=&r.source else {panic!()};assert_eq!(*file,p.canonicalize()?);println!("{name}: {:?} {:?} {} locator={} status={:?} mods={:?} resources={:?} isolation={:?} pub={:?} target={:?}/{:?}",i.format,r.source_version,r.name,file.file_name().unwrap().to_string_lossy(),r.status,r.client_mods,r.resources,r.isolation,r.publication,r.minecraft_version,r.loader);if let ReviewFact::Known(v)=r.overlays{for f in v{println!("  {} {} {}",f.path,f.size,match f.sha256{ReviewFact::Known(h)=>h.to_string(),_=>"Unknown".to_string()});}}for dep in r.dependencies{let mut s=PackSelection::default();match dep.id{ReviewDependencyId::DigestPinnedDestination(p)=>{s.optional_files.insert(p);}, ReviewDependencyId::CurseForge{project_id,file_id}=>{s.optional_curse_files.insert((project_id,file_id));}}println!("  required={} toggle={:?}",dep.required,i.review_status(&s));}
if i.format==PackFormat::Plain{i.select_target("1.21.1".into(),None)?;println!("  draft={:?} original status={:?}",i.review_status(&Default::default()),r.status);}run(&p,&i,&d.join(name)); if name=="same.zip"||name=="cross.zip"{run(file,&i,&d.join(format!("canonical-{name}")));} if name=="category.mrpack"{for (a,b) in [("mods/sample.jar","modſ/sample.jar"),("saves/World/level.dat","ſaves/World/level.dat")]{let ap=d.join(name).join(a);let bp=d.join(name).join(b);println!("  fs {} {:?} ino={} == raw {} ino={}",a,fs::read_to_string(&ap)?,ap.metadata()?.ino(),b,bp.metadata()?.ino());}}
if name=="nested.mrpack"||name=="clean.zip" {let id=if name=="nested.mrpack"{"10000000-0000-4000-8000-000000000001"}else{"10000000-0000-4000-8000-000000000002"};if name=="clean.zip"{i.name="Changed by caller".into();}let staged=lib.create_pack(id,&p,&i,&Default::default(),InstanceConfiguration{name:"My instance".into(),..Default::default()},&Default::default());match staged{Err(e)=>println!("  create rejected: {e:#}"),Ok(inst)=>{assert!(inst.resource_directory.starts_with(d.join("state/games")));let desc=inst.resource_directory.join(".block-pack/pack.json");let doc=fs::read_to_string(&desc)?;println!("  persisted: {doc}");if name=="nested.mrpack"{let (_,sel)=lib.inspect_pack(&p,Some(id))?;assert!(sel.optional_files.is_empty());let altered=doc.replace("config/.block-notes.txt",".BLOCK-notes/readme");assert_ne!(altered,doc);fs::write(desc,altered)?;println!("  stored reserved => {}",match lib.inspect_pack(&p,Some(id)){Err(e)=>format!("{e:#}"),Ok(_)=>"OK".into()});}}}}
}run(&src.join("changed.zip"),&clean,&d.join("stale"));Ok(())}
```
</details>

**Teardown verified:** All 11 scoped file hash checks were OK and the final source digest map matched. Removed `/tmp/block-archive-gate2.PtAfeKzI`; both `test ! -e` and `test ! -L` succeeded. `ps -p 89328,89330,89668,89669,89674,89675 -o pid=,comm=` returned no rows. No servers or watchers were started. Shared build cache retained; this report is the only durable gate write.
