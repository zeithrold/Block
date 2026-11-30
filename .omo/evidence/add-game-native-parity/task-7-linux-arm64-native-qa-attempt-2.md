# Row 7 native QA · Linux ARM64 · attempt 2 · November 28, 2026

**Scoped verdict: PASS — fixed 26.3 Vanilla first-run preset when the catalog is unavailable. Row 7 remains open beyond this case.** On Debian/KDE Xwayland, the real Block desktop showed `Minecraft 26.3 · Vanilla` on Recommended setup. Clicking it opened an unsaved draft with version `26.3` and loader `Vanilla`. Tab moved visible focus from the name field to the Minecraft version row. The real app's manifest connection received a synthetic loopback-only 403, with no upstream forwarding. This case discriminates against the base's reviewed unavailable-catalog fallback to `1.21.1` (source trace, not a baseline GUI execution). It does not verify a different **populated** catalog, a successful save, platform/game compatibility, preparation, or gameplay.

## Source, build, isolation and rollback

- Named host `LINUX_ARM64_SSH`, existing `~/block-test-src`: Linux/aarch64; clean at `31ec17b848c7f1605c8a28f2883c2ac18fea90fa` (tree `0cf2e282078c4a52b25170ef6d09d074ce47f0c8`), no index lock/visible checkout occupant and writable. All 14 live preimages were regular, single-link files, owned and writable, mode `0664`, with writable parents. An initial `0644` check failed before desktop discovery; the follow-up established the actual mode and preserved it. Git's `100644` mode means regular/non-executable, not filesystem mode `0644`.
- Read both binding reports in full. Independently reproduced the binding manifest SHA-256 `bbbdadac47831075f0fd73f31741b2b97104cd2860f0d0cfa5ef49694dc7260e`, selected scope fingerprint `4c51087c2a8cd5e6483f3604333eabd748e02c46340f5ee75e91fff105cc96e1`, and all **53 hunks across 14 files**. Exact transported unified patch SHA-256 `ac27beabdf5aa1ba6c027036b5572c34533d9966bccfc32ca6a89dab72b34198`. Before mutation on the live host, `git apply --check` accepted it, every in-memory result matched its approved whole-file hash, and reversing all 53 hunks restored the 14 live preimages byte-for-byte. The mode-preserving application verified the actual postimages before building. No Row 1/2, unrelated edits, docs, data or Git metadata were included; no import-recents coverage was counted.
- Installed Spectacle and Xwayland control were confirmed against an owned `xmessage` window first; its screenshot is a tool preflight, not Block evidence. The actual Block capture used the same authorized route for exact window `29360129`, verified against PID `35823` before every action. Screenshots are 362×722 compositor captures of a 402×762 Xwayland drawable; pointer coordinates account for the 20 px insets. Four screenshots were opened and inspected directly; no build-only claim and no broader visual acceptance.
- Fresh ordinary locked offline build in a task-owned target finished in **2m 03s**, exit **0**. The resulting ELF ARM aarch64 binary and `/proc/35823/exe` both had SHA-256 `a85265b0d8279b0ca8e592528c667ba4b0ed51fb14584346615ae4ace62c78f9`. The build feature set and lockfile were unchanged; the executable was moved out of the owned target for launch, not substituted with a scenario or scene binary.
- Exact ordinary argv: `/var/tmp/block-r7-a2-o7kiie4n/block --data-dir /var/tmp/block-r7-a2-o7kiie4n/data`. Explicit canonical `data/games` and `data/qa-cache` were separate, under that root; `HOME`, XDG data/config/cache/state and `TMPDIR` were task-owned. A real app storage lease and metadata directory in `data/qa-cache`, plus the observed manifest CONNECT, verified use of the isolated paths. The synthetic forward-denying proxy returned one HTTP 403 for the version-catalog CONNECT, no upstream, no auth. Pre/post data readback was empty for library entries, recents and accounts. No save action executed.
- Restored checkout **before GUI launch** and independently rechecked after desktop teardown: HEAD unchanged, status clean including untracked entries, index lock absent, all 14 original hashes and modes restored. The app was terminated by the owned runner after observation (exit from SIGTERM, not a normal user exit); the fixture server stopped; probe and Block PIDs and their owned roots were independently absent. The pre-existing checkout target and ignored data were not used for the build. No Git push/fetch/commit, refs, extra source directory, permission change, credentials, or real player data. The previous QA report was not overwritten.

## manualQa

`A*` artifacts are in `.omo/evidence/add-game-native-parity/`. `desktop-runner.py` below is the full-named evidence helper in A14; A8/A9 record the exact native invocations. `not_run` is not a pass.

### surfaceEvidence

| Scenario ID | Criterion | Surface | Exact invocation / scope | Verdict | artifactRefs |
|---|---|---|---|---|---|
| L7-2-P1 | 7-NATIVE · target identity | Named host SSH / existing checkout | Bounded strict `ssh -T … "$LINUX_ARM64_SSH" 'timeout 14s bash -s'`; `uname -sm`, `GIT_MASTER=1 git -c core.fsmonitor=false rev-parse --verify HEAD`, `status --porcelain=v1 --untracked-files=all`, process and session inventory; A1/A3 retain full input. | PASS — exact live target, clean/idle/writable checks | A1, A3 |
| L7-2-P2/P6 | 7-NATIVE · approved scope, exact forward/reverse | Local Git objects and live checkout | `python3 …/task-7-linux-arm64-attempt-2-build-runner.py check`; remote `GIT_MASTER=1 git -c core.fsmonitor=false apply --check --whitespace=nowarn` and exact forward/reverse from live preimages. | PASS — 53 in both directions, 14 approved results and restored live preimages before mutation | A2, A6, A13 |
| L7-2-P4 | 7-NATIVE · approved desktop control | KDE Xwayland disposable `xmessage` | Exact probe `xdotool search`, activate, `spectacle -b -n -a -e -S -o <owned-probe>/probe.png`, recheck focus, `xdotool key Return`. | PASS — verified screenshot and xmessage action exit `42` | A4, A5 |
| L7-2-P5/B1 | 7-NATIVE · actual build | Linux aarch64 terminal | `CARGO_NET_OFFLINE=true cargo metadata --locked --offline --format-version 1`; `python3 …/task-7-linux-arm64-attempt-2-build-runner.py build` → `CARGO_NET_OFFLINE=true CARGO_BUILD_JOBS=2 CARGO_TARGET_DIR=<owned-root>/target cargo build --locked --offline -p block-app --bin block`. | PASS — locked build exited 0; not counted as native interaction | A6, A7, A13 |
| L7-2-N1 | Row 7 · fixed 26.3 Vanilla unavailable-catalog case | Ordinary Block setup, real window and loopback failure fixture | `desktop-runner.py start`; `shot overview` → `click 170 320` → `shot game-choice` → `click 172 202` → `shot preset-draft`. | PASS — build/process identity match; label and fresh draft both visible as 26.3 Vanilla | A8, A9, A10, A11, A12, A14 |
| L7-2-N2 | Row 7 · keyboard and draft side effects | Same native draft and isolated disk | `desktop-runner.py key Tab` → `shot preset-keyboard` → `finish`. | PASS — focus moved to version row; no save, catalog entry, recents or account written | A8, A9, A12, A14, A15 |
| L7-2-R1 | 7-NATIVE · rollback and owned cleanup | Existing checkout/read-only final SSH | Supervisor reverses all scoped hunk results; independent `GIT_MASTER=1 git -c core.fsmonitor=false rev-parse --verify HEAD`; `status --porcelain=v1 --untracked-files=all`; 14 hashes/modes and owned dirs/PIDs verified. | PASS — original HEAD, clean, bytes/modes exact, owned resources absent | A7, A8, A16 |
| L7-2-U1 | Row 7 · populated-catalog fixed preset and displayed `releaseTime` | Ordinary native version surfaces | No invocation. Loopback fixture denied the catalog request; no populated fixture with a different first version and distinct `time`/`releaseTime` was established. | not_run | A8 |
| L7-2-U2 | 7-STATUS / 7-FORGE / 7-STATUS-RESTORE | Native Loader editor and Setup | No invocation. No tunnel/provider fixture supplied Quilt stability or distinct Forge promotions / late response. | not_run | A8 |
| L7-2-U3 | Row 7 · successful save/recents/restart | Ordinary Block and isolated persistence | No save or restart; check stopped at unsaved draft. The import-recents regression is excluded from this source selection. | not_run | A8, A9 |

### adversarialCases

| Scenario ID | Criterion | Adversarial class | Expected behavior | Verdict | artifactRefs |
|---|---|---|---|---|---|
| L7-2-A1 | Row 7 · catalog parsing/search | malformed_input | Reject malformed catalog contents without inventing a release or label. | not_run — synthetic fixture denied transport; no malformed body was delivered | A8 |
| L7-2-A10 | Row 7 · unavailable catalog | unavailable_catalog | Fixed preset remains usable when the catalog is unavailable. | PASS — observed synthetic 403 followed by actual 26.3 Vanilla label and draft | A8, A11, A12 |
| L7-2-A2 | Row 7 | prompt_injection | No model instruction channel in setup/provider handling. | not_applicable | — |
| L7-2-A3 | 7-STATUS-RESTORE | cancel_resume | Cancel/reopen restores accepted badges and discards pending changes. | not_run — no Forge fixture | A8 |
| L7-2-A4 | 7-STATUS-RESTORE | stale_state | Obsolete result cannot replace the accepted catalog after switching/cancelling. | not_run — no controlled stale response | A8 |
| L7-2-A5 | 7-NATIVE | dirty_worktree | Exclude mixed local work; apply only to exact base, restore without changing unrelated files. | PASS — live exact clean base, scoped patch and 14 final preimages; no protected work included | A1, A2, A6, A16 |
| L7-2-A6 | 7-NATIVE | hung_or_long_commands | Bound owned work and record real terminal outcomes, not a running build. | PASS — bounded build and desktop both reported terminal exit, cleanup verified; no forced timeout exercised | A7, A8, A16 |
| L7-2-A7 | 7-NATIVE | flaky_tests | Independently repeat valid desktop journey to test reproducibility. | not_run — one native journey, no retry substituted | A8, A9 |
| L7-2-A8 | 7-NATIVE | misleading_success_output | Build-only output/historical receipts cannot pass the native scenario. | PASS — actual matching PID/window, physical surface actions, screenshots, state and cleanup | A7–A12, A15, A16 |
| L7-2-A9 | 7-STATUS-RESTORE | repeated_interruptions | Multiple cancel/reopen cycles preserve accepted state. | not_run — no loader fixture | A8 |

### artifactRefs

| ID | Kind | Description | Path (relative to this report) |
|---|---|---|---|
| A1 | CLI transcript | Strict SSH exact-base, occupancy, status, desktop inventory | `task-7-linux-arm64-attempt-2-host.txt` |
| A2 | CLI transcript | Local 53-hunk/14-file approved hash and reversal verification | `task-7-linux-arm64-attempt-2-selection.txt` |
| A3 | CLI transcript | Per-file original mode, hash and access, Spectacle capability readback | `task-7-linux-arm64-attempt-2-file-diagnostics.txt` |
| A4 | OS action transcript | Exact disposable-window screenshot and keyboard control | `task-7-linux-arm64-attempt-2-control.txt` |
| A5 | PNG | Composited control-probe window, not Block | `task-7-linux-arm64-attempt-2-control-probe.png` |
| A6 | CLI transcripts | Live patch dry run and offline dependency readiness | `task-7-linux-arm64-attempt-2-dry-run.txt`; `task-7-linux-arm64-attempt-2-build-preflight.txt` |
| A7 | CLI transcript | Applied exact-byte validation, actual build terminal result, identity and rollback | `task-7-linux-arm64-attempt-2-build.txt` |
| A8 | OS/CLI transcript | Running executable identity, actual fixture encounter, native actions, disk and terminal teardown | `task-7-linux-arm64-attempt-2-desktop.txt` |
| A9 | Action transcript | Exact bounded desktop invocations and saved artifact receipts | `task-7-linux-arm64-attempt-2-actions.txt` |
| A10 | PNG | Initial Set up Block overview, no configured game | `task-7-linux-arm64-attempt-2-overview.png` |
| A11 | PNG | Recommended setup card: Minecraft 26.3 · Vanilla | `task-7-linux-arm64-attempt-2-game-choice.png` |
| A12 | PNG | Unsaved draft: Minecraft 26.3 and Vanilla | `task-7-linux-arm64-attempt-2-preset-draft.png` |
| A13 | QA runner | Exact reconstruction, live checks, bounded build, rollback lifecycle | `task-7-linux-arm64-attempt-2-build-runner.py` |
| A14 | QA runner | Ordinary isolated launch, loopback denial fixture, exact native actions and cleanup | `task-7-linux-arm64-attempt-2-desktop-runner.py` |
| A15 | PNG | After Tab, focus visible at Minecraft version | `task-7-linux-arm64-attempt-2-preset-keyboard.png` |
| A16 | CLI transcript | Independent checkout/owned-resource readback | `task-7-linux-arm64-attempt-2-cleanup.txt` |

Toolkit status returned `ULW_LOOP_PLAN_MISSING`, no `currentAttemptDir`; used the requested evidence directory. The first overly strict `0644` diagnostic is retained separately in `task-7-linux-arm64-attempt-2-desktop-preflight.txt`. Neither the old blocked receipt nor historical headless checks were used as native PASS evidence. This is a bounded native execution report; no full visual dual-review, cross-platform acceptance, or release gate is claimed.
