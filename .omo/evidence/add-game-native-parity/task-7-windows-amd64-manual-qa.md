# Task 7 — scoped Windows AMD64 native QA

**November 28, 2026 · Blocked at desktop readiness.** The Windows shell confirmed AMD64 over the documented endpoint. A materially different, bounded route preflight checked for the existing Cua Driver status command rather than using `query session` or inferring readiness from Explorer. `Get-Command` did not resolve `cua-driver.exe` on the Windows SSH PATH, so its nonprompting `autostart status` was not invoked. The transcript has both remote markers and SSH/local exit 1 with stderr present; it is not proof that the driver is absent everywhere, that desktop access was denied, or that the desktop is locked. An explicitly identified, connected, unlocked and authorized test desktop remains unproven. The documented one-off interactive scheduled task was therefore not attempted. No additional host probe was made.

**Missing prerequisite:** an already-authorized, nonprompting route that attests the connected, unlocked Windows AMD64 test desktop for this run. This is an environment blocker, not an observed product failure. No Windows scenario passed; `7-NATIVE` remains open and no broad Row 7 verdict is made.

## manualQa

### surfaceEvidence

| Scenario id | Criterion reference | Surface | Exact invocation | Verdict | artifactRefs |
|---|---|---|---|---|---|
| W7-P0 | Desktop authorization/readiness before any mutation or input | Windows AMD64 documented SSH endpoint → installed desktop-driver status route | `python3 .omo/evidence/add-game-native-parity/task-7-windows-amd64-driver-status.py`; subprocess options and literal PowerShell in W7-S; invokes `cua-driver.exe autostart status` only if `Get-Command` resolves the application | **blocked** — CLI not resolved in that context; desktop readiness unknown | W7-S, W7-L, W7-H |
| W7-N1 | Row 7 scoped Quick Setup: with remote version catalog unavailable, Recommended says **Minecraft 26.3 · Vanilla** and opens a matching unsaved draft | Ordinary Windows AMD64 Block GUI and fixture boundary | No invocation: gated out before fixture, executable, window, or input could be selected | **blocked** — no authorized, connected, unlocked desktop; not run | W7-L |
| W7-N2 | Optional: before/after canonical disposable-root readback shows no new nested instance, recent version, or library entry | Windows AMD64 local TOML and fixture library | No invocation: no authorized launch or disposable root | **blocked** — not run | W7-L, W7-D |
| W7-N3 | Optional: real Tab traversal from the opened draft | Windows AMD64 Block GUI | No invocation: no authorized draft window | **blocked** — not run | W7-L |

### adversarialCases

| Scenario id | Criterion reference | Adversarial class | Expected behavior | Verdict | artifactRefs |
|---|---|---|---|---|---|
| W7-A0 | W7-P0 | Missing desktop-route evidence | Unknown authorization/readiness must prevent source, build, task registration and GUI input | **STOP observed** — driver route unavailable in SSH context; stopped without gated operations. Not a product pass. | W7-S, W7-L |
| W7-A1 | W7-N1 | Unavailable version catalog | Fixed preset and native draft agree on 26.3 Vanilla; no Save action | **blocked** — missing authorized desktop and matching binary/fixture | W7-L |
| W7-A2 | W7-N2 | False empty check on nested catalog or recents | Check actual `catalog.snapshot.instances` and preferences/library before and after; do not infer from a top-level key or the draft frame | **blocked** — no Windows live readbacks | W7-L, W7-D |
| W7-A3 | Transfer gate | Dirty, busy, nonwritable, colliding, or mismatched live checkout; unsafe rollback | Stop before apply unless exact base, idle, clean, writable, collision-free, forward hashes, and exact rollback are established on the host | **blocked** — live checkout verification not reached; no apply | W7-L, W7-G, W7-M |
| W7-A4 | W7-N1 | Successful submit/re-entry, duplicate submit, or late response after switching drafts | Submit/retry/switch behavior is outside this flow. | **not_applicable** — the scenario ends at opening one unsaved draft. | — |

### artifactRefs

Paths below are relative to `.omo/evidence/add-game-native-parity/`.

| Id | Kind | Description | Path |
|---|---|---|---|
| W7-S | invocation source | Exact bounded SSH and PowerShell driver-route preflight; resolves endpoint from its documented selector without retaining endpoint value | `task-7-windows-amd64-driver-status.py` |
| W7-L | command transcript | Fresh reduced SSH stdout, stderr presence, and exit statuses; no desktop capture | `task-7-windows-amd64-driver-status.txt` |
| W7-H | historical prerequisite report | Earlier inconclusive process-only Windows check; not current session evidence | `task-7-windows-amd64-desktop-preflight.md` |
| W7-G | historical approval | Scope gate binding the exact manifest to the approved baseline; not Windows applicability | `task-7-native-patch-scope-gate.md` |
| W7-M | historical manifest | Exact provenance and 14-path result-hash selection | `task-7-native-patch-provenance.md` |
| W7-D | historical disk gate | Linux attempt-3 comparison and nested-key measurement caveats; not evidence for Windows | `task-7-linux-arm64-unsaved-draft-disk-gate.md` |

## Scope/provenance and cleanup

Read `AGENTS.md`, `docs/test-platforms.md`, `native-host-readonly-preflight.md`, the previous Windows desktop preflight, the exact source-scope gate and provenance, and the Linux attempt-3 disk gate. Independently matched the local provenance file digest (`bbbdadac47831075f0fd73f31741b2b97104cd2860f0d0cfa5ef49694dc7260e`) to the gate and counted 53 selected hunks across 14 unique Rust paths on approved base `31ec17b848c7f1605c8a28f2883c2ac18fea90fa`. Verified that the historical Linux before/after TOMLs were byte-identical and parsed to only `[storage]`, not a persisted catalog. Neither check establishes any current Windows checkout or app behavior. A future Windows run must independently validate applicability and mode-preserving rollback before applying only the approved hunks, match the running ordinary AMD64 executable to its fresh locked/offline build, use a disposable canonical root/library/cache/home, and verify cleanup without touching ignored or unrelated files.

No interactive login, unlock, permission grant, install, service action, file transfer, Git operation, checkout write, build, scheduled task, fixture launch, app launch, GUI input, screenshot, or Windows data readback. No task-owned remote state was created that required rollback. The toolkit JS status check returned `ULW_LOOP_PLAN_MISSING` with undefined `currentAttemptDir`; records are local to the caller's assigned evidence directory.
