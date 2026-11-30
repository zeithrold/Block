# Row 4: private staging handoff — November 28, 2026

**Implementation claim for independent review, not row acceptance.** One exact candidate key now reaches a disposable filesystem stage in the launcher library's test build only. Normal builds still expose read-only batch review. No operation is confirmed, persisted or published; no catalog, library or game lock, capacity probe, workspace API or UI was added.

## Authority and cleanup

- The caller offers a ZIP path and an exact digest/root/document key. Private `Selected::admit` calls `Session::fresh`, then the same `Session::version_plans` used by `batch_review`. Only rows enumerated from the immutable concrete Plain snapshot reach that planner. The private constructor checks `Plans::selected_output` for the singleton key before retaining its inventory and moving the very same ZIP reader and admission previews into the selection. The second map lookup retrieves the inventory, not a caller-supplied plan. No ZIP locator survives. Neither public metadata, an entry index, nor an operation header is a writer argument.
- Consuming `Selected::stage` takes an owned temporary directory's **parent handle by reference**, not an existing destination tree. It creates a fresh random child (0700 subject to umask on Unix), creates explicit/implicit directories in checked map order, and sends each regular member's original index, declared length and any same-admission preview to the bounded copy helper. Previews are looked up by original path in the sorted content inventory; private version-local saves need not have a preview. Only successful writes enter the returned destination-to-actual-SHA-256 map. The result also owns its key and directory. On early return the TempDir drops; dropping a successful stage releases it as well.
- Assumptions: stable private scratch namespace; normal filesystem cleanup succeeds. This is not a crash sweeper, manifest for reuse, defense against a concurrent writer inside private scratch, multi-key operation, or insertion/deletion permission. No policy change for selection, source association, target confirmation, or budgets. No claim of space sufficiency, ENOSPC, cross-platform testing, or durability. No new shared authority decision was needed.

## Benign real-ZIP / filesystem witnesses

1. Two same-target keys select shared data into separate directories. A third selects only the profile-associated private tree. Checked actual directory listings (including an explicit empty directory and implicit parents), distinct shared/private world bytes, exclusions and independently computed SHA-256 for every regular leaf. Editing one staged unknown-extension world and deleting its options left the sibling and original ZIP unchanged. Dropping all three emptied the private parent.
2. Renamed the original ZIP and replaced its path with a second valid ZIP holding a different equal-length world. An already admitted selection still staged the original. Fresh admission rejected the old digest, a foreign root and an absent document; the replacement's own key admitted. Cancellation before staging that key returned no stage; sibling inventory and files, original and replacement ZIPs were preserved. Mid-leaf cancellation at actual EOF is a separate bounded-copy owner test, not an injected whole-tree cancellation in this fixture.
3. In an isolated Unix child only, ignored SIGXFSZ and set a file-size limit. The benign compressed ZIP and a small prior private stage fit. The shared selection reaches options and directories before a 32 KiB world fails with typed FileTooLarge. Exact parent listing, prior world's bytes and full original ZIP survived. This is a real write failure after stage creation, **not** a disk-full or crash test. No malformed ZIP, special ZIP member or vulnerability reproduction.

## Replay in the existing checkout

macOS 27.0.1 (26A434), arm64, rustc/Cargo 1.99.0. Use a fresh task-owned scratch and existing offline dependency cache. Commands below are run from the checkout root, with `CARGO_NET_OFFLINE=true`, `CARGO_TARGET_DIR=<scratch>/target`, `TMPDIR=<scratch>/tmp` (created first), `CARGO_PROFILE_TEST_DEBUG=0`. No standalone copied bodies or prior test binary. All passed:

```sh
cargo check --locked --offline -p block-launcher
cargo clippy --locked --offline -p block-launcher --lib -- -D warnings
t() { cargo test --locked --offline -p block-launcher --lib "$@"; }
t modpack::archive::session::staging::tests:: -- --nocapture
t modpack::batch::copy::tests::
t modpack::batch::projection_tests::
t modpack::archive::tests::versions::batch_review_keeps_admitted_profiles_after_offer_replacement -- --exact
t modpack::archive::tests::versions::standard_marker_preempts_a_plain_version_tree -- --exact
t library::pack_tests::legacy_plain_retry_uses_original_staged_bytes_only -- --exact
```

Results: **3 staging + 5 bounded-copy + 2 projection + 3 exact adjacent tests passed**. Staging includes the separately dispatched 1/1 child (not double-counted). Final test executable SHA-256 `e728e2bdbc86a796509dfc512abbcf3c410bf9c47c4b2be6bb209ee90a893abf`. Test-only compilation still warns on pre-existing unused `Header::reopen`; no suppression. Automatic LSP diagnostic requests timed out; Cargo compiled the normal and test targets. No full workspace suite.

Mutation check: temporarily skipped the leaf write and used the preview or a zero digest instead. All three new tests failed (missing options, missing admitted world, absent expected file-size error). Restored the copy; final rerun green. Scoped rustfmt, Rust no-excuse and test-junk checks passed. The 230-line session remains the owner of admission; if it grows again, split the ordinary/admitted route rather than moving writer authority out of the private child. No new oversized source.

## Reconstructed review lineage

Read in full before editing:
- `task-4-production-review-gate.md`: `dfccf4df7588cae8758168032df922f53467bd7203190f704b8431b8f4837a25`
- `task-4-recovery-contract.md`: `f82353de68fa627b66e7957faa2173a53f987bc02545fc4cc5f5dcc961719342`
- `task-4-bounded-copy-errno-regate.md`: `6f85d79da33d7e9a7cde6ee44a34454033923a97eea6125c03af0003fe7c1778`

Paths below are relative to `crates/block-launcher/src/modpack/`. LOC excludes blank/comment lines and leading attributes per the skill's awk rule.

| Path | Before SHA-256 | After SHA-256 | LOC |
|---|---|---|---:|
| `archive/session.rs` | `3319cc0b74d3c91795a7e7509945ccc76f65b3e7c0695aecd1f7f2a0863a3b3f` | `38439d71cec625209e10be01fe047ae23d4297e9c21c6f5c0d42b9967f4ae48b` | 230 |
| `batch.rs` | `a797275cb29d8cb363239a8a96221b3063a63dab6bfc5d21ba07401192a620b8` | `6211e443f071d6c664c67f1d495541644ce457a53310d78882a5b4241e3e8c2c` | 83 |
| `batch/copy.rs` | `45d5cb298554881874dc0c755a8685e595ffee0b4b177e34e4c60a223a0c512a` | `b4f8a8657e10a1e49032bbdf124054c388b685c298fcc19215fb13c5e85a7aa1` | 167 |
| `archive/session/staging.rs` | new | `19ec551d12f7df4e008111903811e90501835a990fbbeacfd97b7dbe3e23982f` | 82 |
| `archive/session/staging/tests.rs` | new | `164beb588956c3fb1ca94f8a4932d6285fafc789ca496cd93e3afe491a4afee1` | 185 |

`task-4-private-staging-reverse.patch` SHA-256 `23919637d532447941c08db1f590acd63305a33ed3bf83ba9d5f6f071033833f`: four reverse hunks across the three previously reviewed paths, from captured working bytes, not HEAD. New files are identified separately; omit them from a predecessor view. Replayed the patch in memory, checking exact contexts, line offsets/counts and all three preimages; the copy body is unchanged apart from within-modpack visibility. On that map, replayed production-review reverse (34 hunks/12 paths), then projection-integration reverse (4/4); all 22 named protected row-3 manifest hashes matched. Cargo.lock SHA-256 `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1`. For independent replay, start with the after-hashes, apply the named reverse deltas **in that order in memory**, comparing to the named receipts and manifest; never apply them to this dirty checkout.

**Teardown:** removed `/private/tmp/block-private-staging-0kv3ud` and verified it absent. Bounded task-owned `/usr/bin/caffeinate -i -t 2700`, PID 99188, held PreventUserIdleSystemSleep. Sent TERM to that verified command only; final ps exit 1/no row, pmset had no assertion for the PID. Existing checkout on main at `4b3b845fc7da39ed162ef666538d3b10784df395`, already dirty. All Git reads prefixed GIT_MASTER=1; no staged diff before or after. No staging, commits, remote access, extra checkout or GUI. Independent gate pending.
