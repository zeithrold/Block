# Row 4 — independent private staging child-count gate

**PASS — exact test-only change from `st_01a2221a`, macOS arm64, November 28, 2026. Row 4 remains open.**

## Source and verdict

Read the complete child-count claim, private staging gate, permanent confirmation-write errno gate, and staging tests; checked the staging owner and confirmation child harness against the project, programming, Rust, testing and Bun guidance. Reversed both recorded `st_01a2221a` source hunks in memory, each against unique exact context. The reconstructed `staging/tests.rs` matched the prior private staging claim pin `164beb588956c3fb1ca94f8a4932d6285fafc789ca496cd93e3afe491a4afee1`. Both hunks affect only the parent branch of the existing Unix test. The fixture, limited child body and other tests are byte-for-byte unchanged.

**Retain.** The old wrapper reconstructed the test selector and accepted exit success alone: libtest can exit 0 for a stale `--exact` selector that matched zero tests. The parent now takes its own libtest thread name and passes it to the current executable under `--exact`. Success requires child exit 0, the exact `running 1 test` line and a last non-empty stdout line reporting one pass and zero failed, ignored or measured. The guard checks the child's observed outcome, not just the argv, and failures report status plus stdout and stderr. A bounded in-memory predicate check accepted the one-test pass and rejected exit-0 zero-match, missing-summary, nonterminal-summary and missing-match-line cases, and nonzero exit with passing-looking stdout. That check supplements, not replaces, the actual parent run below. No mutation or extra Cargo run.

Only the re-exec shell ignores `SIGXFSZ` and applies `ulimit -f 8`; it executes the test binary only if both succeed. The child uses a small compressed fixture with a 32 KiB shared save, and requires `FileTooLarge`, exact restoration of the stage-parent listing, unchanged prior private save bytes, and unchanged source ZIP bytes. This guards removal of a partially written staging tree at its real boundary, without adding a production seam or duplicating the confirmation write test.

## Exact offline run

Used the established focused local lane from the permanent errno gate on the existing checkout: installed Rust 1.99.0 for `aarch64-apple-darwin`, the local Cargo cache, and disposable target, HOME, TMPDIR and XDG directories on macOS 27.0.1 arm64. Cargo started with a clean environment (no child marker), offline mode, and no stdin. No alternate lane or rerun.

```sh
cargo test --locked --offline -p block-launcher --lib modpack::archive::session::staging::tests::file_size_failure_discards_partial_tree_and_preserves_prior_stage -- --exact --nocapture --test-threads=1
```

Verified JS `tool.monitor` `mon_MQ0GDQN2TVMRQ8JS` / `bash_1` from launch through terminal notification and completed transcript. The named outer test ran: **1 passed, 0 failed, 0 ignored, 0 measured, 352 filtered out**, 0.05 s. Outer process/Cargo, transcript capture, independent named count/terminal-summary check, executable check, lane body, cleanup and watcher exited 0. The actual parent observed one child match, a terminal one-test pass with zero failed, ignored or measured, and child exit 0; otherwise the outer test could not have passed. The successful child's stdout/stderr were captured by the parent, not printed separately, so its filtered count and timing were not independently observed.

Cargo ran `target/debug/deps/block_launcher-648ee02ea2b4b654` under the disposable root. The executable was present and executable there before teardown; SHA-256 `001206565e497b460c01c39383d370dad0cdb561c0bd49a7e17c63c70738388a`. SHA-256 pins matched before and after the run and on the separate post-exit source check:

| Path | SHA-256 |
|---|---|
| `crates/block-launcher/src/modpack/archive/session/staging/tests.rs` | `72db68a0f46f4f64d1da1f353b70500fe215f7b566d49b35994d162cd9d967ba` |
| `crates/block-launcher/src/modpack/archive/session/staging.rs` | `e726ce60c01f0785f04399f19d97e06a4974a9b255b8b7e222dd4ca844ee4db8` |
| `Cargo.lock` | `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1` |

## Teardown and limits

`ps` identified `/usr/bin/caffeinate -i -t 900` PID 1257 as the lane's child (PPID 1250); `pmset -g assertions` showed its `PreventUserIdleSystemSleep` assertion. The lane terminated and reaped only that process (`wait=143` after TERM). Both teardown and separate post-exit checks found `ps` exit 1 with no row and `pmset` exit 0 with no assertion for PID 1257. The private fixture TMPDIR was empty before cleanup. Post-exit `lstat` of `/private/tmp/block-row4-stage-gate.k25FhaIA` returned `ENOENT`.

This is the process-local file-size-limit (`EFBIG` / `FileTooLarge`) fixture, not a raw errno comparison, `ENOSPC`, production capacity, publication or recovery acceptance. No cross-platform or broader suite result is claimed. The earlier Row 3 denied lane was not retried. No source edits, Git, network, other host, user data, separate checkout, child tasks or goals; this receipt is the only retained checkout write.
