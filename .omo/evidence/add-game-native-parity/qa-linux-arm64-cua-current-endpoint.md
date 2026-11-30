# Linux ARM64 Cua default endpoint — 2026-11-28

**Plasma context: passed. Installed Cua CLI identity: passed (`0.66.0`). Default endpoint: unknown; `status` not_run. Cua readiness: blocked. Native Add Game acceptance: not_run.**

One bounded, read-only observation at 14:20:51 UTC used the same strict SSH route as the [preceding Plasma check](qa-linux-arm64-plasma-current-readiness.md). The host independently confirmed Linux `aarch64`, a unique active, unlocked local Plasma/Wayland session for the SSH UID, same-UID KWin and Xwayland, and the owned runtime sockets. The Xwayland authority path was selected without reading the authority file; this did not test Xwayland authentication or daemon attachment.

The probe resolved the existing `~/.local/bin/cua-driver` executable and ran `--version` and `--help` in the verified desktop context with telemetry and update checks disabled. It stripped terminal formatting, retained only an unambiguous validated version token, and identified the client as Cua Driver `0.66.0` without requiring the historical `0.65.0`. The installed help exited `0`, but the probe did not find a unique `status` entry matching its nonmutating-description check. This is a documentation-verification gap, not proof the subcommand is absent or mutating. The local Cua runtime guide lists `status` as a preflight check, but that alone did not establish the installed CLI's command contract. The probe stopped before invoking `status` rather than guessing.

## Sanitized observation

The reviewed route was the current `LINUX_ARM64_SSH` entry in `docs/next-tasks.md` (Operations and current host table), subject to `docs/test-platforms.md` and `AGENTS.md`. The selector was validated and checked against any existing override. SSH used batch authentication, strict host-key checking, no host-key updates, forwarding, or multiplexing, and one connection attempt. The local deadline was 23 seconds and the remote deadline was 13 seconds with a two-second kill grace.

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
cua_client_version=0.66.0
cua_help_exit=0
cua_cli_identity_verified=yes
status_documented_by_installed_cli=no
stop_reason=status_not_documented_as_nonmutating
```

No current daemon absence, reachability, or permission denial was observed. The [historical missing-daemon result](qa-linux-arm64-cua-readiness.md) was not reverified. No retry, alternate endpoint, startup, installation, remote write, project source transfer, Git, desktop input or capture, or provider network request was performed.
