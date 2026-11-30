# Row 3 — clean launcher increment preflight against H

November 28, 2026 · **Exact source selection: yes. Build and test verdict: not run.** The production closure plus directly discriminating existing tests is a reviewable **27-path, 130-edit** composition on committed **H**: 15 tracked paths, 118 zero-context edits, and 12 additions (one insertion each). No launcher prerequisite from Row 8, no batch writer or fence. This is a new composition of existing bytes, not the terminal gate's tested tree, a patch artifact, or acceptance of Row 3.

## Base, receipts, and byte proof

- **H** = `4b3b845fc7da39ed162ef666538d3b10784df395`, *Define import review data and source identity*, tree `767b29069f878653dd4a91b81ac7ac58376a841c`. Local HEAD matched; the staged path list was empty before and after. B is historical only. The later clean native base and its separately reviewed Row 8 navigation prerequisite are not reconstructed or presumed tested here.
- Inputs: the active plan's Rows 1–4 and `task-3-native-launcher-source-closure.md` for dependency tracing; `task-3-single-admission-core-final-gate.md` and its two run receipts; `task-3-target-evidence-reviewed-manifest.sha256` and the Row 4 projection, production-review and profile-evidence receipts. The terminal gate's six live donor hashes matched; its check/strict Clippy and 3 fresh + 1 marker results belong to that mixed checkout, not this proposal. The earlier test-count receipt gap is already closed by the later counted run; no tests were rerun here.
- All Git reads used `G = GIT_MASTER=1 GIT_OPTIONAL_LOCKS=0 GIT_NO_LAZY_FETCH=1 git` after reading `git-master`. `G rev-parse HEAD H^{tree}`, `G show -s --format=%s H`, `G ls-tree -r --name-only H -- crates/block-launcher/src`, `G show H:p`, scoped `G grep`, and `G diff --no-ext-diff --no-textconv --no-color -U0 H -- p` supply identity, presence, raw base bytes, caller sites and hunk positions. Here `p` is the checkout-relative path and `H` expands to the literal hash above. `W` denotes the donor source read from this checkout, not a commit.
- For each tracked path, first replayed the **full** H→W diff in both directions and required exact endpoints. Then applied only the table's ordinals: exact removed LF-preserved bytes, ordered/in-bounds old spans, checked source and destination counts, destination starting positions recomputed from selected edits only. Each addition was verified **absent** in H, then formed from inclusive W line ranges. Inverse recovered 15 exact H blobs and 12 absences; forward replay recovered all 27 endpoint bytes. A second descending-splice implementation independently recovered the same endpoints and inverses; donor bytes were unchanged on re-read. Total selected payload: 231 removed and 2,261 inserted line records, counting new files.
- Separately checked prior reverse receipts against their exact scoped mixed postimages and round-tripped each section in memory. In order, `task-3-single-admission-core` **6 paths/9 hunks**, `task-4-catalog-fence` **2/3**, `task-4-private-staging` **2/3**, `task-4-production-review` **10/25**, `task-4-projection-integration` **4/4** (suffix `-reverse.patch`). Counts cover only sections on selected donor paths, not their full patch inventories. The resulting 19 launcher paths common to those donors and the earlier Row 3 manifest all matched that manifest (`2255ed2831dd452729e6223c9d0d5e497f766cb76a28077f45768d287f03d82a`). The fence/staging receipts were used to distinguish later changes, not to select them.

## Exact selection recipe

Tracked paths below are relative to `crates/block-launcher/src/`. Number `@@` headers from **1 per path** in the H→W `-U0` command above; use byte hashes to reject stale donors. For these paths, W equals the endpoint in the manifest except `catalog/storage.rs`, whose live SHA-256 is `a3e82c3901fca6d2dacf9115b578788cbf1a2f86e9a4c91e915befbd16dbd1f1`.

| Tracked path | H→W ordinals | What travels together |
|---|---:|---|
| `catalog/storage.rs` | 3–5 | Ordinary `read_document`/`published_snapshot` split (H205/208/231) used by `install_pack`; omit H1/H136 test-fence hunks. Selected endpoint matches the earlier Row 3 manifest. |
| `game_import.rs` | 1 | Exports existing shared launch evidence; H already has directory wiring. |
| `game_import/chain.rs` | 1–11 | `parse_document`/`walk` and common limits; retain `read_chain` directory adapter, `Document` identity and error shape. |
| `game_import/classification.rs` | 1–6 | `declared_loaders` and `main_class_loaders`, shared with existing classification, not a directory review rewrite. |
| `library.rs` | 1–10 | Cancellable inspect and both ordinary create/install consumers; same-instance descriptor selection on resume, ordinary admission before creation writes and descriptor verification before install lease/status effects. |
| `library/pack_tests.rs` | 1–6 | Exact reviewed ordinary/candidate split of the retained fixture (1–5) and changed-source before-effects regression (6). Keep the reviewed test block intact, including its assertion rewrite rather than inventing a new splice inside it. |
| `modpack/archive.rs` | 1–25 | Generic validated archive and token flow, standard-marker precedence, fresh/legacy Plain split, read-only projection helpers, ordinary public wrappers and `Admitted` extraction. Final core export is selected with its prerequisites, not applied directly to H's nonexistent session export. |
| `modpack/archive/overlay_review.rs` | 1–10 | Generic admitted reader, cancellable bounded digest and existing review shape. |
| `modpack/archive/tests.rs` | 1–2 | `versions` module declaration and post-admission cancellation regression; an ordinary fixture uses `versions/custom/notes.json` instead of an exact candidate document. |
| `modpack/{curseforge,mrpack,prism}.rs` | 1 each | Standard constructors explicitly set `candidate: None`. |
| `modpack/descriptor.rs` | 1–14 | `require_ordinary`, cancellable reinspection, `stage(Admitted, PackDescriptor, …)` (1–6); exact retained-test adapter, constructors and attempt expectations (7–14). This is the ordinary schema-1 path, not Row 4 staging. |
| `modpack/mod.rs` | 1–7 | `FreshInspection`, existing route exports, `batch`/`candidates`, `Admitted`, and candidate-aware inspection guards. |
| `modpack/plain.rs` | 1–20 | Fresh base vs legacy parse, root/profile and candidate helpers; ordinals 19–20 supply `File` + cancellation argument for the retained legacy-parser tests. |

Additions are under `crates/block-launcher/src/modpack/`. W ranges are inclusive, concatenated as listed, with original LF bytes; omitted ranges contribute nothing. `= endpoint` means use the full hash in the manifest.

| Addition | W lines | W SHA-256 |
|---|---|---|
| `archive/intake.rs` | 1–26 | `ba9f5ab062e151ef5013f69410fb3b25ed0582bcb04e7deb624bbcdffd3da58a` |
| `archive/session.rs` | 1–10, 13–232 | `56bc6d38f06a161f8f36c50fd7208bf4785b67b38e5f0d050c35127e770fed67` |
| `archive/session/review.rs` | 1–75 | = endpoint |
| `archive/tests/versions.rs` | 1–19, 21–170, 215–259 | `b3dba419d5d6aff92a5c4bd5dee771252ed7f3a8cb3f3ce6065e93d894fbf2e9` |
| `archive/tests/versions/fresh.rs` | 1–92 | = endpoint |
| `batch.rs` | 1–11, 16–109 | `b8c98efe30eae9ea5bfa17dddc13b6c8d812d4ddf460394d918bb900c63792ce` |
| `batch/budget.rs` | 1–97 | `850a92b240b3bbdd07624098c8f2970952a8cfe8abc33acdd46e570580b4a0d6` |
| `batch/profile_evidence.rs` | 1–191 | `f8d7be53fa57d175ca11407c27967f5b4125f969a5355cd6b6fe6e134de4c79f` |
| `batch/profile_members.rs` | 1–107 | `451096b4f609d266b050d92910a870378aad0ffc8b799f2975882b21fcd6b5a3` |
| `batch/projection.rs` | 1–231 | = endpoint |
| `batch/source_association.rs` | 1–171 | `f74de4c6aa9433902349363e77b6c17f7081512e740663a58934a9689a843286` |
| `candidates.rs` | 1–231 | = endpoint |

This is the smallest **block selection justified here for the stated scope**, not a global optimization over rewritten code. It preserves the reviewed production entry points, the directly relevant existing test bodies and retained H tests. No sibling target-matrix/depth-count tests or lower-level read-only batch suites are added: they are new files/blocks outside this direct-test selection, not deleted H tests. No `cfg(test)` writer, staging, operation, fence or private staging-material declaration survives. `catalog/creation.rs`, persistence operation namespace, `Cargo.toml`, `Cargo.lock`, `archive/paths.rs`, `modpack/review.rs`, shared filtering/metadata and all desktop paths stay at H. H already supplies ICU and the committed directory-review features. `batch::inspect` remains the distinct read-only API, required by retained test selections and by its reviewed public export; no `Versions` result can publish.

## Direct witnesses and retained H test API audit

| Witness selected or retained | Observable failure it distinguishes |
|---|---|
| `archive/tests/versions.rs` W23–86 `repacking_changes_identity_but_not_version_mapping`, plus W89–127 `invalid_singleton_is_reviewable_but_never_a_manual_target` | Four fixed ordered IDs including same-pin siblings, root/document, independently hashed input digest, rename stability and changed digest under reordered ZIP entries; missing-parent reason attributed to `absent`. Bad singleton stays reviewable but cannot become a manual ordinary offer. |
| W130–148 `standard_marker_preempts_a_plain_version_tree`; `versions/fresh.rs:15–38` | Normal and batch review return Standard ordinary despite concrete/blocked members; the new entry agrees with full ordinary creation inspection for a marker offer and a no-tree Plain offer. The older H archive controls still cover standard override ordering, broken marker rejection and wrapped roots. |
| `versions/fresh.rs:41–92` | New entry returns exact keyed plans even for one concrete row, retains the blocked sibling, reports projected bytes, and returns no result on cancellation. |
| W216–259 `batch_review_keeps_admitted_profiles_after_offer_replacement` | The real shared session finish consumes profile evidence from the already admitted reader, with original private source/target/5-byte output even when the offered path names a different ordinary ZIP. The later independent read sees the replacement. This is the existing same-admission behavioral witness through `batch_review` → shared `finish_review`, not a new hook or a claim that the public fresh API was instrumented for open counts. |
| W151–170 `singular_copy_rechecks_exact_bytes_not_just_the_profile_declaration`; `archive/tests.rs` added cancellation test | Changed ZIP bytes with the same profile declaration cannot extract against the old key; cancellation after admission leaves no destination. These exercise the ordinary extraction seam, not a batch writer. |
| `descriptor.rs` retained `staging_publishes_schema_one_metadata_without_urls` and `failed_or_cancelled_staging_never_overwrites_metadata`; `library/pack_tests.rs` retained create/reuse and legacy retry, adapted Plain fixture and added changed-version preflight | Stage keeps schema-1 complete publication and preserves an existing descriptor; failed admission now leaves no staging attempt, with successful later retry. Ordinary UUID retry is idempotent; concrete offers cannot create a schema-1 instance; legacy retry keeps the saved target/selection and stages the original saved bytes rather than the reselected bytes. New library regression checks changed version offers leave catalog, descriptor, candidate destination and both tested lock paths untouched. |

Concrete H compatibility findings:

1. Scope-wide literal lookup of `PackInspection {` finds the three standard parsers, Plain and the two descriptor fixtures (H563, H581). All get `candidate`. H `descriptor.rs` test calls at H999 onward relied on the former five-argument shape; the exact existing `tests::stage` adapter in W builds `Admitted` and `PackDescriptor` and forwards to the real four-argument `stage`. The H failed-source assertion at H1075–1079 expected an attempt **before** admission; the reviewed adaptation now verifies none exists and retains publication/preservation checks.
2. H `plain.rs::tests::inspect_as` uses `File` and calls the old three-argument `parse`; the two selected test hunks repair the import and token argument while leaving the existing legacy parse assertions in place. H `archive/tests.rs:315` was nominally no-tree ordinary but its exact `custom/custom.json` now enters candidate admission; use the exact W one-line fixture adaptation, retaining all ordinary assertions. H `archive/tests/identity.rs` needs no edit: it uses preserved `inspect[_with_review]` and explicit `extract_overrides`, which still accept admissible singular inspections; it never passes a candidate into ordinary descriptor creation.
3. H `library.rs:130,278` are the two production `reinspect` calls and H199 the production `descriptor::stage` call; all are selected with their callee signatures, and `published_snapshot` is selected without its test fence. The existing H `library.rs:809` `pack_tests` module remains mounted. The H `create_plain_uses_only_permitted_mod_evidence` fixture at 1069 needs the selected ordinary/strict-candidate split; the separate H legacy byte-preservation test at 1165 and existing ordinary create/cancel/prepare tests remain. No new ordinary stage or retry adapter has been guessed.
4. The old archive test helpers `index` and `pack` stay on H; `versions.rs` imports them and `fresh.rs` imports its parent fixtures. The replacement witness resolves the existing `Offer`, `Session::fresh`, and `Session::batch_review` (whose module visibility already permits the archive test); no excluded staging, copy or fence supplies a helper. Candidate-specific target tests are not silently left behind a `mod targets` declaration.

**Missing exact dependencies found by this source audit: none remaining for the scoped composition.** That is a bounded caller/fixture finding, not a typecheck result. The mixed receipt does not prove the selected crate, retained test target, platform branches, strict lint or runtime behavior. Those remain open for a separately authorized verification lane against these exact endpoint bytes. No Row 8 behavior or later base compatibility is certified here.

## Endpoint manifest

Canonical bytes: UTF-8/ASCII, lexical checkout-relative path order, lowercase SHA-256 + two ASCII spaces + checkout-relative path + LF, including the final LF. **Manifest SHA-256: `e8e36b34fddbfd776de57cb77f0b3ed78dac2ede468f7e85264958385090aa5c`.** Using the same paths, replacing per-path hashes with the exact H blob SHA-256 or the literal `absent` gives the base-witness aggregate `27e6bd73ab2dd05d58abc5f22656e7ef1e58d8bc373720221f7ad8aa0ff0d980`.

```text
dd29d0f175956093b070146ee4a30f1226d94574706ab61d5700e9f429735ec2  crates/block-launcher/src/catalog/storage.rs
ce1d2ccd64448a2abcb5599e3613cae8d4272b9f3292f797a9be4ef4dadc6d50  crates/block-launcher/src/game_import.rs
17d793fbf1084121657c357a5dc05e5cb3abf69f77cc237b0eb5ea55124e6e82  crates/block-launcher/src/game_import/chain.rs
af72698aec309adbd0ffd58f27ca47459bc40548c9d75947a37d888030d1f83e  crates/block-launcher/src/game_import/classification.rs
c51c8797acaa40ee8f1a763d895ac52f538f5cbde27c5464bcd185412624a02b  crates/block-launcher/src/library.rs
6d53b96dc007b9ed5692cf75517391ab435389a59198b5aec0158178e260c593  crates/block-launcher/src/library/pack_tests.rs
c576ab8fd279bc8afae606b0a924674d5bd6ee1e5865a44b0753d178ffd51100  crates/block-launcher/src/modpack/archive.rs
e6380131c3d59d703c441d195a3b6ee3775f01adf6d73e098fafa03eb9a97fb0  crates/block-launcher/src/modpack/archive/intake.rs
72ca6bf2412b989d8d800d056b38f91f70e9108cc7d0cf34a1bf2281645e9b48  crates/block-launcher/src/modpack/archive/overlay_review.rs
619846d7e52e12933ed74b9d5bd0910d4db557ad36d99476111389c4cf7ebdba  crates/block-launcher/src/modpack/archive/session.rs
cd6e84160060f33682f8c6d75b34dba88a59a53303e2e7f1629f733e1070d8b4  crates/block-launcher/src/modpack/archive/session/review.rs
ff02c0c727d984211bfc6e8c6265fb3c644f1037f3e7f1c10a15e7aba200690b  crates/block-launcher/src/modpack/archive/tests.rs
05e629b6a7f88a01c315a77de7a58f9a9c44563d3f9b91629260840bdb4414ba  crates/block-launcher/src/modpack/archive/tests/versions.rs
fed8873e769e44c6b3db5735cf40f41f198113026937a3ba8c40c6bba8347d0f  crates/block-launcher/src/modpack/archive/tests/versions/fresh.rs
8f9a2b5a8cccbaf3015660c863f228bbe002bee312d2d6e708dae862e435c03a  crates/block-launcher/src/modpack/batch.rs
b6f9cc3ae2e51f46a161b58c6303217283dadc5e41a9b31e73173a12e5e7edfe  crates/block-launcher/src/modpack/batch/budget.rs
d61b31438ff1c53fee4ecc59f9f1fd89f9b59165acdc85fefa6e834e77d9fadc  crates/block-launcher/src/modpack/batch/profile_evidence.rs
ac60064536386c5055fd0e65c6846c351d207ca5490577b7252d818041f4e7e3  crates/block-launcher/src/modpack/batch/profile_members.rs
7e49cda6b58f78bd8c7a3d7fe1b787da90a3eacac8262baa6a52717826d6f3ac  crates/block-launcher/src/modpack/batch/projection.rs
b5838f4e39c97836f69fb53ca9d86113799a207b00984726599cae9654d79d8d  crates/block-launcher/src/modpack/batch/source_association.rs
26a744c4b3733ffb6b93b6f5ce96665e55bf6a643da4443c72dd6b2e8415116b  crates/block-launcher/src/modpack/candidates.rs
033c926b699723dabfecc1b2447547cc93928a1b2789c124ba54be2d8c57a09d  crates/block-launcher/src/modpack/curseforge.rs
34306b73d4a734720cdfbf5e1693940baf3c53bb2e0ebb3ea8b0961fe85aa00a  crates/block-launcher/src/modpack/descriptor.rs
1ae3f32db1e0e3ba0af9938bf17f24a6f185e81a02493c8cba9df40dfaa94b6f  crates/block-launcher/src/modpack/mod.rs
c58bb8c83948916fe2edf382bf8601e232513e74de6264a4268919332880d6fd  crates/block-launcher/src/modpack/mrpack.rs
2a9ab2f77ae42936035bbc42533739817f6d3794ef90609943016845e3c4d826  crates/block-launcher/src/modpack/plain.rs
d3d989d3106e621e8a07fcd3d31b3b112fd6685c80777ea7634fe8a2aec88034  crates/block-launcher/src/modpack/prism.rs
```

Only this note was written via `apply_patch`. No production or test edits, patch/source files on disk, extra checkout, build/test, remote/host access, denied-operation workaround, user data access, vulnerability reproduction, child tasks, or plan/ledger changes.
