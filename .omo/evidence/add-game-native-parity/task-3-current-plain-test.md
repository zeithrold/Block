# Row 3 — current Plain launcher regression checkpoint

November 28, 2026 · macOS ARM64 · existing Block checkout.

**PASS for the exact Plain filter: 12 passed, 0 failed, 0 ignored, 0 measured, 340 filtered out.** This is a current-checkout launcher result after the read-only projection/intake changes. The historical 154-test witness in `task-3-target-evidence-gate.md` predates those changes; it is not a current broad run.

## Terminal result and teardown

Ran the Row 3 plan filter once, locked and offline, with the installed Rust toolchain and local Cargo dependency cache. `HOME`, `TMPDIR`, XDG directories, and the Cargo target were private to the task. The sanitizer was preflighted to recognize a zero-match summary and reject it. Monitor `mon_KJA98E6K0EJ5NEKA` / terminal `bash_1` reported:

```text
SETUP platform=Darwin-arm64 scratch=/private/tmp/block-row3-plain.c3N3865v inhibitor_pid=81886 inhibitor_limit_s=1500
START cargo test --locked --offline -p block-launcher --lib modpack::plain
TEST test result: ok. 12 passed; 0 failed; 0 ignored; 0 measured; 340 filtered out; finished in 0.01s
EXIT cargo_exit=0 sanitizer_exit=0
CLEANUP inhibitor_pid=81886 ps_exit=1 pmset_exit=0 matching_assertions=0
CLEANUP scratch=absent path=/private/tmp/block-row3-plain.c3N3865v
END lane_exit=0
```

Watcher exit was 0. The owned inhibitor PID and matching assertion were gone, and an independent `lstat` returned `ENOENT` for the scratch path.

## Where the candidate contract is tested

The 12 tests matched by `modpack::plain` are not the archive-version tests listed below. These owner tests were identified in source, not rerun for this receipt. Names are relative to `modpack::archive::tests::versions`; source paths are relative to `crates/block-launcher/src/modpack/`.

| Plan contract | Existing test and assertion |
|---|---|
| Candidate ordering and stable mapping | `repacking_changes_identity_but_not_version_mapping` (`archive/tests/versions.rs:23`) reverses ZIP entry order and expects the same ordered IDs `1.20.1`, `a`, `b`, `lost` and the same root/document/target mapping. Repacking changes the archive digest; renaming the same bytes leaves the rows identical. |
| Same pin, distinct keys | The same test expects both children `a` and `b` to inherit Vanilla `1.20.1` yet have different document components in their keys, each bound to `Game` and the exact archive digest. The base and both children are Ready. |
| Missing parent | The same test requires `lost` to be the fourth row, blocked with `ChainReason::Missing` at `absent`. `invalid_singleton_is_reviewable_but_never_a_manual_target` (`archive/tests/versions.rs:89`) also verifies that a blocked singleton cannot fall back to manual selection. `fresh::plans_keep_exact_keys_and_the_blocked_sibling` (`archive/tests/versions/fresh.rs:41`) covers the missing sibling in the same-admission plan result. |
| Standard marker precedence | `standard_marker_preempts_a_plain_version_tree` (`archive/tests/versions.rs:130`) places `modrinth.index.json` beside version documents and requires both route inspection and batch inspection to return an ordinary review, not version plans. |

`task-3-single-admission-core-final-gate.md` records the already accepted fresh (3) and marker (1) runs; all six launcher hashes it lists matched before and after this checkpoint. The historical target-evidence gate supplies the earlier public four-row and reversed-entry witness. `task-3-readonly-desktop-review-runtime-regate.md` records a separate headless desktop result. None of those runs were duplicated or counted as new here.

Additional pre/post SHA-256 matches in the launcher scope:

| Path | SHA-256 |
|---|---|
| `plain.rs` | `2a9ab2f77ae42936035bbc42533739817f6d3794ef90609943016845e3c4d826` |
| `candidates.rs` | `26a744c4b3733ffb6b93b6f5ce96665e55bf6a643da4443c72dd6b2e8415116b` |
| `archive/intake.rs` | `ba9f5ab062e151ef5013f69410fb3b25ed0582bcb04e7deb624bbcdffd3da58a` |

Only this receipt was written in the checkout. No source edits, Git, network, additional checkout, remote host, real game data, vulnerability reproduction, formatter, or `first_run` lane. This is not Linux ARM64 or Windows AMD64 native evidence, a commit, or full Row 3 acceptance.
