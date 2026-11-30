# Cua Driver test-host installation — 2026-11-28

Only Linux ARM64 and Windows AMD64 were contacted. Both accepted the documented SSH routes with `BatchMode=yes` and `StrictHostKeyChecking=yes`. No executable was found on either SSH PATH or in the checked standard install locations before installation.

Used the executable-only archives from the official `trycua/cua` release `cua-driver-rs-v0.65.0` (published 2026-11-28 at 06:25 UTC). The publisher treats plain SemVer driver releases as stable despite the monorepo's GitHub “Pre-release” label. The [release](https://github.com/trycua/cua/releases/tag/cua-driver-rs-v0.65.0), [driver quickstart](https://cua.ai/docs/cua-driver/quickstart), and [CLI reference](https://cua.ai/docs/cua-driver/reference/cli/serve-and-configure) informed selection and verification. The full installer was not run, so its agent hookup, GUI test, and setup side effects were avoided.

| Host | Installed executable | Verification in fresh, noninteractive SSH |
| --- | --- | --- |
| Debian 13, Linux ARM64 (`aarch64`) | `~/.local/bin/cua-driver` | CLI `passed`: `--version` → `cua-driver 0.65.0` (0), `status` → daemon not running (1), `doctor` → 0, binary target `aarch64-linux`. AT-SPI was reachable, but SSH had neither `DISPLAY` nor `WAYLAND_DISPLAY`; X11 enumeration returned no windows. |
| Windows AMD64 (`10.0.19044.0`, `AMD64`) | `%LOCALAPPDATA%\Programs\Cua\cua-driver\bin\cua-driver.exe` | CLI `passed`: `--version` → `cua-driver 0.65.0` (0), `status` → daemon not running (1), `doctor` → 0, binary target `x86_64-windows`. UI Automation initialization succeeded, but SSH was in Session 0 and window enumeration returned zero windows. |

Both archive checks `passed`: each on-host SHA-256 matched the publisher's `SHA256SUMS` and the GitHub asset digest. Windows also reported valid Authenticode from `Cua AI, Inc.` before execution.

- `cua-driver-rs-0.65.0-linux-arm64-binary.tar.gz`: `3c5aeb44da433055e3de3e27300127528be9f1f7e7c0a16da5becb90fb384190`
- `cua-driver-rs-0.65.0-windows-x86_64-binary.zip`: `2549bd55383a203bf53da918ce5c873bcef582331f731f4c057fcc3214ba9afd`

The default SSH PATH does not include either installation; invoke the paths above directly. PATH, profiles, permissions, and autostart were not changed. Diagnostics used process-only update-check and telemetry opt-outs and did not prompt. Both installations confirmed temporary staging was removed; the local task-owned sleep inhibitor was released. No Cua daemon or public service was started, and no agent/skill registration, GUI capture or input, login/unlock, Block checkout change, or player-data access was performed.

Interactive readiness: `not_run` on both hosts. The SSH sessions were not usable as interactive desktop contexts; the diagnostic results do not establish capture, accessibility of Block windows, or input delivery from an actual desktop session.
