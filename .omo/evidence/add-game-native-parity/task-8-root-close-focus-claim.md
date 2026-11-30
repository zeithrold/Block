# Row 8 — root × focus in the first-run GPUI journey

**Scoped result:** In the existing 360×720 reduced-motion GPUI journey, clicking the rendered root Quick Discovery `drawer-close` (×) dismisses the Drawer and returns focus to the rendered Overview Game control (`setup-game`). After the click and render settle, the new assertion requires that node's `focused()` to be `Some(true)`, with no intervening focus-moving input. The existing Enter re-entry after root Escape remains; there is no separate post-× Enter assertion.

**Exact change:** One eight-line assertion inserted after the existing post-× dismissal check in `crates/block-ui/src/setup/first_run_tests.rs`, in `initialization_opens_the_setup_center_and_a_report_only_reports_a_count`. The byte comparison against the captured preimage showed one insertion and no removals or replacements. The helper, existing setup, catalog, source sentinel and entry count, and manual draft identity/value observations are unchanged. No production or shared contract changed. The existing oversized test file was not split because the task is limited to this journey.

| SHA-256 of `first_run_tests.rs` | Digest |
|---|---|
| Original | `65dd11fa35eebe48d58142eafad44bb93f1942035c51d6e4fadd8ff35572654f` |
| Final | `ee1f84781aba3a1d8bdb23ddb6a92794ef863198807a5735d7084ed36b61dd3b` |

**Verification:** On Darwin ARM64, with a disposable task-owned `TMPDIR` and synthetic fixtures:

```sh
cargo test --locked --offline -p block-ui --lib -- --exact first_run_tests::initialization_opens_the_setup_center_and_a_report_only_reports_a_count
```

**1 passed, 0 failed, 640 filtered out; 0.43 s test time.** Cargo and the terminal watcher both exited 0. `pmset -g assertions` showed `PreventUserIdleSystemSleep` for the task-owned `/usr/bin/caffeinate -i -t 900` (PID 57080). Teardown terminated and reaped that process; both `ps` and `pmset` confirmed it was absent. The disposable temporary directory was removed.

**Limits:** The patch tool's LSP request timed out; the focused Cargo test compiled and ran the edited test. No formatting command, production mutation, full suite, Git, network, new checkout, native QA or host access, or real data. The Java gate's broader limits and Linux preflight blockers are unchanged. No native or full Row 8 acceptance is claimed.
