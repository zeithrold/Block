# Row 7 Quilt unknown-versus-preview regression — independent gate, 2026-11-28

**recommendation: APPROVE — `7-STATUS`, selected Quilt build in new-game Setup, headless regression only.**  
**blockers:** `[]` in this scope. `7-NATIVE` remains open.

**originalIntent:** Do not tell a player that a Quilt build is a preview just because the provider did not report its stability. The earlier `7-STATUS` gate traced the UI but lacked a rendered assertion for this case.  
**desiredOutcome:** After explicit selection, the Setup Loader card leaves unknown stability unqualified and labels an explicitly non-stable build `Preview`, even when neither ID has a prerelease suffix.

## userOutcomeReview

I ran the exact test below on the existing macOS ARM64 checkout. Both assertions on the actual English Setup card description passed; `\n` below denotes one newline. These are registered GPUI accessibility semantics, not a screenshot or a screen-reader transcript.

| Accepted Quilt fixture (Minecraft 1.20.6) | Picker label | Initially checked → checked after explicit choice | Setup card description after apply |
|---|---|---|---|
| `0.30.1`, `None` | `0.30.1` | `false` → `true` | `Quilt 0.30.1\n0.30.1` |
| `0.30.0`, `Some(false)` | `0.30.0` | `false` → `true` | `Quilt 0.30.0\nPreview` |

The test opens the Loader draft and chooses Quilt through existing actions. The engine-less fixture delivers a typed result with the active request ID. The receiver checks generation, game and loader; only `Some(true)` may preselect a build. Each explicit choice must exist in the ready catalog. Applying the draft validates the section and returns to Setup. The test finds the card by element ID and compares its description, not a private form value. The renderer uses the same value/detail for its visual children and `ActionCopy.description`; `ActionRow` passes that description to `aria_description`. GPUI's `find` includes invisible registrations: this run proves the description, not visibility, layout, native AX delivery, or pointer/keyboard handling. It does not assert radio role, peer deselection after each choice, the separate picker stability badge, or the pack chooser.

## Reproduction and identity

```sh
CARGO_NET_OFFLINE=true TMPDIR=/tmp/block-r7-quilt-gate.rHpQOshO/tmp cargo test --locked --offline -p block-ui --lib game_wizard::tests::quilt_setup_labels_explicit_preview_but_keeps_an_unknown_build_unqualified -- --exact
```

Exit **0** on the first and only gate invocation: named test `ok`; **1 passed, 0 failed, 0 ignored, 639 filtered out** (test time 0.15 s). Cargo used its existing test-profile artifact. Independent SHA-256:

| Checked bytes | SHA-256 |
|---|---|
| `crates/block-ui/src/games/game_wizard_tests.rs` | `83307c6b4edc7572af046217d0e170d9ae72cc90081a189fbaf531f59e846092` |
| `crates/block-ui/src/games/game_wizard.rs` | `069108daf9072b35af25b92c2aa2d0e0e576ae632cee74429dd84207fa770a6b` |
| Inserted lines 2840–2914 inclusive (including trailing separator) | `f072d6d4d636f5dbb858068b0b6eac876c676dfcdd8da6b690707b4a1bce0177` |
| Test module with only those 75 lines omitted **in memory** | `7c744fd7bff4ccc2cff3ae515da0352d47fd41ffe322b27e83a894ce0e2b03ff` |
| Test module with only line 2871 `None` replaced by `Some(false)` **in memory** | `d68278f9eca58704c062904c7814c3fe0bef6ca0f77e8ea0f4dc6465cd24dc37` |
| Executed `target/debug/deps/block_ui-1fe09623da226e98` | `af077a32b3b87b70a1b7f6de21e2ed92b4c854fc7e652373d0b5c8754a3eab8a` |

The reconstructed predecessor matches the **already-dirty** starting hash, not HEAD. The executable matches the executor’s restored green run. On `main`, HEAD `4b3b845fc7da39ed162ef666538d3b10784df395`, the tracked HEAD diff excluding the test module matched the claimed `cdf0eec6456efe4d4ee814cac8cbf48f2c17b80f1f80f860bc9f480600ea8b6e`; staged diff empty; scoped `git diff --check` clean. These checks say nothing about unrelated untracked files. `Cargo.lock` SHA-256 `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1`. All Git reads used `GIT_MASTER=1`.

## Independent programming / remove-ai-slops check

**Retain (`R`).** One table exercises two different input classes through the real renderer. A fallback that treats `None` as `false` would mislabel the first card; a renderer that always prints the ID would fail the second. The fixture supplies neither resulting checked state nor expected card description. The old Fabric test checks draft selection, the Forge test checks promotions and rollback, the long pack Select test checks scrolling/selection, and the provider test checks decoding. None owns this selected Setup description. The insertion removes no assertions, certifies no deletion, and does not grep or mirror implementation, compare output to itself, or introduce production extraction, parsing, normalization, or a test-only production seam. Reading the request ID to supply valid input and coupling to control IDs/exact English copy are limited to the harness. The code review explicitly covers both skill perspectives, the observable contract, credible failures, coverage overlap, seam ownership, and the junk-test classes; my review agrees independently.

Maintenance note: the prescribed pure-line measure is 3,205 → 3,275 in the existing module, not a new oversized production owner. The supplied junk-test detector returned 1 for the old fixed sleep at line 2260 only, outside the insertion. No need to restructure the existing module for this scoped acceptance.

## Checked artifacts and exact evidence limits

- Read `.omo/evidence/add-game-native-parity/task-7-quilt-unknown-rendering-{claim,code-review}.md` in full. Scope cross-checks: `.omo/plans/add-game-native-parity.md:145–151`, `.omo/ulw-execute/ledger.jsonl:197–199`, `.omo/evidence/add-game-native-parity/task-7-gate-attempt-2.md` and `task-7-current-native-qa.md` in that directory. No notepad path supplied or found under `.omo`; local toolkit status returned `ULW_LOOP_PLAN_MISSING`, no `currentAttemptDir`. Used the requested gate path.
- Source: `crates/block-ui/src/games/game_wizard_tests.rs:1609–1705,2800–2959`, `games/game_wizard.rs:1300–1455,1581–1650,1728–1745,2590–2668,2764–2827,3584–3694`, `lib.rs:2059–2103`, `controls/action_list.rs:75–100,192–196`, `controls/select_catalog_tests.rs:249–289` (UI paths relative to `crates/block-ui/src`); `crates/block-launcher/src/install/fabric.rs:592–605`; installed `gpui-base-0.10.0/src/test_support.rs:79–81,121–127,297–330`.
- The **executor** reports that changing only the fixture classified `0.30.1` as preview and failed at the Setup assertion (actual `Quilt 0.30.1\nPreview`). I verified the variant's bytes in memory, **not** its historical run; I neither wrote nor executed a mutant. This is fixture discrimination, not a production-owner mutation receipt. Earlier simulated-click failures do not establish a working or broken physical control.
- No native build, launch, GUI input, capture, real player data, network, extra checkout, staging or commit. No provider/pack rerun, install/Create/save, storage decision, full suite, or workspace-lint verdict. **Native Linux ARM64: unverified. Native Windows AMD64: unverified.** macOS execution here was headless only. These are limits of the evidence, not failures of the named regression.
- Cleanup independently verified: task-owned `/usr/bin/caffeinate -i -t 900` PID `49052` was identified with its parent before termination and confirmed absent; `/tmp/block-r7-quilt-gate.rHpQOshO` was removed by the exit trap and rechecked absent as both path and symlink. Test and renderer hashes matched again at teardown. Shared Cargo artifacts retained. This report is the sole authored file.
