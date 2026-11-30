# Partial workspace diagnostics — macOS ARM64, November 27, 2026

Bounded follow-up to [partial-workspace.md](partial-workspace.md), in the existing
dirty Block checkout on `main` at `97f62126e1513c2399c0ab9224a63db456d20f25`.
Both reported compiler warnings are gone. Of the 30 reported rustfmt hunks,
28 were attributable to rows 7/8 and fixed; two committed row 1 hunks remain.
This is not F2 certification or the independent recheck.

## Ownership and edits

- `crates/block-ui/src/navigation/shell.rs:13`: compared the working-tree
  `GIT_MASTER=1 git diff -U4 -- crates/block-ui/src/navigation/shell.rs`
  with the clean navigation baseline in [the row 8 pre-edit receipt](task-8-navigation-claim.md)
  and the subsequent [AppBar repair](task-8-navigation-repair.md). Row 8 added
  the unused `AppContext as _` import in the title/AppBar hunk. Removing it
  restores the committed import group.
- `shell.rs:287` in the baseline diagnostic: `GIT_MASTER=1 git blame HEAD -L 215,224 -- crates/block-ui/src/navigation/shell.rs`
  attributes the helper to `c80d2b7` and its `page_spec().task` body to
  `ebd5b37`. The method was not row 8 code; the **warning** was row 8's:
  its `chrome` rewrite removed the sole production caller, replacing the
  old general task decision with a GameWizard page test and separate auth
  handling. The eight remaining use sites are in `setup/first_run_tests.rs`.
  They assert the general `PageSpec.task` bit, not whether the page is
  specifically GameWizard. Reusing the method in chrome would not be
  equivalent; putting it in another production path would add a redundant
  wrapper around an existing query. Restricted the unchanged helper to
  `#[cfg(test)]`, preserving every caller and assertion.

Rustfmt locations below refer to the original diagnostic, before line
wrapping. Compared the exact removed/replaced text from the check-only
rustfmt output against `GIT_MASTER=1 git diff --no-ext-diff --no-textconv -U0 HEAD`
on each affected path and against the executor receipts. Applied only the
listed rustfmt edits by patch (no workspace autoformat).

| Path under `crates/` | Fixed hunk starts | Attribution |
| --- | --- | --- |
| `block-launcher/src/install/fabric.rs` | 591, 602 | Row 7 Quilt stability and ordering fixtures. |
| `block-launcher/src/install/forge.rs` | 17, 50, 59, 99, 109 | Row 7 promotions and ranking. |
| `block-launcher/src/install/forge_tests.rs` | 144, 156, 170 | Row 7 exact promotions, lone preview, and ranking tests. |
| `block-ui/src/games/game_wizard.rs` | 1403, 1410, 3152, 3577, 3648, 3662 | Row 7 catalog response, release date, promotions and optional stability. |
| `block-ui/src/games/game_wizard_tests.rs` | 1605, 1612, 1626, 1650, 1937 | Row 7 Forge status and release date fixtures. |
| `block-ui/src/games/game_wizard_tests.rs` | 414, 2193 | Row 8 centered AppBar geometry and Back/Exit pending-Save assertions. |
| `block-ui/src/games/modpack_import.rs` | 3015 | Row 8 `copy_drawer_pack_switch_returns_to_the_same_creation_session` Exit/Discard assertion, not the four protected pack hunks in the row 8 repair receipt. |
| `block-ui/src/runtime/engine.rs` | 571, 3551 | Row 7 recents write and persisted-recents regression. |
| `block-ui/src/setup/first_run_tests.rs` | 1748, 1811 | Row 7 Quick Setup fixture region (pre-edit 1622–1750). At 1748 the original macro delimiters remained around row 7's new absence assertion; rustfmt collapses that whole now-single-condition assertion. Both locations are outside the five preserved user hunks at pre-edit lines 480–758. |

Row 7 provenance: [executor record](task-7-add-game-native-parity.txt)
(continuation, narrow first-run authorization/preservation, and attempt 2),
and [attempt-2 gate](task-7-gate-attempt-2.md). Row 8 provenance:
[navigation repair](task-8-navigation-repair.md), which names the exact
AppBar, pack and two wizard test contracts above and distinguishes protected
pack/catalog hunks. Production logic and test assertions are unchanged.
Existing oversized modules were carried rather than split across protected
ownership boundaries (nonblank/noncomment LOC, table paths in first-occurrence
order: 782, 390, 476, 3588, 3193, 5795, 3425, 2614; shell 1817).

### Left untouched

`GIT_MASTER=1 git show -U3 HEAD -- crates/block-ui/src/runtime/engine.rs crates/block-ui/src/setup/first_run_tests.rs`
locates both remaining hunks in `97f6212` **Require reviewed local versions
to register existing games**. Even where the row 7 executor record mentions
coordinating successful registration fixtures, the exact rustfmt targets are
already committed as row 1 consumer adaptations, not the outstanding row 7/8
diffs:

- `runtime/engine.rs` original 3086, now rustfmt hunk 3091: tail
  `report.candidates.pop().context("Missing discovered candidate")` in
  `reviewed_import_candidate`.
- `setup/first_run_tests.rs` 353: `discover(&DiscoveryRoots { … })` wrapping
  in `direct_registration_keeps_the_new_game_library_default`.

## Verification and cleanup

UTC on November 27, 2026. Monitor `mon_A7SKNG59P4D165RY` ran serially and
checked for competing Cargo/compiler activity before each command. Each child
had a 240-second process-group deadline and its own
`caffeinate -i -t 241 -w <command-pid>`; none hit the deadline.

| Exact invocation | UTC interval | Result |
| --- | --- | --- |
| `CARGO_NET_OFFLINE=true just check` | 22:46:28–22:46:29 | Exit 1 at `cargo fmt --all -- --check`; only the two committed hunks above. Ordered type-check, strict Clippy, and workspace/doc tests were not reached. |
| `CARGO_NET_OFFLINE=true just check-code` | 22:46:29–22:46:34 | Exit 0, no compiler warnings; recipe: `cargo check --locked --workspace --all-targets --all-features`. |
| `CARGO_NET_OFFLINE=true cargo test --locked -p block-ui --lib navigation` | 22:46:34–22:46:47 | Exit 0; 30 passed, 0 failed or ignored, 609 filtered out. |
| `CARGO_NET_OFFLINE=true cargo test --locked -p block-ui --lib first_run` | 22:46:47–22:46:48 | Exit 0; 61 passed, 0 failed or ignored, 578 filtered out. |

`GIT_MASTER=1 git diff --check` exited 0; `GIT_MASTER=1 git diff --cached --stat`
was empty and HEAD was unchanged. Editor diagnostics timed out; the Cargo
type-check and focused test builds supply compiler evidence. Strict Clippy
and full workspace/doc tests were not run separately. No native or remote
work; independent recheck and broader plan/native gates remain open.

Monitor exited 0 after collecting command statuses (not a `just check` pass).
Inhibitor PIDs `6826`, `6910`, `7009`, and `7077` were reaped individually.
At 22:47:00 UTC an independent `ps` lookup found none, `pgrep -x caffeinate`
exited 1 with no matches, and `pmset -g assertions` showed no caffeinate
assertion. No permanent power settings changed. No temporary source files,
extra checkout, Git writes, or workspace autoformat; shared Cargo artifacts
were retained. The diagnostic edits and this evidence are unstaged.

## Authorized row 1 follow-up — November 27, 2026

Applied only the two previously withheld rustfmt hunks from `97f6212`:
`runtime/engine.rs:3094` (the `reviewed_import_candidate` method chain)
and `setup/first_run_tests.rs:356` (the `discover` fixture call). The actual
before/after diff showed one replacement per file; comparing the source bytes
against those exact replacements proved all other bytes in the two files
unchanged. Every other tracked diff block and the porcelain path inventory
matched. `GIT_MASTER=1 git diff --check` passed, `HEAD` was unchanged, and
the index stayed empty. The tracked binary diff SHA-256 moved from
`86cb735e04efac1d26fcd939bd6abd0366b873cbc20e21e230f682de55b9b08b` to
`6d3995d779f6a5080a93467c037d6d121833eae66e4edae26c00427a19027e`
and was unchanged after the run. The two existing oversized files remain
unsplit (3428 and 2613 nonblank/noncomment lines); no test logic changed.

Ran `CARGO_NET_OFFLINE=true just check` **once** at 22:50:11–22:50:23 UTC
under monitor `mon_XR9H6RXWTD24SWQK` (300-second process-group deadline).
`cargo fmt --all -- --check` passed, and
`cargo check --locked --workspace --all-targets --all-features` passed.
`cargo clippy --locked --workspace --all-targets --all-features -- -D warnings`
failed with exit **101**, propagated by `just check`. The final
`cargo test --locked --workspace --all-features` stage, including doc tests,
was not reached. No separate reruns or extra tests.

### Clippy blockers on the verified snapshot

Clippy reported two errors for `block-ui` lib, repeated within the 22 for
lib test. The table lists the 22 unique diagnostic locations (paths below
are under `crates/block-ui/src/`). Ownership is based on the HEAD-relative
diff and the executor receipts, not on a separate baseline Clippy run.

| Location | Exact diagnostics | Attribution |
| --- | --- | --- |
| `navigation/actions.rs:175:5` | `too_many_lines` (218/200), `Block::handle` | Row 8 Back/Exit dispatch expansion in the existing function. |
| `navigation/shell.rs:456:5` | `too_many_lines` (225/200), `Block::chrome` | Row 8 AppBar changes in the existing function. |
| `setup/first_run_tests.rs:452:1,455:19` | `too_many_lines` (201/200) on `initialization_opens_the_setup_center_and_a_report_only_reports_a_count`; `cognitive_complexity` (30/25) on its closure | Existing test with preserved work in the same function; [row 8 quick-details receipt](task-8-quick-details-claim.md) and diff identify the added detail/focus/draft journey. Aggregate metrics on the combined test; not attributed exclusively to one author or to the row 1 fixture formatting. |
| `games/game_wizard_tests.rs:417:21,422:13` | `expect_used` on `Option`: `rendered title text`, `chrome` | Row 8 AppBar geometry additions. |
| `games/game_wizard_tests.rs:1623:13,1643:23,1672:17` | `panic`: `Forge must request a catalog`; `expect_used` on `Option`: `refresh generation`; `panic`: `Forge picker must have search` | Row 7 Forge badge fixture. |
| `runtime/interaction_tests.rs:246:16,247:5,249:33,285:5,288:13,290:34,291:21,298:20` | `expect_used`: `isolated launcher root`, `isolated game library`, `engine`, `runtime`, `setup Save must settle`, `engine result`, `drained UI inbox`, `reopened catalog`; `engine result` is an `Option`, the others are `Result`s | Row 8 [atomic exit fixture](task-8-navigation-atomic-repair.md). |
| `navigation/navigation_tests.rs:23:22,32:14,37:17,41:21,49:9` | `expect_used` on `Option`: `live control`; `panic`: `Custom needs a game draft`; `expect_used` on `Option`: `title text`, `underline`, `underline` | Row 8 AppBar keyboard exit fixture. |

No diagnostic points to either row 1 formatting edit, and no Clippy fixes
were made. The inhibitor (`caffeinate -i -t 301 -w 7370`, PID `7371`) was
reaped on exit. At 22:50:42 UTC, independent `ps` and `pgrep` returned no
matching process, and `pmset -g assertions` had no caffeinate entry. No
permanent power changes, native or remote work, extra checkout, staging,
commit, or history rewrite. Ordered verification remains blocked at
Clippy; the final unstaged snapshot is ready for independent recheck.
