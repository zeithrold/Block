# Partial workspace verification — macOS ARM64, November 27, 2026

**Result:** ordered `just check` failed at formatting. The separately invoked
locked workspace type-check passed with warnings. This is not F2 certification.

## Scope and execution

- macOS 27.0.1 (26A434), Apple M5 Pro, `arm64`; existing Block checkout at
  `/Users/zeithrold/Documents/Develop/Native/Block`, with partial native-parity
  work as present at execution time. No frozen revision or Git operation.
- `just 1.59.0`, `cargo 1.99.0`, `rustfmt 1.10.0-stable`.
  Both invocations inherited `CARGO_NET_OFFLINE=true`, with the normal shared
  Cargo cache and target directory. The `justfile`'s `--locked` flags were
  unchanged; the formatting recipe does not use dependency resolution.
- The orchestrator held new Cargo invocations from the CLI worker. A bounded
  background process watcher reported `CARGO_GATE_READY` (exit 0) before the
  workspace run. Each command rechecked for competing Cargo activity before
  starting. The two invocations ran serially under task-owned
  `caffeinate -i -t 900`, with a 900-second process alarm and a 905-second
  monitor deadline per invocation. Neither reached its deadline.

## Outcomes

All timestamps are UTC on November 27, 2026.

| Invocation or stage | Status | Observed result |
| --- | --- | --- |
| `CARGO_NET_OFFLINE=true just check` | `failed` | 22:35:30–22:35:31, exit 1. Stopped at `just fmt-check` (`cargo fmt --all -- --check`), which reported formatting differences. |
| Ordered `just check` → `check-code` | `not_run` | Formatting failure stopped the sequence before this stage. |
| Ordered `just check` → `clippy` | `not_run` | `cargo clippy --locked --workspace --all-targets --all-features -- -D warnings` was not reached or invoked separately. |
| Ordered `just check` → `test` | `not_run` | `cargo test --locked --workspace --all-features` (including documentation tests) was not reached or invoked separately. |
| `CARGO_NET_OFFLINE=true just check-code` | `passed` | 22:35:38–22:35:47, exit 0. `cargo check --locked --workspace --all-targets --all-features` finished the dev profile in 8.56 s; no compile errors. |

Rustfmt reported 30 diff hunks at these starting lines (paths relative to the
existing checkout):

| File | Hunk starts |
| --- | --- |
| `crates/block-launcher/src/install/fabric.rs` | 591, 602 |
| `crates/block-launcher/src/install/forge.rs` | 17, 50, 59, 99, 109 |
| `crates/block-launcher/src/install/forge_tests.rs` | 144, 156, 170 |
| `crates/block-ui/src/games/game_wizard.rs` | 1403, 1410, 3152, 3577, 3648, 3662 |
| `crates/block-ui/src/games/game_wizard_tests.rs` | 414, 1605, 1612, 1626, 1650, 1937, 2193 |
| `crates/block-ui/src/games/modpack_import.rs` | 3015 |
| `crates/block-ui/src/runtime/engine.rs` | 571, 3086, 3551 |
| `crates/block-ui/src/setup/first_run_tests.rs` | 353, 1748, 1811 |

Standalone `check-code` warned about unused import `AppContext`
(`crates/block-ui/src/navigation/shell.rs:13:17`) and unused method
`wizard_task_active` (`crates/block-ui/src/navigation/shell.rs:287:19`).
Cargo reported two warnings for `block-ui` (lib) and one duplicate warning
for `block-ui` (lib test). This is not a Clippy result.

## Cleanup

The clearance watcher and both verification monitors exited. The orchestrator
was notified that the shared Cargo window was free. At 22:36:05 UTC,
`pgrep -x caffeinate` showed no remaining process, and `pmset -g assertions`
showed no caffeinate assertion. No permanent power settings were changed.
The evidence file was the only edit; no product or formatting changes, Git
writes, extra source checkout, remote activity, or native desktop testing.
The normal Cargo cache and build artifacts were left in place.
