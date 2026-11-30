# Row 7 — independent catalog-render runtime gate · November 28, 2026

**PASS for the two mounted GPUI witnesses only.** Both existing exact cases in `task-7-catalog-render-witness.md` ran independently of the historical receipts, in the existing checkout on macOS 27.0.1 ARM64. This is not native desktop acceptance or Row 7 closure.

## Terminal results

Invoked only the following tests:

```sh
cargo test --locked --offline -p block-ui --lib game_wizard::tests::exact_version_metadata_and_filtered_result_count_never_guess_a_release_type -- --exact
cargo test --locked --offline -p block-ui --lib game_wizard::tests::forge_badges_keep_their_full_catalog_meaning_under_search -- --exact
```

| Exact case, in invocation order | Terminal result | Cargo exit |
|---|---|---:|
| Release date | `running 1 test`; full requested name `... ok`; 1 passed, 0 failed, 0 ignored, 0 measured, 643 filtered out; 0.59 s | 0 |
| Forge badges | `running 1 test`; full requested name `... ok`; 1 passed, 0 failed, 0 ignored, 0 measured, 643 filtered out; 0.15 s | 0 |

Verified the actual JavaScript `tool.monitor` binding before launch (`typeof` was `function`, and its command/filter schema was available). Monitor `mon_3ZQ7KZ9EZCHZZAX9` (`bash_1`) returned supervisor exit **0** and watcher exit **0**. The anchored filter forwarded only gate records: exact names, counts, summaries, exits, provenance, stop signals and cleanup. The supervisor would stop on an access-denial diagnostic, nonzero exit, missing exact summary or zero match; no stop condition occurred.

## Lane, identity and teardown

Used the established locked/offline GPUI profile from the successful exact run documented in `task-7-current-wizard-regression.md`, with the targeted Quilt gate as corroborating lane evidence, not as a substitute for these results. The installed `1.99.0-aarch64-apple-darwin` toolchain reported Cargo `1.99.0 (5f94df478 2026-08-27)` and rustc `1.99.0 (b940084d7 2026-09-28)`, both host `aarch64-apple-darwin`. Cargo used the existing test target and local caches, `CARGO_NET_OFFLINE=true`, sandbox-denied networking, and a fresh private `HOME`, `TMPDIR` and XDG roots. No credentials or player files were used.

Both Cargo runner lines selected `target/debug/deps/block_ui-1fe09623da226e98`. Raw-byte SHA-256 sampled from that path immediately after each run was `bc237e71f9e477b69c4521288666000f6a22bf6fa199274ee33839f6bb32a095`. This is post-run identity of the Cargo-reported path, not a clean rebuild, whole-checkout fingerprint, or hash of a running native app.

The wizard owner and owning test module matched the witness before launch, after each exact case, and in a separate post-completion byte check:

| Path under `crates/block-ui/src/` | SHA-256 |
|---|---|
| `games/game_wizard.rs` | `ee2b987308b33adbfdbc949853091a9b52833b63f1bb99f3a69edb499d2b7f61` |
| `games/game_wizard_tests.rs` | `48cd34445c4ceabaab17e90d77e75d40dfd03ab3d91150e64354e2d978f3dea4` |

Supervisor PID `88310` bounded the lane at 750 s and the monitor at 780 s. Its task-owned `caffeinate -i -t 900 -w 88310` (PID `88311`) was terminated and reaped (`wait=-15`). `ps -p 88311 -o pid=` exited 1 with no PID row; `pmset -g assertions` exited 0 with no assertion owned by that PID. The disposable root `/private/tmp/block-row7-catalog-qcfq8dgb` was removed. A separate post-completion check found both PIDs absent (`ESRCH`) and the root absent (`lstat` → `ENOENT`). No permanent power settings were changed.

## Evidence limits

- **Release date:** The settled Version page mounts `wizard-release-date-2024-04-29` for fixture selection `1.20.6`, not the distinct update-day selector `wizard-release-date-2026-11-27`. The inspected assertions do not establish result counts or source-string copy despite the test name.
- **Forge badges:** Mounted selectors keep Latest on `1.21.1-52.1.9` and Recommended on `1.21.1-52.1.5` across filtering after cancel/reopen and delivery of an obsolete refresh. Filtering to the ordinary `.1` row mounts that row without either badge. This establishes badge role and build association, not literal localized captions, native pixels, or live provider behavior.
- No fixed-preset or other test ran. No denied first-run, macOS native QA, or `just check` attempt was retried or rerouted. No formatter, native desktop interaction, full workspace verification, Git invocation, remote access, extra checkout, or child task. Native parity, save/relaunch, and recents after successful ZIP installation remain outside this gate. This receipt is the only authored change; no product, test, plan or ledger edits.
