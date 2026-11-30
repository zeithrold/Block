# Linux ARM64 Cua Driver readiness — 2026-11-28

**Readiness: no (blocked).** The installed Cua Driver 0.65.0 client runs, and its read-only diagnostics could reach the existing authorized desktop context. The default Cua daemon endpoint reported no running daemon. Missing prerequisite: an already-running, reachable Cua Driver daemon attached to this existing desktop session. Daemon-to-desktop attachment was **not verified**. No native Add Game verdict.

Reviewed `docs/test-platforms.md`, `docs/next-tasks.md` (current `LINUX_ARM64_SSH` and Operations authorization), `qa-cua-driver-install.md`, and `task-8-quick-details-linux-live-preflight.md`. The receipts informed route selection; only the observations below determine this result. The upstream Cua CLI reference and tagged 0.65.0 implementation distinguish the local client `doctor` from the daemon `status` check; a successful `doctor` cannot substitute for daemon evidence.

## manualQa

### surfaceEvidence

| Scenario ID | Criterion | Surface | Exact invocation | Verdict | artifactRefs |
|---|---|---|---|---|---|
| LCR-1 | Documented host and native client | Strict SSH / CLI | S1 → `uname -sm`; `~/.local/bin/cua-driver --version` | PASS: Linux aarch64; expected client executed | E1 |
| LCR-2 | Current authorized desktop route | logind and authenticated Xwayland, read-only metadata | S1 → D1–D2 | PASS: existing Wayland/Xwayland route verified; no capture or input | E1 |
| LCR-3 | Reachable existing daemon | Cua CLI in established desktop context | S1 → D3 `~/.local/bin/cua-driver status` | blocked: default endpoint explicitly reported no running daemon | E1 |
| LCR-4 | Client-side desktop diagnostics | Cua CLI in established desktop context | S1 → D4–D5 `~/.local/bin/cua-driver doctor --json` | PASS: client display, X11 and AT-SPI probes OK; not daemon attachment | E1 |
| LCR-5 | Daemon attachment to authorized desktop | Cua daemon | S1 → D3 availability gate; no daemon attachment call | blocked: reachable existing daemon prerequisite missing | E1 |

### adversarialCases

| Scenario ID | Criterion | Adversarial class | Expected behavior | Verdict | artifactRefs |
|---|---|---|---|---|---|
| LCR-A1 | LCR-3 / LCR-5 | Misleading success output | A working client and green desktop doctor must not pass readiness when daemon status is negative. | PASS: the observed split was classified not ready. | E1 |
| LCR-A2 | LCR-1 / LCR-2 | Access denial or host mismatch | Require known host key and existing authentication; no fallback on refusal. | not_run: no denial occurred on the authorized route; inducing one or trying another identity was outside scope. | E1 |

### artifactRefs

| ID | Kind | Description | Path |
|---|---|---|---|
| E1 | Inline reduced CLI/status receipt | Exact argv and allowlisted observations from one live probe | `qa-linux-arm64-cua-readiness.md#command-evidence` |

## Command evidence

**S1.** `python3 -IB -` read the single `.env` `LINUX_ARM64_SSH` value, required a `user@host` shape and equality with an existing environment override, and invoked this once with stdin carrying only the read-only diagnostic probe, not project source:

```sh
/usr/bin/ssh -T -oBatchMode=yes -oStrictHostKeyChecking=yes -oUpdateHostKeys=no -oClearAllForwardings=yes -oForwardAgent=no -oForwardX11=no -oConnectTimeout=6 -oConnectionAttempts=1 -oServerAliveInterval=4 -oServerAliveCountMax=2 -oControlMaster=no -oControlPath=none -oPermitLocalCommand=no "$LINUX_ARM64_SSH" 'timeout --kill-after=2s 30s python3 -IBu -'
```

- **D1:** `loginctl list-sessions --no-legend`; for same-UID candidates, `loginctl show-session "$SID" -p User -p Type -p Remote -p Active -p LockedHint`. Required one matching local, active, unlocked Wayland session; checked ownership and uniqueness of its runtime sockets and same-UID KWin/Xwayland processes.
- **D2:** `xdotool getdisplaygeometry`, with `DISPLAY` and `XAUTHORITY` selected in memory from the live same-UID Xwayland process. The local Wayland socket, user runtime directory and user bus were supplied through the child process environment only. Required success and a positive geometry; no geometry or environment values retained.
- **D3:** `~/.local/bin/cua-driver status` with the D2 context and command-local `LC_ALL=C CUA_DRIVER_RS_TELEMETRY_ENABLED=0 CUA_DRIVER_RS_UPDATE_CHECK=false`. The negative result below matches explicit not-running wording, not just exit code 1. No alternate endpoint was probed.
- **D4:** `gdbus call --session --dest org.freedesktop.DBus --object-path /org/freedesktop/DBus --method org.freedesktop.DBus.NameHasOwner org.a11y.Bus` verified an existing owner before running the diagnostic.
- **D5:** `~/.local/bin/cua-driver doctor --json`, same environment as D3. In memory, required exit 0 and `ok` for `display server`, `X11 connection`, and `AT-SPI`. No raw diagnostic JSON, window content, title, count or display authorization retained.

```text
strict_ssh_exit=0
linux_aarch64=yes
client_0_65_0=yes
unique_active_unlocked_local_wayland_session=yes
unique_wayland_and_user_bus_sockets=yes
unique_same_uid_kwin_and_xwayland=yes
authenticated_xwayland_context=yes
daemon_status_exit=1
default_daemon_reachable=no
default_daemon_explicitly_not_running=yes
existing_a11y_bus_name_owner=yes
doctor_exit=0
doctor_desktop_probes_ok_in_client_context=yes
daemon_desktop_attachment_verified=no
readiness=no
stop_reason=reachable_existing_daemon_missing
strict_ssh_denial=no
```

No Git, checkout changes, source transfer, app launch, desktop input or capture, permission changes, unlock, credential request, installation, autostart, service start, listener exposure, or retry. The toolkit reported `ULW_LOOP_PLAN_MISSING` and no `currentAttemptDir`; this report is the sole retained workspace artifact.
