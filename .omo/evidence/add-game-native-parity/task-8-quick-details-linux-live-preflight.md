# Row 8 — Quick Details Linux ARM64 live preflight

**November 28, 2026, 07:13 UTC · read-only preflight completed; not ready for a live run.** The documented host and exact B checkout matched. All five raw preimages matched and the sixth path was absent. Status-only evidence supports the established Xwayland/Spectacle still route, not current permission to inject input or capture a specific window. **Blockers:** exclusive checkout use was not established (14 unreadable same-UID process references; no coordination lease), and no usable normal-motion recorder was established on this host (`capture-x11` and `ffmpeg` not on the SSH PATH). No native or Row 8 acceptance.

Read `AGENTS.md`, `docs/test-platforms.md`, the current host/authorization sections of `docs/next-tasks.md`, the full `task-8-quick-details-native-qa-patch-gate.md`, six-path `task-8-quick-details-native-qa-patch.md` receipt and native source gate. Independently measured the local saved patch: `3b22c6d31c451fc706898866d4bae607198f97815d3ee79511276c6fc190233a`, 21,966 bytes, 539 lines. The historical Row 7 still/control evidence and `docs/motion-platform-verification.md` are route context, not new evidence. The motion run’s `target/motion-verify/linux-arm64/source.txt` identifies the retired `LINUX_ARM64_VM_SSH` entry, not today's authorized entry, and describes a 30 fps XGetImage helper piped into FFmpeg. Historical KWin full-display `x11grab` was black and unprivileged ScreenShot2 was denied; neither was attempted here. Spectacle stills are not a motion substitute.

## manualQa

### surfaceEvidence

| Scenario | Criterion | Surface | Exact invocation | Verdict | artifactRefs |
|---|---|---|---|---|---|
| R8-LP1 | Authorized endpoint, Linux ARM64, exact historical checkout | Strict SSH / CLI | S1 → `uname -sm`; G1–G4 | PASS: Linux aarch64, canonical checkout and Git directory, exact B/tree | E1 |
| R8-LP2 | Clean checkout and source/build collision screen | Live Git/index and filesystem status | S1 → G5–G7 and `Path.lstat()` for `.git/index.lock` | PASS for checked scope: status empty, zero ignored entries in selected source/build paths, no index lock | E1 |
| R8-LP3 | Five regular preimages and truly absent new module | Live Git and filesystem | S1 → G8–G10; Python `Path.lstat`, `os.open(O_RDONLY\|O_NOFOLLOW\|O_NONBLOCK)`, `os.fstat`, raw SHA-256 and Git-format SHA-1; `lstat` on Q | PASS for observed bytes/modes/topology; no exclusive-access claim | E1 |
| R8-LP4 | Idle and exclusive checkout | Live `/proc` and Git lock status | S1 → same-UID `/proc/<pid>/{comm,cwd,exe}`, excluding probe and parent, final `.git/index.lock` `lstat` | blocked: no matching visible user/build process and no index lock, but 14 references were unreadable; no exclusivity proved | E1 |
| R8-LP5 | Established desktop route appears usable by status only | KDE/logind and authenticated Xwayland status | S1 → D1–D3 | PASS for status signals only; input, capture and GPUI launch did not run | E1 |
| R8-LP6 | Normal-motion capture path appears usable | Documented recorder inventory on live SSH PATH | S1 → D4 | blocked: the documented XGetImage/FFmpeg pipeline was not found on PATH; no current approved alternative or recording verified | E1 |

### adversarialCases

| Scenario | Criterion | Class | Expected behavior | Verdict | artifactRefs |
|---|---|---|---|---|---|
| R8-LA1 | Base/cleanliness | stale_base_or_dirty_checkout | Do not advance on wrong HEAD/tree, dirty index/worktree, scoped ignored collision or lock | not_run: live checkout was clean; injecting adverse checkout state was prohibited | E1 |
| R8-LA2 | Candidate paths | symlink_or_preimage_collision | Reject redirected parent, nonregular or mismatched tracked bytes, hardlink, or a present Q including a dangling link | not_run: no collision was present; creating an adverse entry was prohibited | E1 |
| R8-LA3 | Idle | misleading_success_output | Empty Git status and lack of visible activity must not pass exclusive access when `/proc` inspection has gaps | blocked: 14 unreadable references and no confirmed coordination | E1 |
| R8-LA4 | Motion | misleading_success_output | Do not count installed still capture tooling or X geometry as a working frame recorder | blocked: recorder prerequisite unresolved | E1 |
| R8-LA5 | Transport | host_identity_or_denial | Require known host key and noninteractive auth; no fallback or retry around denial | not_run: established host key was accepted; no transport denial was induced | E1 |
| R8-LA6 | Probe input | prompt_injection | No model instruction channel in the fixed probe or its machine status fields | not_applicable | — |

### artifactRefs

| ID | Kind | Description | Path |
|---|---|---|---|
| E1 | Inline CLI/status evidence | Exact command evidence and observed live values below | `task-8-quick-details-linux-live-preflight.md#command-evidence-and-observed-values` |

## Command evidence and observed values

**S1.** Local `python3 -IB -` loaded only the unique documented `.env` endpoint value, required `user@host` and equality with an environment override if present, and invoked the following once via `subprocess.run(..., timeout=28)`. Endpoint and Xauthority path are omitted from output. Only the read-only status probe and the expected digest metadata went on stdin, not the patch or product source. No SSH PTY or multiplexing.

```sh
/usr/bin/ssh -T -oBatchMode=yes -oStrictHostKeyChecking=yes -oUpdateHostKeys=no -oClearAllForwardings=yes -oForwardAgent=no -oForwardX11=no -oConnectTimeout=6 -oConnectionAttempts=1 -oServerAliveInterval=4 -oServerAliveCountMax=2 -oControlMaster=no -oControlPath=none -oPermitLocalCommand=no "$LINUX_ARM64_SSH" 'timeout --kill-after=2s 20s python3 -IBu -'
```

`ssh_exit=0`, terminal marker `complete`, no SSH diagnostic. Remote `uname -sm` → `Linux aarch64`. `~/block-test-src` and its `.git` directory were canonical and matched Git’s outputs. B `31ec17b848c7f1605c8a28f2883c2ac18fea90fa`; tree `0cf2e282078c4a52b25170ef6d09d074ce47f0c8`. The following aliases document argv exactly; `PATHS` is the six full paths below in table order (not one argv string).

```sh
# Local, P = each of the five tracked full paths; B as above.
shasum -a 256 .omo/evidence/add-game-native-parity/task-8-quick-details-native-qa.patch
wc -lc .omo/evidence/add-game-native-parity/task-8-quick-details-native-qa.patch
GIT_MASTER=1 GIT_OPTIONAL_LOCKS=0 GIT_NO_LAZY_FETCH=1 GIT_NO_REPLACE_OBJECTS=1 git --no-pager cat-file blob "$B:$P" | shasum -a 256
# On host, from ~/block-test-src, pre-existing GIT_* variables removed.
# g = env LC_ALL=C GIT_TERMINAL_PROMPT=0 GIT_MASTER=1 GIT_OPTIONAL_LOCKS=0 GIT_NO_LAZY_FETCH=1 GIT_NO_REPLACE_OBJECTS=1 git --no-pager -c core.fsmonitor=false -c core.untrackedCache=false
g rev-parse --show-toplevel                                                        # G1
g rev-parse --absolute-git-dir                                                      # G2
g rev-parse --verify HEAD                                                           # G3
g rev-parse --verify 'HEAD^{tree}'                                                  # G4
g config --name-only --get-regexp '^filter\..*\.(clean|process)$'                    # G5
g status --porcelain=v1 -z --untracked-files=all --ignore-submodules=none              # G6
g ls-files -z --others --ignored --exclude-standard -- Cargo.toml Cargo.lock .cargo crates build.rs ':(exclude,glob)**/target/**' # G7
g ls-tree -z HEAD -- "${PATHS[@]}"                                                  # G8
g ls-files --stage -z -- "${PATHS[@]}"                                              # G9
g ls-files -v -z -- "${PATHS[@]}"                                                   # G10
```

No clean/process filter keys; porcelain output 0 bytes; ignored source/build screen 0 entries (not a full ignored-tree inventory); `.git/index.lock` absent at both samples. Same-UID `/proc` readback returned zero visible `cwd`/`exe` matches in checkout or adjacent bare repo, no named compiler/Block/Git candidates, and 14 unreadable references. This does not cover other users, all open file handles, or concurrent activity after the sample. No lock, retries, or escalation.

| Full path | HEAD/index Git blob or state | Observed live SHA-256 (matches independently derived B) |
|---|---|---|
| `crates/block-ui/locales/wizard.json` | `b8ef34d6e23ced6fbda9fc93588146f34ddac02c` | `3f398fd05bb77c79856212b51bf0635ef5b6eb4b75b1dd0eb94bb15e2fd2b177` |
| `crates/block-ui/src/games/import_games.rs` | `7144f7d6ff9924b3e143862c0578a62843821bc1` | `4783c9ddab39454f5036cca21bd30958614c22bcf3dc04e0901778a15a451544` |
| `crates/block-ui/src/overlays/drawer.rs` | `5463d47fa66b8ff20d269146ad6417dd5fb2b5d7` | `8c0c9894f7e5f7a66e1ec572602827ad0a51cd88661a241ed1bc4b1835de4d5c` |
| `crates/block-ui/src/overlays/overlays.rs` | `6edf6ba1cc80d6ec015c726951c4b132b0d0e5a6` | `092178cbcfe47c2b4264b3b724f0406ed47c925250dc6f6687280826c54585da` |
| `crates/block-ui/src/setup/first_run.rs` | `d0c7b7fa1237dfa97b4ef73c49f4d9bce8f4971c` | `1b6584e7814253a1d2aab88cf68cc424f50a4bd72b8bd673db21199c5095fb14` |
| `crates/block-ui/src/games/quick_import.rs` (Q) | absent in tree and index | `lstat` ENOENT (not a dangling link); canonical writable parent |

All five index entries were stage 0 and `H`; the tree/index Git mode was `100644`. Actual Unix mode was **`0664` on all five**, consistent with historical Row 7 live mode, not a reason to normalize to `0644`. All were regular, single-link, owned by the SSH user (`1000:1000`), writable with canonical directory components, stable over descriptor reads, and matched both expected raw SHA-256 and Git-format SHA-1. This is point-in-time mode/ownership evidence, not a full ACL/xattr or filesystem rollback receipt.

- **D1:** `loginctl list-sessions --no-legend`; per ID `loginctl show-session "$SID" -p User -p Type -p Remote -p Active -p LockedHint` → one same-UID active unlocked local Wayland session. Same-UID `/proc` gave one `kwin_wayland` and one Xwayland process with display/auth arguments. `/run/user/<uid>` had one `wayland-*` socket and a `bus` socket.
- **D2:** Python read `/usr/share/applications/org.kde.spectacle.desktop` for `X-KDE-DBUS-Restricted-Interfaces=...org.kde.KWin.ScreenShot2...` → present; `lstat` found no corresponding `~/.local/share/applications/org.kde.spectacle.desktop` override. `shutil.which` found `spectacle` and `xdotool`. Metadata is not a capture entitlement test.
- **D3:** `DISPLAY=<observed :1> XAUTHORITY=<same-UID Xwayland -auth argument> xdotool getdisplaygeometry` → exit 0, `1513 909`. Query only; no app/window targeted or activated.
- **D4:** `shutil.which` for `xdotool spectacle ffmpeg capture-x11 xdpyinfo` → `True True False False True`. This does not prove either missing tool absent from disk or rule out another route after separate approval.

## Recheck immediately before a separately confirmed run

1. Confirm authorization for exact patch transfer, writes, test and bounded rollback. Coordinate exclusive access with the host owner, revalidate the strict known-host endpoint and hold the agreed checkout guard during mutation; if exclusivity still cannot be established, stop. Repeat B/tree, Git cleanliness and lock checks, source/build collision scan for the final build entrypoint, five raw path/owner/link/mode checks, and Q `lstat`/index absence. Resolve unexpected metadata before writing; preserve actual `0664` and owner/group. Repin the patch digest and all six paths and plan conditional restoration against exact postimages, with no broad reset or cleanup.
2. Recheck the same unlocked desktop/compositor, display geometry, runtime sockets and authorization; in the separately approved run prove input and capture against the exact owned PID/window. Establish an approved, available normal-motion recorder and verify nonblack, correctly bound intermediate frames plus timing before relying on it; ensure effective reduced motion is off. If the recorder or desktop route is unavailable or denied, stop rather than substitute stills or change permissions.
3. On separate authorization, confirm locked offline dependency availability and a fresh source-matched ARM64 ELF; attest `/proc/<pid>/exe`. Use the approved two-root fixture and ordinary first-run entry with disjoint owned binary, HOME, data/XDG and library paths and egress isolation. Verify exactly two candidates without unsolicited navigation, second literal resource path and `1.21.1`, neutral Java, Back→second row and ×→Setup Game by direct Enter, recorded normal motion, and unmodified registration/source state. Verify exact guarded rollback independently. Windows, accessibility and CJK acceptance are outside this preflight.

`agentToolkit.status()` returned `ULW_LOOP_PLAN_MISSING` and undefined `currentAttemptDir`; this specifically assigned report in the caller evidence directory is the sole retained local artifact. No patch/source transfer, apply/check-apply, host filesystem or Git write, build, app launch, desktop login/session creation, input, capture, installation, permission change, or credential output. No retry. No product scenario was run.
