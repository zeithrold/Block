# Row 7 — Linux ARM64 native QA · November 28, 2026

**Verdict: FAIL (blocked at source provenance; no product failure observed; 7-NATIVE remains open).** No reviewed, source-only forward patch tied to the named host checkout's exact HEAD, with a safely reversible delta, was supplied or found in the Row 7 evidence. The existing Mac checkout is mixed: both Row 7 and unrelated tracked and untracked work are present, including shared files with protected pre-existing hunks. Its HEAD was `4b3b845fc7da39ed162ef666538d3b10784df395`; the tracked binary-diff SHA-256 was `f0d9778a2fd9547049c0c8958df2fc807867f48f45f74c3bee630107c5fccbda` on both reads. That digest excludes untracked files and is not a transfer artifact. It differs from the Mac native-preflight record (`13cd2608…`) and the earlier build-only record (`f8e219d7…`). The later Quilt review validates a headless test insertion, not a buildable reviewed source delta from the host baseline. No mixed diff or cherry-picked guess was sent.

The authorized target is `LINUX_ARM64_SSH`, existing `~/block-test-src`. The historical host preflight reported Linux/aarch64, clean checkout at `31ec17b848c7f1605c8a28f2883c2ac18fea90fa`, and an active local graphical session; it expressly did not establish idleness, writability or usable capture/input. I stopped after the local source gate, so live host HEAD, state and approved desktop route remain **unknown**, not denied. Source authorization in `docs/next-tasks.md` establishes permission to send reviewed scoped source, not which bytes can be sent. The macOS daemon failure, old AX-only save, locked window, and build-only receipt are not Linux evidence; the separate headless badge/preset/date/Quilt evidence is not native input or pixels.

## manualQa

### surfaceEvidence

| Scenario id | Criterion reference | Surface | Exact invocation or blocked entry path | Verdict | artifactRefs |
|---|---|---|---|---|---|
| L7-P1 | 7-NATIVE · source identity and scope | Existing Mac checkout · read-only Git/provenance | `GIT_MASTER=1 GIT_OPTIONAL_LOCKS=0 git rev-parse --verify HEAD`; `GIT_MASTER=1 GIT_OPTIONAL_LOCKS=0 git -c core.fsmonitor=false status --porcelain=v1 --untracked-files=all`; `GIT_MASTER=1 GIT_OPTIONAL_LOCKS=0 git diff --binary --no-ext-diff --no-textconv HEAD` piped to `shasum -a 256`; checked Row 7 evidence filenames and reviewed scope. | FAIL — exact reviewed transferable bytes and rollback not established | A1, A2, A3, A4, A5 |
| L7-P2 | 7-NATIVE · named host and approved surface | `LINUX_ARM64_SSH`: existing checkout and native desktop | No invocation; stopped at L7-P1. Needs live exact HEAD, idle/clean/writable checkout, checked forward/reverse patch and approved reachable input/capture. | FAIL — blocked; no current host observation | A1, A2 |
| L7-P3 | 7-NATIVE · ordinary build and fixture isolation | Linux ARM64 Block binary/process and fixture storage | Planned, **not run**: `CARGO_NET_OFFLINE=true cargo build --locked -p block-app --bin block`; `target/debug/block --data-dir "$QA_ROOT"`; compare file SHA-256 with `/proc/<pid>/exe`. Needs validated disposable library/cache and an offline synthetic catalog. | FAIL — blocked; no binary/fixture/process identity | A1 |
| L7-01 | Row 7 follow-up · fixed 26.3 Vanilla | Native first-run | Blocked entry: ordinary launch → pointer Game → Recommended setup; compare visible label and draft with fixture whose first eligible release is not 26.3. | FAIL — blocked; no input or screenshot | A1 |
| L7-02 | Row 7 · `releaseTime` | Native version picker and details | Blocked entry: ordinary launch → Game → Custom setup → Minecraft version → select synthetic version with different `releaseTime` and `time` → inspect displayed date. | FAIL — blocked; no rendered date | A1 |
| L7-03 | 7-STATUS | Native Loader editor and Setup | Blocked entry: Custom setup → Loader → Quilt → choose/apply an unknown stability build, then explicitly false control; compare Setup labels. | FAIL — blocked; no rendered labels | A1, A5 |
| L7-04 | 7-FORGE, 7-STATUS-RESTORE | Native Loader editor | Blocked entry: Custom setup → compatible game → Loader → Forge → inspect distinct Latest/Recommended → keyboard filter to Recommended, then old build → Escape/Cancel → reopen. | FAIL — blocked; no keyboard, markers or rollback observed | A1, A4 |

### adversarialCases

| Scenario id | Criterion reference | Adversarial class | Expected behavior | Verdict | artifactRefs |
|---|---|---|---|---|---|
| L7-A1 | 7-FORGE | malformed_input | Nonmatching search has no results and never promotes an unrelated build. | FAIL — blocked before native input | A1 |
| L7-A2 | Row 7 | prompt_injection | No model instruction channel in the native catalog/setup flow. | not_applicable | — |
| L7-A3 | 7-STATUS-RESTORE | cancel_resume | Cancel then reopen restores accepted badges without committing discarded input. | FAIL — blocked before native input | A1 |
| L7-A4 | 7-STATUS-RESTORE | stale_state | A late response cannot replace the accepted compatible catalog. | FAIL — blocked; native app and controllable response fixture not established | A1 |
| L7-A5 | 7-NATIVE · source guard | dirty_worktree | Do not transfer the mixed source tree or overwrite unrelated tracked, untracked or ignored work. | PASS — read-only provenance checks identified mixed work; stopped without any transfer or host writes. This is a local safeguard result, not remote rollback proof. | A1 |
| L7-A6 | 7-NATIVE · runner guard | hung_or_long_commands | A long native build/run reaches a terminal outcome or is stopped with owned-resource cleanup. | FAIL — blocked before build/run; no long operation started | A1 |
| L7-A7 | 7-NATIVE · reproducibility | flaky_tests | Independently repeat a completed native flow without substituting headless retries. | FAIL — blocked before first native flow | A1 |
| L7-A8 | 7-NATIVE · evidence guard | misleading_success_output | Do not accept prior macOS, headless or build-only output as a Linux native pass. | PASS — verified separate artifact scopes and rejected reuse as native proof | A1, A3, A4, A5, A6 |
| L7-A9 | 7-STATUS-RESTORE | repeated_interruptions | Repeat cancel/reopen without losing accepted status or persisting discarded changes. | FAIL — blocked before native input | A1 |

### artifactRefs

| ID | Kind | Description | Path |
|---|---|---|---|
| A1 | CLI transcript | Fresh local HEAD/status/diff digest, evidence directory listing and toolkit status | `.omo/evidence/add-game-native-parity/task-7-linux-arm64-local-preflight.txt` |
| A2 | Historical preflight | Prior named host checkout and limited desktop signal | `.omo/evidence/add-game-native-parity/native-host-readonly-preflight.md` |
| A3 | Historical CLI transcript | macOS daemon failure and independently measured on-disk binary identity | `.omo/evidence/add-game-native-parity/task-7-current-native-qa-provenance.txt` |
| A4 | Historical independent gate | Forge, date, preset and storage scopes; explicit native blocker | `.omo/evidence/add-game-native-parity/task-7-gate-attempt-2.md` |
| A5 | Historical independent gate | Selected Quilt semantics in engine-less headless GPUI; not native visuals or interaction | `.omo/evidence/add-game-native-parity/task-7-quilt-unknown-rendering-gate.md` |
| A6 | Historical executor ledger | Original AX-only, locked-window and later build-only receipts with distinct hashes | `.omo/evidence/add-game-native-parity/task-7-add-game-native-parity.txt` |

**Cleanup and next prerequisite:** Toolkit JS status returned `ULW_LOOP_PLAN_MISSING` and no `currentAttemptDir`; used the requested fallback report path. Only the local QA transcript and this report were written; no remote connection, refs, source transfer, product edits, build, GUI, evidence capture, fixture data, or background tasks. No remote changes to restore and no live restoration claim. To resume, establish the named checkout's live HEAD and obtain a reviewed, exact-base, source-only patch including only reviewed dependencies; prove forward/reverse safety and approved desktop capture/input before mutation. No applicable native scenario was credited as passed.
