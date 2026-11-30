# Row 8 gate: focus after the root Quick Discovery ×

**recommendation: APPROVE** — the eight-line test insertion only. **blockers: []**

**originalIntent:** Close the evidence gap left by the prior Java gate: the rendered × dismissed the root Drawer, but that observation did not say where focus ended up. **desiredOutcome:** After clicking ×, the player is back on Overview with Game focused, without another input having to focus it. This change tests that behavior; it does not change how the product dismisses the Drawer.

**userOutcomeReview:** In `crates/block-ui/src/setup/first_run_tests.rs`, I read the complete `initialization_opens_the_setup_center_and_a_report_only_reports_a_count` journey and its `inspect_quick_details_and_return_to_candidate` helper. Nested Escape returns to the candidate; root Escape returns to Game, and Enter reopens the root Drawer. The test then clicks the center of the rendered `drawer-close`, settles GPUI, and observes logical dismissal on Overview. Lines 561–568 require the rendered `setup-game` node’s `focused()` to equal `Some(true)` before any subsequent focus-moving input. A missing node, missing focus observation or unfocused Game would fail. The following empty-catalog, unchanged `options.txt`, single source entry, and retained manual draft entity/value checks still execute. Only the Escape path has an Enter re-entry check.

## Byte provenance

Read `task-8-root-close-focus-claim.md` and `task-8-root-close-focus-code-review.md` in full (evidence filenames here are relative to `.omo/evidence/add-game-native-parity/`). I hashed the source as raw bytes, inspected the eight-line block including its final newline, and hashed the untouched prefix and suffix concatenated **in memory**, excluding 305 bytes starting at zero-based offset 23,691. No source was rewritten.

| Image | Independently computed SHA-256 |
|---|---|
| Current file, before and after the run | `ee1f84781aba3a1d8bdb23ddb6a92794ef863198807a5735d7084ed36b61dd3b` |
| Current file less only lines 561–568 | `65dd11fa35eebe48d58142eafad44bb93f1942035c51d6e4fadd8ff35572654f` |

Both match the claim and code review; the latter also matches the source digest recorded in `task-8-java-unassessed-gate.md`. This comparison establishes the delta for this file, not a workspace-wide fingerprint.

## Independent run and cleanup

In the existing Darwin ARM64 GPUI lane, with existing compiler/dependency caches and build target, `CARGO_NET_OFFLINE=true`, and fresh scratch `HOME` and `TMPDIR`, I ran exactly:

```sh
cargo test --locked --offline -p block-ui --lib -- --exact first_run_tests::initialization_opens_the_setup_center_and_a_report_only_reports_a_count
```

**Terminal status: completed, exit 0. Cargo exit 0; 1 test ran and passed, 0 failed, 0 ignored, 0 measured, 640 filtered out; test time 0.30 s.** The runner printed the requested full name and `ok`. The executed `target/debug/deps/block_ui-1fe09623da226e98` also contains the diagnostic specific to the added assertion. This was a cached test-profile run, not a clean build.

`pmset -g assertions` showed `PreventUserIdleSystemSleep` for the gate-owned `/usr/bin/caffeinate -i -t 900`, PID 57671, before Cargo ran (Cargo deadline 750 s). After Cargo exited, the gate terminated and waited for that child (SIGTERM, wait status −15); `ps -p 57671` returned 1 with no PID row, and `pmset` no longer listed that owner. Verified `/tmp/block-root-close-gate-775j3zks` absent after teardown.

## Programming and remove-ai-slops review

**Retain the assertion.** A pointer dismissal that leaves focus on a fallback can satisfy the pre-existing dismissal check and the earlier keyboard sequence. The later pointer click on Game could mask that failure. The exact positive expectation is independent of the discovery fixture; it checks delivered focus, not a flag, removed code, input transcript, private handle or callback order. No tautology, copied implementation, redundant test declaration, test-only interface, new production extraction, parsing or normalization. The typed `Option<bool>` comparison does not silently default a missing observation. The existing broad test name and oversized file (2,652 nonblank/non-comment lines by the skill measure) remain maintenance costs, not reasons to refactor this test-only slice.

I cross-checked the Game row and Quick root in `crates/block-ui/src/setup/first_run.rs` and `crates/block-ui/src/games/quick_import.rs`, the header callback and focus retirement in `crates/block-ui/src/overlays/drawer.rs`, revision-scoped dismissal in `crates/block-ui/src/overlays/overlays.rs`, and neighboring generic Drawer coverage in `crates/block-ui/src/overlays/drawer_tests.rs`. The latter does not substitute for observing this specific Overview trigger after this pointer action. The independent code review explicitly covers the four programming test questions, Rust and size considerations, and the overfit classes: cannot-fail/removal certificates, mock/fabricated outcomes, implementation mirrors, source/prose pins, input replay, duplication and unnecessary seams. My finding agrees with its retain mark; no mutation was performed.

**Evidence limits:** This is settled **rendered GPUI focus at 360×720 with reduced motion**. It is not OS or accessibility focus, a visible focus-ring check, native animation timing, or Enter activation after ×. No native/manual QA, remote host, full suite, formatter, Git, network, extra checkout, or real game data was used. No independent manual matrix or notepad was supplied for this slice; neither is necessary to establish the scoped GPUI result. Full Row 8 and native parity are not approved by this gate. This report is the only authored artifact.
