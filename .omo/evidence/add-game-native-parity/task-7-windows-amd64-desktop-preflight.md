# Task 7 — Windows AMD64 desktop preflight

Date: 2026-11-28. Windows AMD64 only. The earlier `query session` probe was inconclusive, not an access denial.

One bounded, noninteractive SSH attempt used the same documented `WINDOWS_AMD64_SSH` entry, with strict host-key verification, no host-key updates or forwarding, a five-second connection timeout, and an 18-second local command deadline. The PowerShell probe checked AMD64 and used the Windows process API `GetProcessesByName('explorer')` to report only distinct nonzero `SessionId` values. It did not query usernames or process command lines.

- **Shell presence:** `passed`. The command exited 0 and returned `EXPLORER_SESSION_IDS=1`.
- **Active authorized interactive desktop:** `unknown`. Explorer was running in session 1, but process presence does not establish whether the session is currently connected, unlocked, or the authorized desktop for QA.
- **Native Add Game acceptance:** `not_run`. No interactive desktop login, GUI action or capture, scheduled task, file transfer, permissions change, build, or checkout write was performed. No alternate access was attempted. The prior evidence was left unchanged.
