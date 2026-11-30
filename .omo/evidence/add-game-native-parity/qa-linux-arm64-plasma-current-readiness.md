# Linux ARM64 Plasma/Cua readiness — 2026-11-28

**Plasma session: passed. Cua readiness gate: blocked; current default endpoint state: unknown. Native Add Game acceptance: not_run.**

At 14:18:52 UTC the current QA host selected by `LINUX_ARM64_SSH` reported Linux `aarch64` and exactly one active, local, unlocked Wayland session for the SSH UID. The probe confirmed Plasma, unique same-UID KWin and Xwayland processes, and the corresponding local runtime socket context.

The installed Cua CLI was executable and `--version` exited `0`, but its stdout did not match the probe's exact `cua-driver 0.65.0` expectation. This was a conservative check against the version in the [prior receipt](qa-linux-arm64-cua-readiness.md); the mismatch cannot distinguish a changed version from changed output formatting. The check stopped the probe **before** `status`. No current daemon refusal, permission denial, absence, reachability, or attachment was observed. The prior missing-daemon result is historical, not reverified here.

## One bounded read-only observation

Reviewed the prior receipt, repository `AGENTS.md`, `docs/test-platforms.md`, and Operations and the current Linux ARM64 host entry in `docs/next-tasks.md`. Used only the current documented `.env` selector, after validating its `user@host` form and checking that any existing environment override matched. No selector value or raw host output is retained.

- One SSH call, with batch authentication, strict host-key checking, host-key updates and forwarding disabled, no multiplexing, and one connection attempt. The local deadline was 23 seconds and the remote probe was enclosed in `timeout --kill-after=2s 13s`.
- The probe checked the kernel, used `loginctl` to check same-UID session properties, and verified the expected compositor processes and ownership of the runtime sockets. It selected the existing Xwayland display and authority path from the same-UID process without reading the authority file. It did not authenticate to Xwayland, collect window metadata, capture, or deliver input.
- In the selected desktop context, the probe ran `~/.local/bin/cua-driver --version` with telemetry and update checks disabled. The planned default-endpoint `~/.local/bin/cua-driver status` call was `not_run` because the version guard stopped execution.

```text
documented_selector_valid=yes
strict_ssh_exit=0
strict_ssh_denial=no
linux_aarch64=yes
session_listing_exit=0
unique_active_local_wayland_session=yes
active_local_wayland_session_unlocked=yes
unique_same_uid_kwin=yes
plasma_session_confirmed=yes
unique_same_uid_xwayland=yes
unique_owned_wayland_and_user_bus_sockets=yes
xwayland_context_selected=yes
desktop_context_verified=yes
installed_cua_cli_executable=yes
cua_version_exit=0
cua_client_matches_prior_0_65_0=no
stop_reason=cua_client_version_unverified
```

No second SSH observation or fallback was attempted. No daemon, app, or session was started or changed. No package installation, project source transfer, remote writes, or Git operations were performed.
