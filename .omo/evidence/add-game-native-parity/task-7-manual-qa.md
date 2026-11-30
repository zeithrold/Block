# Row 7 — current-build native manual QA · macOS ARM64 · November 28, 2026

**Verdict: FAIL (blocked before build or launch; 7-NATIVE stays open).** The approved Cua Driver CLI could not connect to its macOS daemon. Both `check_permissions` and `status` exited 1. This run did **not** establish whether the screen is locked or whether capture is currently denied. No capture, GUI input, alternate automation route, permission change, or replacement daemon was attempted. Missing prerequisite: the approved Cua Driver service reachable with an unlocked desktop and authorized capture/input for the isolated QA run.

## Executable identity and chronology

- **Intended:** a fresh `CARGO_NET_OFFLINE=true cargo build --locked -p block-app --bin block` from this existing checkout, then ordinary `target/debug/block --data-dir "$QA_ROOT"` with a verified disposable library/cache and no live catalog. The preflight prevented that build. Fresh-build SHA-256: **not available**.
- **Existing on disk, measured independently:** ordinary `target/debug/block` was an ARM64 Mach-O, link count 1, SHA-256 `6ce134935ba67c375067a12d0a55852ddf24ed7afda0b87f4fcb30b16f2cd29c`. Checkout HEAD `4b3b845fc7da39ed162ef666538d3b10784df395`; tracked binary-diff SHA-256 at inspection `13cd260800bf6bcd5cc34af1f739c3eb13e1c36f4ea0b5497e7ecca2849f4d33`; empty index. This on-disk hash is not an attestation that the artifact was built from this checkout's current contents. No scene executable or old scene hardlink was used.
- **Actually launched this attempt:** none. No PID, process executable hash, or built-to-running match exists.
- **Historical, not native acceptance for this run:** I read the row-7 plan, complete executor ledger, and both full independent gate reports, then cross-checked their hash/receipt lines against the current artifact. The old save (`32299026…`) was AX-only with no PNG and a catalog whose selection happened to be 26.3; the later `85bf8338…` window was reported locked with no input; `0ced22b5…` was build-only in attempt 2. All differ from the current on-disk hash. These are historical receipts, not replays or fresh inspections of their removed QA data.
- **Separate lower-level evidence:** attempt 2 approved the scoped Forge exact promotions/status, unknown-vs-preview, badge restoration/stale-generation, and wizard/recents checks. The fixed preset and `releaseTime` discrimination also have prior GPUI evidence. No provider, GPUI, or engine tests were repeated here; none is promoted to native evidence.

## manualQa

### surfaceEvidence

| Scenario id | Criterion reference | Surface | Exact invocation or blocked entry path | Verdict | artifactRefs |
|---|---|---|---|---|---|
| R7-00 | 7-NATIVE · approved desktop preflight | macOS Cua Driver CLI | `cua-driver call check_permissions '{"prompt":false}'`; `cua-driver status`. Conditional `get_desktop_state` invocation is recorded in the preflight procedure and was not reached. | FAIL — approved daemon unavailable; neither desktop lock nor current permission status established | A1, A2 |
| R7-01 | 7-NATIVE · binary identity | Local build artifact / process identity | Executed `file target/debug/block`, `stat -f '%N inode=%i link_count=%l size=%z modified=%Sm' target/debug/block`, `shasum -a 256 target/debug/block`. Blocked before `CARGO_NET_OFFLINE=true cargo build --locked -p block-app --bin block` or launch. | FAIL — on-disk hash verified only; no intended fresh hash or running hash | A1, A2 |
| R7-02 | Row 7 follow-up · fixed 26.3 Vanilla | Native first-run Block | Blocked before `target/debug/block --data-dir "$QA_ROOT"` → Game → Recommended setup. Needs a disposable offline catalog with a first eligible release other than 26.3; assert label and draft both say 26.3 Vanilla. | FAIL — no approved GUI session or verified offline fixture on a running app; no input/PNG | A1 |
| R7-03 | Row 7 · displayed release date | Native version picker/details | Same ordinary entry → Game → Custom setup → Minecraft version/details. Needs offline version record with distinct `time` and `releaseTime`; read rendered date. | FAIL — no approved GUI session; no rendered date observed | A1 |
| R7-04 | 7-FORGE, 7-STATUS-RESTORE · distinct markers / filtering / cancel-reopen | Native Loader editor | Same ordinary entry → Custom setup → select fixture game → Loader → Forge → inspect full list → filter to Recommended and then an unpromoted row → Cancel → reopen Loader. Needs offline Forge fixture with two different promotions plus an old build. | FAIL — no approved GUI session; no displayed marker, filter, or rollback observed | A1 |
| R7-05 | 7-NATIVE · native save and persisted state | Native first-run save + isolated disk | Same ordinary entry → Game → Recommended setup → Save game setup, **if** the fixture satisfies normal save eligibility; then reopen isolated catalog/preferences and check saved 26.3 Vanilla and recent version under the validated root. | FAIL — no approved GUI session, fixture eligibility check, save, or disk state to verify | A1 |

### adversarialCases

| Scenario id | Criterion reference | Adversarial class | Expected behavior / scope | Verdict | artifactRefs |
|---|---|---|---|---|---|
| R7-A1 | 7-FORGE / Loader filter | malformed_input | A nonmatching filter yields no matching build, never a fabricated promotion. | FAIL — native input blocked by R7-00 | A1 |
| R7-A2 | Row 7 | prompt_injection | No model instruction channel in the native setup/catalog flow. | not_applicable | — |
| R7-A3 | 7-STATUS-RESTORE | cancel_resume | Filter, cancel, and reopen preserve accepted Forge promotions without committing the discarded choice. | FAIL — native input blocked by R7-00 | A1 |
| R7-A4 | 7-STATUS-RESTORE | stale_state | Restored badges stay with the compatible catalog; an obsolete response cannot override them. Native generation check would additionally need a controllable offline provider response. | FAIL — native input blocked by R7-00 | A1 |
| R7-A5 | 7-NATIVE · existing checkout guard | dirty_worktree | Inspect the existing dirty checkout without staging or mutating it; don't equate an existing binary with the source snapshot. | PASS — read-only HEAD/diff/index plus binary inspection; no checkout, build, or index writes in this run | A2 |
| R7-A6 | 7-NATIVE · runner guard | hung_or_long_commands | Preflight is bounded and fails closed; no build, GUI wait, or sleep inhibitor survives a blocked preflight. | PASS — 25-second ceiling, driver exited 1 immediately; no long operation started | A1, A2 |
| R7-A7 | 7-NATIVE · reproducibility | flaky_tests | Repeated fresh native operation must not be replaced by rerunning already-passing provider/GPUI tests. | FAIL — no first complete native execution to repeat | A1 |
| R7-A8 | 7-NATIVE · provenance | misleading_success_output | A historical AX save or build-only receipt cannot stand in for a matching current launched executable or successful save. | PASS — current artifact hashes differently from all three prior receipts; neither launch nor save claimed | A2 |
| R7-A9 | 7-STATUS-RESTORE | repeated_interruptions | Repeat cancel/reopen without losing accepted badges or persisting discarded edits. | FAIL — native input blocked by R7-00 | A1 |

### artifactRefs

| ID | Kind | Description | Path (relative to checkout) |
|---|---|---|---|
| A1 | CLI transcript | Nonprompting preflight and explicit stop; no capture attempted | `.omo/evidence/add-game-native-parity/task-7-current-native-qa-preflight.txt` |
| A2 | CLI/data transcript | Driver status, host, repository identity, file identity and hash, historical receipt cross-check, temporary PNG absence | `.omo/evidence/add-game-native-parity/task-7-current-native-qa-provenance.txt` |

Toolkit JS status returned `ULW_LOOP_PLAN_MISSING` and no `currentAttemptDir`, so the caller's row-7 evidence directory is used. Interactive desktop scenarios never started, so there are no screenshots or native action logs to submit for visual comparison or independent review. No QA data root, app process, background runner, or sleep inhibitor was created. The preflight PNG path was confirmed absent. No catalog/network access, login, saved user data, distribution, remote access, staging, commit, or product edits. Linux ARM64 and Windows AMD64 native results are **not established by this run**.
