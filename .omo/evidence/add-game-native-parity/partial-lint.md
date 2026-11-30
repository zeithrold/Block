# Bounded lint repair — macOS ARM64, November 27, 2026

The existing dirty Block checkout passed the complete offline `just check`
gate. This is local verification of the unstaged snapshot, not independent
recheck, native acceptance, or full row 7/8 acceptance.

## Baseline and repair

The [baseline diagnostics](partial-diagnostics.md#authorized-row-1-follow-up--november-27-2026)
are from the same checkout at HEAD `97f62126e1513c2399c0ab9224a63db456d20f25`.
Formatting and type-check passed; strict Clippy exited 101 before workspace
tests. `block-ui` reported 22 unique diagnostics (two also appeared for the
non-test lib): three `too_many_lines`, one `cognitive_complexity`,
15 `expect_used`, and three `panic`. Read the complete affected functions,
the README lint policy, `clippy.toml`, the workspace lint settings, and
the ownership receipts before editing.

| Path under `crates/block-ui/src/` | Repair |
| --- | --- |
| `navigation/actions.rs` | Moved the row 8 Back resolution policy into `resolve_game_back`. Guard order and actions are unchanged; the rest of dispatch, interception, and focus handling is byte-identical. |
| `navigation/shell.rs` | Grouped the task-owned leading chrome slot. A task without a leading button still produces the same empty element; non-task fallback, page identity, title positioning, drag region, and window controls are unchanged. |
| `setup/first_run_tests.rs` | Extracted only the row 8 nested detail visit and Escape-to-candidate round trip. The outer journey still owns drawer dismissal, source/catalog checks, and retained draft/manual entry. The moved stage matches the original modulo indentation; all bytes outside the extraction and call are unchanged, including protected hunks. |
| `games/game_wizard_tests.rs` | Converted missing AppBar bounds and missing Forge catalog/search prerequisites to the existing fallible GPUI pattern, retaining their failure messages and every behavioral assertion. |
| `runtime/interaction_tests.rs` | Made fixture setup, result delivery, deadline, and catalog readback fallible without changing their order or the close/quit and persistence assertions. |
| `navigation/navigation_tests.rs` | Made missing controls, bounds, and the expected draft fail explicitly through the GPUI test result; all geometry, focus, and draft assertions remain. |

No suppressions or test-failure mutations. Existing oversized files were not
split across ownership boundaries (nonblank/noncomment LOC in table order:
1486, 1834, 2620, 3205, 424, 447). The before/after tracked diff comparison
found changes only in the six paths above, with unchanged HEAD, empty index,
and unchanged status path inventory before adding this receipt.
`GIT_MASTER=1 git diff --check` exited 0. Tracked binary diff SHA-256 moved from
`6d3995d779f6a5080a93467c037d6d121833eae66e4edae26c00427a19027e` to
`9a32d5cd0ef2c64fae68e10e371552ab8779c76f7f4180c611a063c7c43f5c92`;
the latter matched again after the gate.

## Ordered gate and cleanup

One invocation, `CARGO_NET_OFFLINE=true just check`, ran
22:59:59–23:01:44 UTC. Existing monitor `mon_78FD9PHBFQQ27FQ5` / `bash_24`
reported terminal exit **0**, including `DIAG_EXIT ... 0 just check`.

| Ordered stage | Exact recipe | Outcome |
| --- | --- | --- |
| Format | `cargo fmt --all -- --check` | Passed. The separate check-only formatter preview after applying the scoped patch also exited 0. |
| Type-check | `cargo check --locked --workspace --all-targets --all-features` | Passed. |
| Strict Clippy | `cargo clippy --locked --workspace --all-targets --all-features -- -D warnings` | Passed; none of the 22 baseline diagnostics remained and no new Clippy failure appeared. |
| Workspace tests | `cargo test --locked --workspace --all-features` | Passed, including documentation targets. The `block-ui` lib result was 639 passed, 0 failed, 0 ignored. |

No new gate failure. No fallback focused Cargo run was needed or started.
Editor diagnostics and the scoped formatter-patch tool response timed out;
the subsequent check-only format, source diff, and completed workspace gate
verified the actual files. No rerun was started while awaiting completion.

The command had a 420-second process-group deadline and ran with task-owned
`caffeinate -i -t 421 -w 8167` (PID `8168`). No deadline was reached.
The monitor reported the inhibitor reaped; independent checks at 23:01:57 UTC
found neither PID, no `caffeinate` process, and no caffeinate power assertion.
No permanent power change, Git write, extra checkout, remote, native, or GUI
activity. No additional source edit was made during evidence retrieval.
Independent recheck remains open.
