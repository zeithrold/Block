# Linux ARM64 Cua Driver 0.66.0 default endpoint — 2026-11-28

**Default endpoint: reachable. Daemon attachment to the verified Plasma session: unknown. Native Add Game acceptance: not_run.**

At 14:23:42 UTC one bounded read-only observation on the current Linux ARM64 QA host reverified Linux `aarch64` and a unique active, unlocked local Plasma/Wayland session with same-UID KWin and Xwayland. The observation checked ownership of the runtime sockets and selected the existing Xwayland context without reading the authority file or testing desktop input, capture, or authentication.

## Source and invocation

Reviewed official `trycua/cua` tag `cua-driver-rs-v0.66.0`. In `libs/cua-driver/rust/crates/cua-driver/src/main.rs` (web lines 1090–1094), the non-macOS `Status` dispatch selects the default socket and calls `run_status_cmd`. In `serve.rs` (web lines 2732–2837), that function probes presence and, if serving, requests `authorization_status`; it reports the result without starting or stopping the service or granting permissions. The same tag's `telemetry.rs` and `version_check.rs` establish the per-command opt-outs.

Used the same documented `LINUX_ARM64_SSH` path as the [preceding endpoint receipt](qa-linux-arm64-cua-current-endpoint.md), with validated selector, batch authentication, strict host-key checking, no host-key updates, no forwarding or multiplexing, and one connection attempt. The local deadline was 23 seconds, the remote deadline 13 seconds plus a two-second kill grace, and the status call had a six-second deadline.

After `--version` confirmed the installed `~/.local/bin/cua-driver` still reported `0.66.0`, ran only the top-level `cua-driver status` once, without socket or PID-file arguments. The child environment used the verified desktop context with `CI=true`, `DO_NOT_TRACK=1`, `CUA_DRIVER_RS_TELEMETRY_ENABLED=0`, and `CUA_DRIVER_RS_UPDATE_CHECK=false`. Only the sanitized endpoint category and exit were retained from status.

```text
strict_ssh_exit=0
observed_utc=2026-11-28T14:23:42Z
linux_aarch64=yes
plasma_context_verified=yes
cua_client_066_verified=yes
status_invoked=yes
status_exit=0
status_category=reachable_attachment_unverified
```

The CLI reported the daemon running; this was neither the absent nor the endpoint-unreachable category. No refusal or permission-denial message was observed. A reachable endpoint does not prove the daemon is attached to this Plasma session or can operate Block. No fallback, daemon lifecycle action, capture, input, file transfer, credential access, or app action was attempted.
