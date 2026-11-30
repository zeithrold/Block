# Row 2 final gate — archive producer only

**recommendation: REJECT (archive core).** Row 2 remains open; this is not a verdict on the unfinished directory producer or later UI/installation work. On this macOS arm64 checkout all 79 focused tests passed, but the review can promise two effective files where extraction produces only one. An unchanged source can also fail extraction when the caller uses the archive path supplied by the new review.

**originalIntent:** Row 2 of `.omo/plans/add-game-native-parity.md:95–101` (GAP-2 / IS-2): let a player see evidence about the actual local source, separately from changeable instance settings, without modifying that source. **desiredOutcome:** a common read-only source-facts contract that preserves the four format gates, reports only permitted, normalized effective content, distinguishes unknown/zero/N/A, and exposes honest import status and required/optional declarations. **userOutcomeReview:** ordinary local archives have a usable data preview. The path identity and preflight discrepancies below are visible at the public boundary; a green parser suite is insufficient to release this producer as accurate. The IDs below label specific clauses of row 2, not additional product requirements.

## Blockers

| violatedCriterion | Observation and acceptance for recheck | evidencePointer |
|---|---|---|
| **2-NORMALIZED — deduplicate by normalized destination; summarize effective overlays** | A Plain ZIP contains `config/caf\u00e9.cfg` (5 bytes, `first`) and `config/cafe\u0301.cfg` (4 bytes, `last`). Review reported **2 configs, 2 hashes** and the edited draft was Ready. Extraction returned success, but the destination directory contained **1 file**, inode 58243492, contents `last`. The first reviewed bytes do not exist there. The traversal lowercases keys, but these spellings stay distinct; the review stores raw strings, not identities under the destination's naming rules. Reject an ambiguous same-layer collision or prove a single intentional winner end to end; do not report both as effective. | `crates/block-launcher/src/modpack/archive.rs:103–134,389–415,489–500`; `archive/overlay_review.rs:86–125` under the same module. Probe `unicode.zip`, SHA-256 `47f539960cbc6796a5fd40299c68c8eb2fb649a45258cf76f9a6346ef00be778`; exact command/receipt below. |
| **2-SOURCE — actual archive file and review-to-extraction compatibility** | `offered.zip` was a symlink to `plain.zip`. Both public inspections accepted it. The DTO named the source `…/in/plain.zip`; extraction using the original `offered.zip` succeeded. Passing the DTO's own `Archive.file` with the **same inspection and selection** to `extract_overrides` returned “pack metadata changed; inspect it again”, with identical bytes. Inspection derives the Plain name `offered` from the offered stem; extraction re-derives `plain` from the returned path and compares the entire inspection. The public handoff needs a usable source identity while preserving the offered extension gate (the `.mrpack` alias of these same bytes was correctly rejected). Existing callers retaining the offered path are **not** shown to regress. | `crates/block-launcher/src/modpack/archive.rs:313–323,434–449,469–484`; `plain.rs:61–76`; `offered.zip`, `plain.zip` and `offered.mrpack` all SHA-256 `3bb1b5acc8bc915b9992f3e4111f62e9d2b2ff6ae833a70287f8df3d4166bae1`; paired calls in appendix. |
| **2-PERMITTED — only permitted destinations; report importability/reason** | Code trace (not a runtime staging test): the Modrinth declaration loop accepts portable paths using `excluded` and `record_path`; only the *overlay* loop has the general reserved `.block-` prefix check. A benign declared name such as `.block-notes.txt` passes those two declaration checks. The new DTO includes it as a dependency, and a fixed-target review without missing IDs reports Ready, even though the schema-1 descriptor rejects **every** such declaration, selected or not. This is a deterministic local submission veto, not a download/launch failure or a future provider requirement. Align inspect/preflight with the existing descriptor rule. | `crates/block-launcher/src/modpack/{mrpack.rs:167–203,archive.rs:389–415,archive/overlay_review.rs:155–176,mod.rs:128–145,descriptor.rs:138–141,213–215,442–453}`; `crates/block-launcher/src/game_import/filtering.rs:1–49`. |

## Verification and checked artifacts

- Existing checkout only, `main` at `04e1477e3192c7d7ce0cbf850025284140461d0b`, unrelated dirty work preserved. Reviewed the full plan row, `.omo/evidence/add-game-native-parity/{task-2-archive-claim.md,wave1-baseline.txt}`, `.omo/boulder.json`, tracked `GIT_MASTER=1 git diff HEAD -- crates/block-launcher/src/modpack` plus full untracked `review.rs` and `archive/overlay_review.rs`. Other scoped files: `archive.rs`, `archive/tests.rs`, `descriptor.rs`, `mod.rs`. Followed the existing format owners `modpack/{mrpack,curseforge,prism,plain}.rs`, `game_import/filtering.rs`, `library.rs:103–145,156–225,257–287` and `modpack/prepare.rs:18–40,89–100`. `scripts/modpack-fixtures.py` is the claimant's fixture generator, **not** the generator used for this gate.
- `node --input-type=module -e 'const env=k=>process.env[k],print=console.log; const { agentToolkit } = await import(`${env("OMO_AGENT_TOOLKIT_SDK_ROOT")}/sdk.js`); const s = await agentToolkit.status(); print(s.result?.currentAttemptDir);'` printed `undefined`. No `.omo/evidence/ulw`; used the explicit subgate path in the assignment. No separate row-2 code-review artifact or row-specific notepad supplied/found in the plan evidence area. The claim contains manual QA, junk-check and sizing comments, **not** an explicit second programming/remove-ai-slops review covering all requested overfit classes. That process gap is not used as a product blocker.
- Re-ran `TMPDIR="$Q" CARGO_NET_OFFLINE=true caffeinate -i sh -c '… cargo test --locked -p block-launcher --lib modpack > "$TMPDIR/test.log" 2>&1; …'` in the existing shared Cargo target: **79 passed; 0 failed, 0 ignored; 200 filtered out; 8.88 s**. The surviving independent baseline was 78 tests on an older tree, not validation of the added test. Did not re-run row 7. Real ZIP archive tests cover the changed precedence/stale contracts, malformed/ambiguous gates, pre-cancel and staging retry; descriptor tests check required-by-default and ID-only blocking. Did not run full `just check`, UI, network, cross-platform, launcher install or launch. No red mutation of shared product files; did not independently replay the executor’s pre-fix red result.
- Independent deterministic ZIPs generated from inert bytes in `Q=/tmp/block-archive-gate.PQAW1gjP` (full disposable input programs below). `uv run --offline --no-project "$Q/make.py"`; `rustc --edition=2024 -L dependency=target/debug/deps --extern block_launcher=target/debug/libblock_launcher.rlib "$Q/probe.rs" -o "$Q/probe"`; `shasum -a 256 "$Q"/in/* > "$Q/before"`; `"$Q/probe" "$Q" > "$Q/output"`; `shasum -a 256 "$Q"/in/* > "$Q/after"`; `diff -u "$Q/before" "$Q/after"` exit 0. Scoped rlib dated after archive sources; rlib SHA-256 `7b2496aa93b2d4663e960f5fb586af5598b6af41df4f04f2628faa659e7f9b26`, probe `0680a7def5748f7fdf6902798f3cd84ffa5c8ddab0ee5fd19c8ffc79c4fe2e60`. No HTTP server or calls; download declaration only. All returned old/new inspection values compared equal on each successful offered path. Extracted only to owned disposable siblings, never back into the source set.

| Input | Observed source facts, selection and file outcome |
|---|---|
| Wrapped `layer.mrpack` | Modrinth `Gate MR`, `v0`, MC 1.20.1 / Fabric 0.16.10. Known 0 client mods; (resource packs, shaders, configs, saves) = (1,1,1,0). Required declared `config/a` also occurs in base/client; counted once. Its client bytes `client`, hash `948fe603…`, match extracted file; base hash `cae66217…` differs even though the base entry was written **later** in the ZIP. Second overlay `resourcepacks/r`; shader optional declaration counted as a source fact even when off; server-only mod/overlay omitted. Required toggle rejected, optional allowed, Ready. |
| `optional.zip` / `required.zip` | CF `Gate CF`, MC 1.20.1, known Vanilla. Unclassified IDs → resources/mods Unknown, overlays known empty. Optional-only 9/10: Ready by default, UnverifiedSelectedFiles when selected; required-only 9/10: blocked by default and toggle rejected. Unknown ID (1,2) rejected on every successful archive. Source status precedes draft changes. |
| `prism.zip` | `Gate Prism`, MC 1.21.1 known Vanilla, Ready, 0 mods, one save file; no pack version or publication claimed. |
| `plain.zip` | No author; name `plain`, MC/loader Unknown, unverified JAR does not become one mod. One config, two overlays; excluded log absent from review and extraction. Choosing 1.21.4/Vanilla made only the draft Ready, source stayed NeedsTarget. |
| `bad.zip` / `offered.mrpack` | Invalid CF `manifest.json` plus valid Plain `config/c`: `Invalid CurseForge modpack manifest: EOF ...`; no Plain fallback. Wrong offered extension: `Modrinth pack metadata is missing`. |
| All accepted archives | `ImportReview` is one URL-free owned snapshot, `ImportReviewSource::Archive{format,file}` (directory variant available), distinct from `PackInspection`/`PackSelection`. `publication=Unknown`, `isolation=NotApplicable`; no guessed author, project or pack link. It does not enforce immutable Rust bindings for callers; editing a returned owned DTO cannot write the source. Directory producer/actual reference N/A overlay handoff not proved here. |

**Bounds and stale evidence.** `archive/overlay_review.rs:19–79` budgets streamed uncompressed bytes (64 KiB buffer, bounded `take`), in sorted archive-path order; per-file maximum 32 MiB and cumulative 256 MiB. This is **not** a whole-archive work, extraction-size, or generation bound. `uv run --offline --no-project "$Q/total.py"`; compiled `total.rs` with the same rustc arguments and `-o "$Q/total"`; `"$Q/total" "$Q"/total-*.zip > "$Q/total.out"`. In both opposite record orders, eight 33,554,432-byte zero files (`config/0`…`7`) each had SHA-256 `83ee47245398adee79bd9c0a8bc57b821e92aba10f5f9ade8a5d1fae4d8c4302`; `config/8` (one byte) was Unknown. Independently matched Python hashlib. Separately, 33,554,433 bytes alone gave Unknown. Same-size one-byte `a`→`b` replacement after selecting a target: error **before destination creation**. Same-size over-budget `x`→`y` replacement: extraction **succeeded** and wrote the changed file (SHA-256 `33088cb715ce40810a159b69b0b116f34c99d69b2a5eaaef5a0b71fa5e0ae059`). No wholesale stale guarantee. Schema 1 deliberately omits transient hashes: `mod.rs:62–75`, `descriptor.rs:130–141,154–178`; persistent reselection and same-operation resume are not equivalent to immediate revalidation. No check of source mutation during extraction, crash durability, or persistent generation identity claimed.

## Independent programming / remove-ai-slops pass

Consulted both installed skills, Rust README/API design and testing README/junk-classes. Inspected both changed test bodies against production and their neighbors. **Retain both.** One extends the existing extraction behavior with exact effective paths, digests derived from *fixture bytes* and a distinct base/client value; it does not mirror the production traversal. The other uses a real same-length source substitution and checks both rejection and absent destination; the old replacement test only changed identity or entry presence. Neither is a removal/deletion-only check, change certificate, tautology, copied inventory, mock echo, implementation mirror, unnecessary duplicate or test-only export. The suite’s blind spot is the mismatch of normalized destination/source identities above, not an excess of tests. Shared selection guard and serde-skipped transient digest serve real descriptor constraints; no second format parser or extraction implementation introduced. Sorting before budget allocation has an observable purpose. No production edit/mutation performed. Maintenance notes: validation, projection and extraction still use different notions of path identity; this causes actual failures, not just style. Projection traverses/filters content again for its effective view. The extra hashing also runs on legacy `inspect` and before extraction, not just for display; pre-cancel is checked but the added hash pass is synchronous and does not poll cancellation. Size measure (`awk '!/^[[:space:]]*$/ && !/^[[:space:]]*(#|\/\/)/'`) reproduced 464/408/952 for archive/tests/descriptor and 180/166/63 for overlay_review/mod/review; oversized established owners noted, not unrelated refactoring conditions for this gate.

## Nine UltraQA dispositions

| Class | Disposition |
|---|---|
| malformed_input | Corrupt recognized marker and wrong-extension alias rejected; focused markers/ambiguity/unsafe-path tests passed. Unicode effective-path collision falsely accepted; see 2-NORMALIZED. |
| prompt_injection | N/A: no model or instruction interpreter in this API. No fixture payload was executed. |
| cancel_resume | Focused pre-cancel/staging retry passed. No mid-hash cancellation or crash/resume test; archive inspection API is synchronous. No row-4 claim. |
| stale_state | Hashed replacement rejected; same-length over-budget replacement demonstrably accepted; unchanged canonical source spuriously rejected in alias case. No persisted content generation. |
| dirty_worktree | Read-only Git STATUS/diff, no stage/commit/copy. Six scoped source SHA-256s verified before/after; prototype remained `67f24b6f3dc2f7b56551a951201daed7b685c918c56aea6af0c50b91e8744c5e`. Index empty. No assertion about concurrency in other lanes. |
| hung_or_long_commands | Foreground task-bound `caffeinate -i`, commands completed within 180s tool deadlines. No scheduler or parent watcher started. |
| flaky_tests | One independent current-suite pass; deterministic private fixtures and identical budget result under reversed insertion order. Not a flake campaign. |
| misleading_success_output | Compared DTO digests and paths against actual extracted data, not test counts; 2-NORMALIZED and 2-SOURCE are contrary evidence despite 79 green tests. Ready is not installation success. |
| repeated_interruptions | N/A to this read-only snapshot; no repeated interruption/power loss attempted, and no guarantee about it. |

**Evidence gaps / handoff:** no actual directory candidate, end-user UI, linked remote publication verification, other OS filesystems, install, or row-2 consolidated `task-2-add-game-native-parity.txt` acceptance here. The executor’s disposable driver no longer exists; this gate used different inputs and independently corroborated the relevant contracts, not its exact ZIP bytes. Persisted stale behavior was traced, not proved by a full create/reselect run. Third blocker is source-traced, not claimed as a staged execution. A new gate should compare actual normalized extraction cardinality/digests and verify the returned source can be used unchanged, alongside strictly local descriptor rejection parity. Row 2 is not approved.

## Evidence appendix (local, no external services)

Exact focused suite invocation (with Q as above):
```sh
TMPDIR="$Q" CARGO_NET_OFFLINE=true caffeinate -i sh -c 'printf "cargo-pid=%s inhibitor(s)=" "$$"; pgrep -P "$$" -x caffeinate || true; cargo test --locked -p block-launcher --lib modpack > "$TMPDIR/test.log" 2>&1; r=$?; tail -4 "$TMPDIR/test.log"; exit "$r"'
```

<details><summary>output</summary>

```text
layer.mrpack Archive { format: Modrinth, file: "/private/tmp/block-archive-gate.PQAW1gjP/in/layer.mrpack" } "Gate MR" ver=Some("v0") mc=Known("1.20.1") loader=Known(Some((Fabric, Some("0.16.10")))) mods=Known(0) resources=Known(ResourceCounts { resource_packs: 1, shader_packs: 1, configs: 1, saves: 0 }) isolation=NotApplicable status=Ready publication=Unknown
  overlay "config/a" 6 948fe603f61dc036b5c596dc09fe3ce3f3d30dc90f024c85f3c82db2ccab679d
  overlay "resourcepacks/r" 2 796e80c7e5bf8a48cb603f229eeec578ec72443dbfe37710cc80de67228c6713
  required=true DigestPinnedDestination("config/a") -> Err(pack selection cannot select a required file)
  required=false DigestPinnedDestination("shaderpacks/z") -> Ok(Ready)
optional.zip Archive { format: CurseForge, file: "/private/tmp/block-archive-gate.PQAW1gjP/in/optional.zip" } "Gate CF" ver=None mc=Known("1.20.1") loader=Known(None) mods=Unknown resources=Unknown isolation=NotApplicable status=Ready publication=Unknown
  required=false CurseForge { project_id: 9, file_id: 10 } -> Ok(UnverifiedSelectedFiles)
required.zip Archive { format: CurseForge, file: "/private/tmp/block-archive-gate.PQAW1gjP/in/required.zip" } "Gate CF" ver=None mc=Known("1.20.1") loader=Known(None) mods=Unknown resources=Unknown isolation=NotApplicable status=UnverifiedSelectedFiles publication=Unknown
  required=true CurseForge { project_id: 9, file_id: 10 } -> Err(pack selection cannot select a required file)
prism.zip Archive { format: Prism, file: "/private/tmp/block-archive-gate.PQAW1gjP/in/prism.zip" } "Gate Prism" ver=None mc=Known("1.21.1") loader=Known(None) mods=Known(0) resources=Known(ResourceCounts { resource_packs: 0, shader_packs: 0, configs: 0, saves: 1 }) isolation=NotApplicable status=Ready publication=Unknown
  overlay "saves/World/level.dat" 5 486ea46224d1bb4fb680f34f7c9ad96a8f24ec88be73ea8e5a6c65260e9cb8a7
plain.zip Archive { format: Plain, file: "/private/tmp/block-archive-gate.PQAW1gjP/in/plain.zip" } "plain" ver=None mc=Unknown loader=Unknown mods=Unknown resources=Known(ResourceCounts { resource_packs: 0, shader_packs: 0, configs: 1, saves: 0 }) isolation=NotApplicable status=NeedsTarget publication=Unknown
  overlay "config/c" 1 8e35c2cd3bf6641bdb0e2050b76932cbb2e6034a0ddacc1d9bea82a6ba57f7cf
  overlay "mods/unverified.jar" 4 3a6eb0790f39ac87c94f3856b2dd2c5d110e6811602261a9a923d3bb23adc8b7
  after edit Ready source NeedsTarget
bad.zip REJECT Invalid CurseForge modpack manifest: EOF while parsing an object at line 1 column 1
offered.mrpack REJECT Modrinth pack metadata is missing
offered.zip Archive { format: Plain, file: "/private/tmp/block-archive-gate.PQAW1gjP/in/plain.zip" } "offered" ver=None mc=Unknown loader=Unknown mods=Unknown resources=Known(ResourceCounts { resource_packs: 0, shader_packs: 0, configs: 1, saves: 0 }) isolation=NotApplicable status=NeedsTarget publication=Unknown
  overlay "config/c" 1 8e35c2cd3bf6641bdb0e2050b76932cbb2e6034a0ddacc1d9bea82a6ba57f7cf
  overlay "mods/unverified.jar" 4 3a6eb0790f39ac87c94f3856b2dd2c5d110e6811602261a9a923d3bb23adc8b7
  after edit Ready source NeedsTarget
  extracted from review.source? Err(pack metadata changed; inspect it again (manifest or overlay content differs))
unicode.zip Archive { format: Plain, file: "/private/tmp/block-archive-gate.PQAW1gjP/in/unicode.zip" } "unicode" ver=None mc=Unknown loader=Unknown mods=Known(0) resources=Known(ResourceCounts { resource_packs: 0, shader_packs: 0, configs: 2, saves: 0 }) isolation=NotApplicable status=NeedsTarget publication=Unknown
  overlay "config/cafe\u{301}.cfg" 4 3547cb112ac4489af2310c0626cdba6f3097a2ad5a3b42ddd3b59c76c7a079a3
  overlay "config/café.cfg" 5 a7937b64b8caa58f03721bb6bacf5c78cb235febe0e70b1b84cd99541461a08e
  after edit Ready source NeedsTarget
budget.zip Archive { format: Plain, file: "/private/tmp/block-archive-gate.PQAW1gjP/in/budget.zip" } "budget" ver=None mc=Unknown loader=Unknown mods=Known(0) resources=Known(ResourceCounts { resource_packs: 0, shader_packs: 0, configs: 1, saves: 0 }) isolation=NotApplicable status=NeedsTarget publication=Unknown
  overlay "config/file" 33554433 Unknown
  after edit Ready source NeedsTarget
  changed small: Err(pack metadata changed; inspect it again (manifest or overlay content differs)) dest=false
  changed budget: Ok(()) dest=true
```
</details>

<details><summary>before</summary>

```text
a386dc6fd9ca5d7c02831056710fb4cda41ad02514408ff7c5e64777c56f8172  /tmp/block-archive-gate.PQAW1gjP/in/bad.zip
d46636711a26a03fb18838f5182a7957d0fbadb107a5b1184668e8c3e632e91d  /tmp/block-archive-gate.PQAW1gjP/in/budget.zip
1d664e2097387769c2df1fbba08d67af4a8139fc0e8d6c5896f070fb85cc80fa  /tmp/block-archive-gate.PQAW1gjP/in/budget2.zip
253d74559096fcc7788067b121e189b9bb945bd2ab474727c6e679902d3f479d  /tmp/block-archive-gate.PQAW1gjP/in/layer.mrpack
3bb1b5acc8bc915b9992f3e4111f62e9d2b2ff6ae833a70287f8df3d4166bae1  /tmp/block-archive-gate.PQAW1gjP/in/offered.mrpack
3bb1b5acc8bc915b9992f3e4111f62e9d2b2ff6ae833a70287f8df3d4166bae1  /tmp/block-archive-gate.PQAW1gjP/in/offered.zip
8c68dca8b960bad52f8a6841e5ae06a64c85d72660109eb5ec08a4d9b28ed424  /tmp/block-archive-gate.PQAW1gjP/in/optional.zip
3bb1b5acc8bc915b9992f3e4111f62e9d2b2ff6ae833a70287f8df3d4166bae1  /tmp/block-archive-gate.PQAW1gjP/in/plain.zip
d0905ad5df58038a6f59d33509454fc45deb3d9bbc6c0e274df3b602c30fc41b  /tmp/block-archive-gate.PQAW1gjP/in/prism.zip
3d9f492183f958195d4a75fd10717022a6eae6473546c2a00cbb948e92c27bbf  /tmp/block-archive-gate.PQAW1gjP/in/required.zip
96be5fa23c51f35af9876e6bc85c0b7f3f6cb837cb7ca6336585240549a1da3f  /tmp/block-archive-gate.PQAW1gjP/in/small.zip
adc694fc223e73ba3387281e7356883786967fc7ab9ef74177a48070ea4abe29  /tmp/block-archive-gate.PQAW1gjP/in/small2.zip
47f539960cbc6796a5fd40299c68c8eb2fb649a45258cf76f9a6346ef00be778  /tmp/block-archive-gate.PQAW1gjP/in/unicode.zip
```
</details>

<details><summary>total.before</summary>

```text
f966c14983d7185284c03c964a8f7f3e946d6b94de88d08c045e8d8bcca69117  /tmp/block-archive-gate.PQAW1gjP/total-0.zip
5f7cb8dde3b564db3c3314c8a93a551e6c3b57643f44f7e656515b416c7c113b  /tmp/block-archive-gate.PQAW1gjP/total-1.zip
```
</details>

<details><summary>scoped.before</summary>

```text
1fd8046689d13561b07cee98296a89849348e532f373a83494916ba9b4796c13  crates/block-launcher/src/modpack/archive.rs
ed3a7921288cd2dfc8d02e30450779e67015b6a286738b297f475b186c57d652  crates/block-launcher/src/modpack/archive/tests.rs
b5be261701636b60931f249549a7f82a008b7878fdad197602fe4007b3105394  crates/block-launcher/src/modpack/archive/overlay_review.rs
3ca49293f742b07cbd057e2a4636471c6ae74304cbfbd751b03a89456861400e  crates/block-launcher/src/modpack/mod.rs
b259322bc09b106b9ae5bb47e4c93d94c489d0a6b0c054cc6d2e9d59663eb429  crates/block-launcher/src/modpack/review.rs
53b0bd76577a8b972b64c38d76a56555c93a33311756bbd1c7fc51afb9a259cc  crates/block-launcher/src/modpack/descriptor.rs
```
</details>

<details><summary>make.py</summary>

```python
# /// script
# requires-python = ">=3.11"
# dependencies = []
# ///
import json, zipfile, hashlib
from pathlib import Path
q=Path(__file__).parent
f=q/'in'; f.mkdir()
def pack(name,entries):
    with zipfile.ZipFile(f/name,'w') as z:
        for path, data in entries:
            info=zipfile.ZipInfo(path); info.compress_type=zipfile.ZIP_DEFLATED
            z.writestr(info, data)
def decl(p,side):
    return dict(path=p,env={'client':side},fileSize=1,hashes={k:hashlib.new(k,b'd').hexdigest() for k in ['sha1','sha512']},downloads=['https://example.invalid/not-fetched'])
def mr(files):
    return json.dumps(dict(name='Gate MR',versionId='v0',game='minecraft',formatVersion=1,dependencies={'minecraft':'1.20.1','fabric-loader':'0.16.10'}, files=files))
pack('layer.mrpack',[('w/modrinth.index.json',mr([decl('config/a','required'),decl('shaderpacks/z','optional'),decl('mods/server.jar','unsupported')])),('w/client-overrides/config/a','client'),('w/overrides/config/a','base'),('w/overrides/resourcepacks/r','rp'),('w/server-overrides/saves/s','server')])
for name,required in [('optional.zip',False),('required.zip',True)]:
    pack(name,[('manifest.json',json.dumps(dict(manifestType='minecraftModpack',manifestVersion=1,name='Gate CF',minecraft={'version':'1.20.1'},files=[dict(projectID=9,fileID=10,required=required)])))])
pack('prism.zip',[('P/mmc-pack.json',json.dumps(dict(formatVersion=1,components=[dict(uid='net.minecraft',version='1.21.1')]))),('P/instance.cfg','[General]\nname=Gate Prism\n'),('P/minecraft/saves/World/level.dat','world')])
pack('plain.zip',[('.minecraft/config/c','q'),('.minecraft/mods/unverified.jar','data'),('.minecraft/logs/latest.log','not copied')])
pack('bad.zip',[('manifest.json','{'),('config/c','q')]); (f/'offered.mrpack').symlink_to('plain.zip'); (f/'offered.zip').symlink_to('plain.zip')
pack('unicode.zip',[('config/caf\u00e9.cfg','first'),('config/cafe\u0301.cfg','last')])
pack('budget.zip', [('config/file','x'*(32*1024*1024+1))]); pack('budget2.zip',[('config/file','y'*(32*1024*1024+1))]); pack('small.zip',[('config/c','a')]); pack('small2.zip',[('config/c','b')]);
```
</details>

<details><summary>probe.rs</summary>

```rust
use block_launcher::modpack::*;
use std::{env,fs,path::{Path,PathBuf}};
fn main() -> Result<(),Box<dyn std::error::Error>> {
 let q=PathBuf::from(env::args_os().nth(1).unwrap());
 for name in ["layer.mrpack","optional.zip","required.zip","prism.zip","plain.zip","bad.zip","offered.mrpack","offered.zip","unicode.zip","budget.zip"] {
  let p=q.join("in").join(name);
  let pair=inspect_with_review(&p); let legacy=inspect(&p); assert_eq!(pair.is_ok(),legacy.is_ok());
  let (mut inspection,r)=match pair {Ok(x)=>x,Err(e)=>{println!("{name} REJECT {e:#}"); continue}};
  assert_eq!(legacy?,inspection); println!("{name} {:?} {:?} ver={:?} mc={:?} loader={:?} mods={:?} resources={:?} isolation={:?} status={:?} publication={:?}",r.source,r.name,r.source_version,r.minecraft_version,r.loader,r.client_mods,r.resources,r.isolation,r.status,r.publication);
  if let ReviewFact::Known(files)=&r.overlays { for f in files {println!("  overlay {:?} {} {}",f.path,f.size,match &f.sha256 {ReviewFact::Known(s)=>s.to_string(),s=>format!("{s:?}")})} }
  for d in &r.dependencies {let mut s=PackSelection::default();match &d.id {ReviewDependencyId::DigestPinnedDestination(k)=>{s.optional_files.insert(k.clone());},ReviewDependencyId::CurseForge{project_id,file_id}=>{s.optional_curse_files.insert((*project_id,*file_id));}} println!("  required={} {:?} -> {:?}",d.required,d.id,inspection.review_status(&s));}
  let mut stale=PackSelection::default(); stale.optional_curse_files.insert((1,2)); assert!(inspection.review_status(&stale).is_err());
  if inspection.format==PackFormat::Plain {inspection.select_target("1.21.4".into(),None)?; println!("  after edit {:?} source {:?}",inspection.review_status(&Default::default())?,r.status);}
  if name!="budget.zip" {extract_overrides(&p,&inspection,&q.join(name),&Default::default())?;}
  if name=="offered.zip" {let ImportReviewSource::Archive{file,..}=&r.source else {unreachable!()}; println!("  extracted from review.source? {:?}",extract_overrides(file,&inspection,&q.join("via-dto"),&Default::default()));}
 }
 for n in ["small","budget"] {let p=q.join("in").join(format!("{n}.zip"));let replace=q.join("in").join(format!("{n}2.zip"));let w=q.join("replacement.zip");fs::copy(&p,&w)?;let mut i=inspect(&w)?;i.select_target("1.21.1".into(),None)?;fs::copy(&replace,&w)?;let dest=q.join(format!("stale-{n}"));println!("  changed {n}: {:?} dest={}",extract_overrides(&w,&i,&dest,&Default::default()),Path::exists(&dest));}
 Ok(())
}
```
</details>

<details><summary>total.py</summary>

```python
# /// script
# requires-python = ">=3.11"
# dependencies = []
# ///
from pathlib import Path
from zipfile import ZipFile,ZIP_DEFLATED,ZipInfo
q=Path(__file__).parent
b=bytes(32*1024*1024)
for rev in (0,1):
    with ZipFile(q/f'total-{rev}.zip','w') as z:
        for i in list(range(9))[::1-2*rev]:
            info=ZipInfo(f'config/{i}');info.compress_type=ZIP_DEFLATED
            z.writestr(info,b if i<8 else b'x')
```
</details>

<details><summary>total.rs</summary>

```rust
use block_launcher::modpack::*;
use std::{path::Path,env};
fn main(){for a in env::args().skip(1){let (_,r)=inspect_with_review(Path::new(&a)).unwrap();let ReviewFact::Known(overlays)=r.overlays else{panic!()};println!("{a}");for f in overlays {println!("{} {} {}",f.path,f.size,match f.sha256 {ReviewFact::Known(d)=>d.to_string(),other=>format!("{other:?}")});}}}
```
</details>

**Teardown verified:** `rm -rf -- "$Q"; test ! -e "$Q" && test ! -L "$Q"` succeeded. `ps -p 85823,85939,86238 -o pid=,comm=` returned no processes (Cargo, main probe and total-budget inhibitors). Rechecked six scoped file hashes. Only this gate report was retained; no source edits, Git operations changing state, extra checkout, watcher or test service.
