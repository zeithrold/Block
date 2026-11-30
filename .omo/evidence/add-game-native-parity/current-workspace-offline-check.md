# Current workspace offline check — macOS ARM64

**November 28, 2026 — blocked in `fmt-check`.** Fresh executions against the existing mixed checkout; neither final plan verification nor native acceptance. Host: Darwin arm64, macOS 27.0.1 (26A434); Rust/Cargo 1.99.0, `aarch64-apple-darwin`; `just` 1.59.0.

## Checked snapshot

- Checkout: `~/Documents/Develop/Native/Block`, branch `main`.
- HEAD: `4b3b845fc7da39ed162ef666538d3b10784df395` (`Define import review data and source identity`).
- Index output SHA-256: `eafc59d0f52ebc5122a06a675b105d4326ada2d84258b41bfb19d89e19bdd80f`.
- Porcelain status output SHA-256: `76f5494a164af77dc1833036b45c7f2327ffe4d8ac0e0d43b5ee6fcbf5c7b7e6` (49 unstaged modifications, 369 untracked paths, no staged changes).
- Working snapshot SHA-256: `856a74963bea98f2d284319f71e3461cffe228a8e600feda396c1b3ab07c65a1` (1,858 paths).

The Git queries were read-only with `GIT_MASTER=1 GIT_OPTIONAL_LOCKS=0 GIT_NO_LAZY_FETCH=1` and `-c core.fsmonitor=false`: `rev-parse HEAD`, `rev-parse --show-toplevel`, `branch --show-current`, `status --porcelain=v1 -z --untracked-files=all`, `ls-files --stage -z`, and `ls-files -z --cached --others --exclude-standard`. The working hash is SHA-256 of the UTF-8 JSON array of `[relative path, [kind, SHA-256]]` entries sorted by relative path, with file bytes or symlink target text hashed and the executable bit encoded as `executable` rather than `file`. Ignored untracked paths (including caches) and this checkpoint's output files are outside that fingerprint. The HEAD, index, status, and working hashes matched immediately before all three invocations and after the final cleanup, before writing this report.

## Commands and isolation

Each monitored run invoked `CARGO_NET_OFFLINE=true /opt/homebrew/bin/just check` from the checkout, with the recipe unchanged. The wrapper cleared inherited variables with `/usr/bin/env -i`, put the installed Rust 1.99.0 toolchain first on `PATH`, set `CARGO_TERM_COLOR=never` and the read-only Git environment above, and reused the existing checkout `target` through `CARGO_TARGET_DIR` and the local `~/.cargo` registry cache through `CARGO_HOME`. The latter stages did not reach Cargo compilation, so reuse of individual build artifacts was not exercised.

Each invocation ran inside `/usr/bin/sandbox-exec -p "$profile"` with networking denied and writes restricted to the mode-0700 scratch root, the existing target and local Cargo caches, and `/dev/null`. `HOME`, `TMPDIR`, and all XDG roots were redirected to scratch. The profile restricted reads under the workstation home to the checkout, installed toolchain, and Cargo cache and denied checkout `.env` reads and the specified security service lookups. There was no remote or separate-checkout operation. No product source or tests were edited, formatted, staged, or committed.

Each run used `/usr/bin/caffeinate -i -t 1800 -w <task-supervisor-pid>` and a PTY monitor subscribed to `BLOCK_CHECK_TERMINAL` and process exit. No power settings were changed.

## Terminal evidence

All timestamps are local (`+08:00`). All three monitors received exit code **1**; each showed `just fmt-check`, followed by `cargo fmt --all -- --check` and recipe failures at `justfile:29` and `justfile:57`.

| Time | Monitor | Rustup selection/state | First diagnostic |
|---|---|---|---|
| 14:35:38 | `mon_MGA79W0RTBJ46V8C` | No Rustup overrides under private `HOME` | `rustup could not choose a version of cargo-fmt to run, because one wasn't specified explicitly, and no default is configured.` |
| 14:35:57 | `mon_W4GZ53X976VZH751` | `RUSTUP_TOOLCHAIN=1.99.0-aarch64-apple-darwin`, `RUSTUP_AUTO_INSTALL=0`, `RUSTUP_HOME=~/.rustup` | `could not read settings file: '~/.rustup/settings.toml': Operation not permitted (os error 1)` |
| 14:36:08 | `mon_ZSP5XY63QB290TWK` | Same explicit toolchain and no auto-install, but `RUSTUP_HOME` redirected to scratch with its `toolchains` entry linked to the local installation | `I/O Error: Operation not permitted (os error 1)` |

The first actionable failure was isolated toolchain discovery; selecting the installed toolchain explicitly then exposed a denied settings lookup. Private Rustup state removed that specific lookup from the diagnostics, but the final `cargo fmt` invocation stopped at an unnamed I/O permission error. It printed no rustfmt diff, product file, or source line. The remaining blocker is the permission error in the isolated formatter environment; the denied operation and whether it touches an affected source path are **unknown**. The earlier named settings path is outside the affected checkout paths. Do not treat this as evidence of either a product formatting defect or a formatting pass.

| `just check` stage | Recipe command | Terminal result |
|---|---|---|
| `fmt-check` | `cargo fmt --all -- --check` | Ran; `failed`, exit 1 on each invocation. Formatting verdict `blocked` by environment. |
| `check-code` | `cargo check --locked --workspace --all-targets --all-features` | `not_run`; `just check` stopped at `fmt-check`. |
| `clippy` | `cargo clippy --locked --workspace --all-targets --all-features -- -D warnings` | `not_run`; same stop. |
| `test` | `cargo test --locked --workspace --all-features` | `not_run`; no unit, integration, or documentation test counts observed. |

No additional test, exploit reproduction, Minecraft launch, authentication flow, remote check, or native UI acceptance was run.

## Cleanup

The supervisors reaped only their own inhibitor PIDs (`53222`, `53271`, `53313`); all three scratch roots (`/private/tmp/block-offline-check.{ocu8NKDB,vPnqfwlE,zbFgVHOR}`) were removed. Independent file-existence and `kill -0` checks confirmed no root or inhibitor remained. Raw command output was removed with scratch; the sanitized diagnostics above are the retained local record.
