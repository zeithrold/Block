# Row 7 Linux ARM64 · attempt 3 · unsaved-draft persistence follow-up

**PASS for the disk evidence gap only.** On the authorized Linux ARM64 desktop, opening Recommended setup and leaving it on the unsaved draft did not persist an instance. The actual disposable `block.toml` read before either click and while the same process remained on the draft was byte-identical (117 bytes, SHA-256 `447ab5e15760a972f24f008862dca76fa98a17e3274d937c73042f6f0b8c9401`). Both TOML files contained only `[storage]`: `catalog` was **absent**, not a persisted schema-2 empty catalog. On-disk schema and record count are therefore not present; the effective default instance count is zero. The separate library contained zero entries, and the recents field was absent (effective `[]`) both times. No Save or keyboard input occurred.

## Probe and native run

Read `task-7-linux-arm64-preset-native-gate.md` in full. Attempt 2 checked a root-level `instances` key instead of `catalog.snapshot.instances`; its pointer and Tab approval is unchanged, but its old no-instance assertion is not reused. The separate attempt-3 probe verifies that a present envelope has integer schema 2 and the expected `snapshot.instances` array of tables. The local test exercised an absent catalog, an explicit schema-2 empty catalog (persisted count 0), and ten malformed shapes. It proved that a benign one-record nested TOML payload passes the old wrong-key check but is rejected by the new check with count 1. The synthetic specimen stayed local and was not loaded into Block.

The strict SSH dry run found the named host's existing checkout at exact base `31ec17b848c7f1605c8a28f2883c2ac18fea90fa`, clean, idle by process inspection, with no index lock and writable allowed paths. Its regular non-executable files had original mode `0664`. The previously approved Spectacle/Xwayland route was live in one unlocked local session. The exact reviewed patch SHA-256 `ac27beabdf5aa1ba6c027036b5572c34533d9966bccfc32ca6a89dab72b34198` was pinned. `git apply --check` accepted it; all 53 exact hunks across 14 files passed forward hash checks and reversed byte-for-byte in memory against the live preimages before mutation. The runner checked the actual postimage hashes again before building. No Row 1/2, docs or unrelated source was included.

The ordinary locked offline build completed in 1m 55s with exit 0. The fresh ELF ARM aarch64 executable matched `/proc/45331/exe` (SHA-256 `2882340c1e5f02c35c2b8e7954672f51680577ea3c19338891d99509a0651dee`). Exact launch: `/var/tmp/block-r7-a3-2du9cqn7/block --data-dir /var/tmp/block-r7-a3-2du9cqn7/data`. The app created the storage lease and used the validated sibling directories `data/games` and `data/qa-cache` under that disposable root; the empty synthetic home was separate. The same declared loopback-only denial fixture returned one HTTP 403 to the app's Mojang version catalog CONNECT and never forwarded it upstream. It did not supply catalog contents. All three compositor PNGs were inspected, and both pointers targeted active window `29360129`, verified against PID `45331`. The final frame shows the draft and an untouched Save button. After this frame, `finish` read the actual TOML and preferences in the still-running app's data root; it then stopped the app and fixture. The raw TOML files were retained separately and independently parsed and compared locally.

Source was restored before GUI launch, then independently checked again: all 14 preimage SHA-256 values and `0664` modes, clean original HEAD including untracked status, no index lock, owned app PID and scratch root absent. Build and desktop supervisors reached terminal exit 0; the app itself was reaped by SIGTERM, not a normal user exit. Local sleep inhibitors were absent. The historical helpers and receipts were not edited. No push/fetch/commit, new checkout, trust or permission changes, credentials, or user data. No Tab, populated catalog, release date, loader labels, save/restart, import-recents, or Windows test in this attempt.

## manualQa

### surfaceEvidence

| Scenario | Criterion | Surface | Exact invocation | Verdict | artifactRefs |
|---|---|---|---|---|---|
| A3-P1 | Disk probe must distinguish absent, schema-2 empty and invalid | Local CLI | `python3 task-7-linux-arm64-attempt-3-disk-probe.py` | PASS: positive controls and malformed/nonempty negative controls | E1, E2 |
| A3-P2 | 7-NATIVE · approved exact base and rollback | Strict SSH, live checkout | `python3 task-7-linux-arm64-attempt-3-build-runner.py check`; live `GIT_MASTER=1 git -c core.fsmonitor=false apply --check --whitespace=nowarn` plus in-memory forward/reverse | PASS | E3, E4 |
| A3-B1 | 7-NATIVE · build/process identity | Linux aarch64 terminal and `/proc` | `python3 task-7-linux-arm64-attempt-3-build-runner.py build` → `CARGO_NET_OFFLINE=true CARGO_BUILD_JOBS=2 CARGO_TARGET_DIR=<owned-root>/target cargo build --locked --offline -p block-app --bin block`; compare SHA-256 of built and running file | PASS; not counted as desktop interaction | E4, E5, E6 |
| A3-N1 | Unsaved draft · no persisted instance or recents | Ordinary Block Xwayland window and actual disposable disk | `python3 task-7-linux-arm64-attempt-3-desktop-runner.py start`; same helper `shot overview` → `click 170 320` → `shot game-choice` → `click 172 202` → `shot unsaved-draft` → `finish`. Exact native `xdotool`/`spectacle` invocations in E6. | PASS: no Save; absent catalog and zero effective records, empty library and recents at both reads | E6–E12 |
| A3-R1 | Scoped rollback and cleanup | Independent read-only strict SSH | `GIT_MASTER=1 git -c core.fsmonitor=false rev-parse --verify HEAD`; `status --porcelain=v1 --untracked-files=all`; hash/stat all 14 files and verify scratch root and PID absent | PASS | E5, E6, E13 |

### adversarialCases

| Scenario | Criterion | Class | Expected | Verdict | artifactRefs |
|---|---|---|---|---|---|
| A3-A1 | Disk probe | malformed_input | Reject invalid envelope, schema, snapshot and instances-array shapes. | PASS (probe only) | E1, E2 |
| A3-A2 | Disk probe | misleading_success_output | A nested instance missed by the old check must fail the revised emptiness check. | PASS (local synthetic input, not a product test) | E1, E2 |
| A3-A3 | Source scope | dirty_worktree | Use only the approved exact patch on a clean live checkout; restore exact preimages and modes. | PASS | E3, E5, E13 |
| A3-A4 | Runner | hung_or_long_commands | Wait for bounded terminal outcomes and verify cleanup. | PASS; no forced timeout exercised | E5, E6, E13 |
| A3-A5 | Follow-up | prompt_injection | No model instruction channel in the disk probe or native fixture. | not_applicable | — |
| A3-A6 | Deferred loader/flow behavior | cancel_resume / stale_state / repeated_interruptions / flaky_tests | Not part of the single targeted persistence follow-up. | not_run | E6, E7 |

### artifactRefs

Paths are relative to this report and use prefix `task-7-linux-arm64-attempt-3-`.

| ID | Kind | Description | Path (after prefix) |
|---|---|---|---|
| E1 | QA helper | Revised TOML validation and self-test | `disk-probe.py` |
| E2 | CLI transcript | Positive controls, nested counterexample, malformed rejections | `probe-tests.txt` |
| E3 | CLI transcript | Live source/access checks, exact dry run, reverse proof | `dry-run.txt` |
| E4 | QA helper | Reviewed patch pin and bounded build/rollback | `build-runner.py` |
| E5 | CLI transcript | Actual patch/build and restoration receipts | `build.txt` |
| E6 | OS action and storage transcript | Process/fixture identity, exact actions, pre/post parsed data and shutdown | `desktop.txt` |
| E7 | Action transcript | Invocations, images, and raw TOML receipt | `actions.txt` |
| E8 | PNG | Actual overview before first click | `overview.png` |
| E9 | PNG | Actual Recommended setup before second click | `game-choice.png` |
| E10 | PNG | Actual unsubmitted draft with Save still visible | `unsaved-draft.png` |
| E11 | Raw TOML | Exact real disposable `block.toml`, live before input | `pre-block.toml` |
| E12 | Raw TOML | Exact real disposable `block.toml`, live after draft | `post-block.toml` |
| E13 | CLI transcript | Independent original HEAD, 14 preimages/modes and owned cleanup | `cleanup.txt` |

The separate desktop helper is `task-7-linux-arm64-attempt-3-desktop-runner.py`. This closes the concrete disk evidence gap, not full Row 7 or cross-platform acceptance.
