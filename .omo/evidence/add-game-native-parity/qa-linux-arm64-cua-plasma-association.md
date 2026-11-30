# Linux ARM64 Cua daemon–Plasma association — 2026-11-28

**Process-to-session association: inconclusive, not failed.** The Cua daemon PID from official status belonged to the SSH UID and to a systemd user unit, but systemd reported no logind session for that process. This does not establish whether the daemon is attached to the verified Plasma desktop. Native Add Game acceptance was not run.

## One read-only observation

At 14:25:45 UTC, one bounded SSH observation used the same documented `LINUX_ARM64_SSH` route as the [0.66.0 endpoint receipt](qa-linux-arm64-cua-status-066.md). Logind provided the unique active, unlocked local Plasma/Wayland session for the SSH UID as the comparison reference. The probe ran official `cua-driver status` once to identify the serving daemon PID, without an endpoint or PID-file override. This use of status follows `run_status_cmd` in the official `cua-driver-rs-v0.66.0` tag.

The probe checked `/proc/<pid>` ownership, pinned the process with a PID file descriptor, and queried `sd_pidfd_get_session` and `sd_pidfd_get_user_unit` from systemd's `sd-login` API. The session lookup returned `ENODATA`; the user-unit lookup succeeded. A systemd user unit does not by itself identify a particular login session.

```text
strict_ssh_exit=0
observed_utc=2026-11-28T14:25:45Z
plasma_logind_reference_verified=yes
status_exit=0
single_status_daemon_pid=yes
status_daemon_same_uid=yes
association_category=user_unit_without_logind_session_inconclusive
```

No raw PID, UID, session ID, unit name, or status output was retained. No daemon environment, command line, or credentials were read. No direct socket access, GUI calls, process changes, Block launch, file transfer, or fallback was performed.

## Smallest follow-up observation (not run)

If separately authorized and a known Block QA window is already open on this Plasma desktop, make one read-only Cua window-state observation bounded to that exact Block PID and window ID. Request only one expected accessibility marker, with screenshots disabled where supported, and retain only whether it matched. A match would demonstrate access to that Block window, not logind membership or Add Game acceptance. If the exact target is unavailable or access is refused, stop without launching Block, broadening discovery, or changing permissions.
