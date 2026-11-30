# Row 8 current `first_run` regression — blocked by access denial

On November 28, 2026 at 15:34:44 local (+08:00), the existing Block checkout on macOS ARM64 (Darwin `arm64`) ran one invocation of:

```sh
cargo test --locked --offline -p block-ui --lib first_run
```

The focused lane used the installed ARM64 Cargo toolchain and existing Cargo cache and checkout target, with an empty inherited environment, disposable `HOME`, `TMPDIR` and XDG directories, and `CARGO_NET_OFFLINE=true`. The sandbox denied networking and Git execution, restricted writes to scratch, the existing target and Cargo cache (plus `/dev/null`), and denied checkout `.env` and `.git` reads. The Cargo deadline was 750 seconds. No source edit, Git operation, network use, real game data, remote host, desktop interaction, formatter, broad check or alternate checkout was used.

## Subscribed terminal result

PTY monitor `mon_QWFJD05QFA46BMTF` delivered this sanitized result:

```text
running 61 tests
access_denial=Operation not permitted (paths and raw diagnostic omitted); stopping
TERMINAL cargo_exit=not_observed child_wait=-15 wrapper_exit=1 access_denied=True deadline=False sandbox_setup_failure=False
watcher exited_1 (exit code 1)
```

The harness announced 61 matching tests, but there was no aggregate test result. At the first observed denial, the supervisor terminated the owned Cargo process group and did not retry. The denied operation is not identified by the retained diagnostic. **Actual Cargo exit: not observed**; the monitored child wait status was `-15` (`SIGTERM`), not a Cargo-returned exit code. **Supervisor exit: `1`**, confirmed by the monitor. This is a blocked run, neither a grouped pass nor an established product regression.

## Cleanup

The owned `/usr/bin/caffeinate -i -t 900 -w <supervisor-pid>` (PID `58881`) held a `PreventUserIdleSystemSleep` assertion before Cargo. The supervisor sent it `SIGTERM` and reaped it (wait status `-15`). The subsequent exact-PID `ps` returned `1` with no PID row, and `pmset -g assertions` no longer showed its assertion. The wrapper reported scratch removed; an independent existence check confirmed `/private/tmp/block-row8-first-run-h89t6jki` was absent. No permanent power settings were changed.

## Selected byte hashes

Raw-byte SHA-256 matched before and after the attempt for all 12 selected paths. Source paths below are relative to `crates/block-ui/src/`; `Cargo.lock` is at checkout root.

| Path | SHA-256, before = after |
| --- | --- |
| `Cargo.lock` (checkout root) | `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1` |
| `setup/first_run.rs` | `8007875eb5ce05d46f37e38a68874a6f5282f8d44205aa22886f1009bf47e87d` |
| `setup/first_run_tests.rs` | `ee1f84781aba3a1d8bdb23ddb6a92794ef863198807a5735d7084ed36b61dd3b` |
| `games/quick_import.rs` | `9c7e45e0b02a6b91f7f7481dd984a0d1c5a277304bcb36051ad39ccd48312cb3` |
| `navigation/navigation.rs` | `d8aa085290cfdda8aa60c00e44a94c5a5004b1cf58740746fa596c779e56247d` |
| `navigation/page_host.rs` | `5544b50ee9260f31e0a8c4345f555b27e06a0357eb071b63db382bc6bcda7051` |
| `navigation/shell.rs` | `1aadf029b0db06a797e7096b4e47097c640c8ebc78d7f65faf98b49afad26903` |
| `navigation/actions.rs` | `fa8687a6ae2f79fcb360c59ccc2f7dde553658de1b8e17822905c826386c5e7f` |
| `overlays/drawer.rs` | `0002a711588ba61ee344a2544ec56e856eaece3821ae36a76b2b49d56cddbedd` |
| `overlays/drawer_page.rs` | `6be268432e983ffd20d0ebdcaeaaed6f8bd2f3529a61da99d674766f84b1ae34` |
| `overlays/overlays.rs` | `69450ab70f60b876c83187ebaa0c7f433cafe2ca2397b6145b43de3625f0d71f` |
| `controls/action_list.rs` | `9fb47f3d56ea9bb95941a5d23945b04763fa18e1e656e506a72f62c7b8b99e9f` |

The `first_run_tests.rs` hash also matches the earlier [precise root-focus gate](task-8-root-close-focus-gate.md). That earlier pass is separate; it does not establish a result for this grouped run. No native acceptance or full-row closure.
