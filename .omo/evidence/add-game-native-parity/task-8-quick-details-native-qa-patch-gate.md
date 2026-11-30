# Row 8 — saved Quick Details QA patch gate · November 28, 2026

**recommendation: APPROVE — saved artifact only.** **blockers: []**

The saved patch with SHA-256 `3b22c6d31c451fc706898866d4bae607198f97815d3ee79511276c6fc190233a` reproduces the reviewed six files from the exact historical base. Reading the serialized patch again in reverse restored all five tracked files byte for byte and removed the newly added module. This verdict does not authorize host access, transfer, application, build, execution, or disk rollback.

**originalIntent:** A first-time player can inspect the second discovered game without registering it or losing their place. **desiredOutcome:** For this gate, supply an identifiable patch of exactly the reviewed candidate for separately authorized native QA. The eventual desktop check should distinguish the second game's literal resource path and version, show Java as “Not checked,” return Back to that row and return root × to Setup Game. **userOutcomeReview:** The artifact delivers the approved input for that check. Its reproducibility is verified; none of those player observations has been made here.

## Independent byte evidence

I read the full source gate and patch receipt, then inspected the diff and replayed the **persisted bytes**, not a patch regenerated from working files. The source gate's five blob IDs and six expected SHA-256s were inputs fixed before replay. A separate `/usr/bin/shasum -a 256` read agreed with both replay reads. Size: **21,966 bytes, 539 LF-terminated lines**.

Each path below is relative to `crates/block-ui/`. The first column gives inclusive line numbers in `task-8-quick-details-native-qa.patch`. The two blob IDs are Git blob IDs, not raw-file checksums. The last column is SHA-256 of the entire computed postimage and matched the source gate independently of the patch's own index line.

| Patch lines | Path | B blob → computed postimage blob | Postimage SHA-256 |
|---|---|---|---|
| 1–22 | `locales/wizard.json` | `b8ef34d6e23ced6fbda9fc93588146f34ddac02c` → `49a45e0831e626a3b72cb0ce6b007f4c67695c09` | `22c65c5a68c16fda8e6e56ceda25db043faf3063b96f302a9e7667f304a56d03` |
| 23–199 | `src/games/import_games.rs` | `7144f7d6ff9924b3e143862c0578a62843821bc1` → `e3d99b123df232e0980913c32fec8e75d0c9090f` | `ebb9f0020f9f715ce317c67833e34f5555f9436ed4f1567bf9eedb50a49ab411` |
| 200–460 | `src/games/quick_import.rs` | absent → `0b4d405f844aeaa94e63668251e2bba047fa9bea` | `9c7e45e0b02a6b91f7f7481dd984a0d1c5a277304bcb36051ad39ccd48312cb3` |
| 461–490 | `src/overlays/drawer.rs` | `5463d47fa66b8ff20d269146ad6417dd5fb2b5d7` → `685b24b7b8c5420c7a52e110f46e721f242f3fef` | `0002a711588ba61ee344a2544ec56e856eaece3821ae36a76b2b49d56cddbedd` |
| 491–509 | `src/overlays/overlays.rs` | `6edf6ba1cc80d6ec015c726951c4b132b0d0e5a6` → `60db26f98a2e65dfccc3a0e9e5f9c9d881ad4866` | `69450ab70f60b876c83187ebaa0c7f433cafe2ca2397b6145b43de3625f0d71f` |
| 510–539 | `src/setup/first_run.rs` | `d0c7b7fa1237dfa97b4ef73c49f4d9bce8f4971c` → `835c0b79c0860bcc8071c7c660470ba3eddb2e64` | `9a272fc6c079d14804a15e0227b99dbde773726b521d7ed45e4a6ec914aa5b10` |

- **Scope and modes:** An in-memory Python verifier (`python3 -IB -`, exit 0) required each literal `diff --git a/P b/P`, `---` and `+++` header, and full index IDs. Exactly these six blocks consumed the entire stream. All five tracked headers carry `100644`, matching their B tree entries, with no mode change. Lines 200–205 specify only `new file mode 100644`, a 40-zero old ID, `--- /dev/null`, the exact `+++ b/P`, and `@@ -0,0 +1,255 @@`. The new key was absent before replay, not synthesized as an existing empty file.
- **Forward:** At each hunk's specified input position, compared every context and removed byte; copied the gaps unchanged and required the output position and both line counts to match the header. No fuzz, offset search, decoding or whitespace normalization. Per-block hunks: 1, 15, 1, 2, 1, 2 (21 tracked plus one creation, not the source gate's 22 tracked reconstruction edits). Computed the Git blob ID over `blob <byte length>\0` followed by the exact output. All six full IDs and all six SHA-256s matched.
- **Inverse:** Reopened the saved artifact; rechecked its digest and headers. Used the actual forward outputs, swapped hunk sides and coordinates, compared context and added lines in full, and copied untouched ranges. Independent fresh B blob reads compared equal to the **complete restored byte strings**: wizard 53,651 bytes; import 84,745; drawer 29,010; overlays 25,197; first-run 39,099. For the 8,735-byte new module the inverse consumed the checked content, produced zero bytes and deleted the key. Final key set exactly matched the five tracked paths. This equality check, separate from the checksum comparisons, rules out a merely self-consistent round trip starting from the wrong base.

## Local Git evidence

`B=31ec17b848c7f1605c8a28f2883c2ac18fea90fa` — **Make the first-run skip action secondary**, tree `0cf2e282078c4a52b25170ef6d09d074ce47f0c8`. `H=4b3b845fc7da39ed162ef666538d3b10784df395` — **Define import review data and source identity**, tree `767b29069f878653dd4a91b81ac7ac58376a841c`. Only B supplied input bytes; matching path entries at H do not make H the approved base.

Exact invocations in shell notation (`P` = full path for each table row; `R` = B, then H). All used the same literal environment prefix, passed through `env` before starting Git:

```sh
GIT_MASTER=1 GIT_OPTIONAL_LOCKS=0 GIT_NO_LAZY_FETCH=1 git --no-pager show -s '--format=%H %T %s' "$B" "$H"
GIT_MASTER=1 GIT_OPTIONAL_LOCKS=0 GIT_NO_LAZY_FETCH=1 git --no-pager ls-tree "$R" -- "$P"
GIT_MASTER=1 GIT_OPTIONAL_LOCKS=0 GIT_NO_LAZY_FETCH=1 git --no-pager cat-file blob "$B:$P"
```

`ls-tree` matched the exact `100644 blob <old ID>\t<P>` entry or empty output for the module at both revisions. `cat-file` was run twice for each tracked path, before forward replay and for the fresh inverse comparison. No checkout or index supplied any input. No apply/check-apply, extra checkout, Git/index write, product edit, formatter, build, test suite, host contact or transmission.

## Review coverage and limits

Checked artifact paths under `.omo/evidence/add-game-native-parity/`: `task-8-quick-details-native-qa.patch` (digest above); `task-8-quick-details-native-source-gate.md` (`ed90a7f319e49ae9ca14158ec3fc99da9b372f3e6adf06e988914b18bcdb79da`); `task-8-quick-details-native-qa-patch.md` (`239eacca320c487e97877b03e2ae9aa06d48c3a92d4fa28a427295b698a34757`); earlier `task-8-quick-details-code.md` (`8eba07a21fe5ef5b56fc8b2379bf0b76c5d8920aaf7085eb3654155a7fd74ce0`).

**Direct `remove-ai-slops` / `programming` pass:** Consulted both skills and the Rust and test-review guidance. Read every serialized hunk. No test file or in-file test declaration changed; no excessive/useless test, deletion-only certificate, assertion of a requested removal, tautology, or test mirroring implementation entered the artifact. The identity check uses the clicked ID, not the stored focus handle; a handle alone would not witness what is rendered. `candidate_facts` displays the existing typed fields; no new metadata extraction, parser, path normalization, or JVM decision. The quick-only submit guard, per-row focus map and revision check each have visible consumers. No scanner, registration, dependency or unrelated test backport. Maintenance note: the new module is 248 skill-filtered LOC and the existing import owner is 2,123; a module split would change the reviewed candidate and is outside this byte gate.

**Prior review coverage:** `task-8-quick-details-code.md` expressly identified the always-first blind spot in the older rendered tests; it does not explicitly cover both skills/all junk classes or review the B composition. The source gate does explicitly cover both perspectives. Neither earlier report substitutes for this replay. No separate code-review report for the serialization, executed native manual QA matrix for these bytes, or task notepad path was supplied. None is an acceptance criterion for verifying the saved patch.

**Exact evidence gaps:** No live checkout bytes, link/owner metadata, filesystem rollback, offline dependency/build result or matching binary. No native two-root discovery, literal second-game path/version observation, Back/× keyboard focus, normal-motion, accessibility/CJK or persistence observation on this payload. No platform or full Row 8 verdict. There is no remaining gap against the requested artifact criteria.

**Output and cleanup:** Local JS `agentToolkit.status()` returned `ULW_LOOP_PLAN_MISSING` with undefined `currentAttemptDir`; used the specifically assigned report path. Bounded `/usr/bin/caffeinate -i -t 600` PID `56180` held `PreventUserIdleSystemSleep` (`pmset -g assertions`). After rechecking its command, sent SIGTERM only to that PID. `ps -p 56180 -o pid=,command=` and the matching assertion lookup both returned 1, with no match. No permanent power setting changed. This report is the only authored artifact.
