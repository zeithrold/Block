# Row 8 — first-run discovery and read-only details

**Claim:** Implemented and verified in the Darwin ARM64 GPUI harness, in the existing checkout at `97f62126e1513c2399c0ab9224a63db456d20f25`. This is not whole-row or physical desktop acceptance. Read row 8, `AGENTS.md`, the scoped navigation, atomic Drawer and selection gates, and the intersecting production and GPUI test owners. `task_output(st_01a21eff, full)` returned “No task … in this session”; the explicit dispatch contract is the fallback.

## Scoped edits

- `setup/first_run.rs`: the existing click-time positive scan predicate now opens a distinct quick root; it does not move into report delivery. The same Overview Game row owns the return focus handle, with its title accessory and accessible copy retained. No change to PendingPack recovery or normal task routing.
- `games/import_games.rs` and `games/quick_import.rs`: `DrawerPages` owns both quick routes inside `Drawer::ImportGames`. The quick root lists currently importable, unsaved candidates across sources as detail actions, not as selection or submission controls. Detail looks the ID up in the current report and reads candidate name, source, resource path, known configured/local/Minecraft versions, detected loader/version, game data evidence/path and candidate diagnostics. Absent loader is unknown, not Vanilla; unknown data evidence does not manufacture a path. No Java, compatibility, inventory or inferred data policy. The footer offers Add manually only at the root and invokes the existing first-run `New` path to the current GameChoice/Wizard identity; no form is replaced. Quick routes are excluded from batch submission; manual Sources/List and DataPolicy handlers and selection behavior remain.
- `overlays/{drawer,overlays}.rs`: the same revision-scoped dismissal path pops a quick child instead of removing its sheet; the child has header Back, and root ×/Esc uses the existing Drawer close and focus return. Nested selector routing and ordinary import dismissal remain separate. No extra sheet.
- `locales/wizard.json`: ten `import.quick.*` entries, each with English, Simplified Chinese and Japanese. Removing just those lines reproduces all pre-edit bytes. Reused existing source, mode and unknown-loader labels.
- `setup/first_run_tests.rs` and `overlays/drawer_tests.rs`: expanded the existing real first-run entry journey and late-report focus check; manual Sources and Rescan probes now use their explicit Import action. Added one actual-click Drawer reversal witness. No test-only production seam.

**Layout:** existing modal Drawer chrome and one live `ScrollPage`; candidate action list and fixed Add manually footer at root, read-only facts at child, existing left Back only at child. Priority: discovered game actions, selected game's known facts, then manual entry as the sole root footer action. No selection, import, editor or confirmation in the quick route.

## Verification

Each run used a dedicated `TMPDIR` and `CARGO_NET_OFFLINE=true caffeinate -i cargo test --locked -p block-ui --lib --` with these remaining arguments:

| Run | Arguments | Result |
|---|---|---|
| Before editing | `first_run drawer::tests::import_ import_games drawer_page` | 83 passed, 555 filtered |
| First buildable new route and regression | `--nocapture first_run drawer::tests::import_ import_games drawer_page` | 82 passed, 1 failed: nested Escape did not restore the actual candidate action when the opener was sampled from Window focus |
| Stable focus fix | `--exact --nocapture first_run_tests::initialization_opens_the_setup_center_and_a_report_only_reports_a_count` | 1 passed, 637 filtered |
| Final | `--nocapture first_run drawer::tests::import_ import_games drawer_page modpack_import navigation game_wizard interaction_tests` | **234 passed**, 405 filtered; 0 failed or ignored |

An earlier test-only pre-fix attempt failed to compile (overlapping mutable test-context borrow); it is not a behavioral red. The later focus red is an executed, discriminating failure. Final Cargo test binary: `target/debug/deps/block_ui-af39e810bb0cc18e`, SHA-256 `af94f57e62d44f3816100d7c52646121ec622f667d40422387689f526e15e9a0`.

- At 360×720, a real Game click and candidate click reach the read-only detail with reduced motion. The root is no longer mounted immediately; known-field and diagnostic rows render, unknown Minecraft and data path do not, and no submission or policy Apply action renders. Nested Escape focuses the candidate, root Escape focuses the Game trigger (Enter reopens), and rendered × returns to Overview. Reopened catalog is empty; source sentinel bytes and entry count are unchanged. Add manually reaches existing GameChoice with the same edited draft entity and value; the explicit Import row still opens the manual Drawer.
- Normal motion at 432×768: clicked the second candidate, measured opposing motion at 100 ms, clicked header Back during entry, measured outward motion 40 ms later and the original candidate focus. Enter resumed from within 1 px of the current position; the next 40 ms moved inward. Escape settled at the original root bounds with focus on the second candidate.
- Late report leaves the actual focused handle and the GameChoice order unchanged. Existing source-count cases (including clickable `1 game` and a single eligible choice), source switching, policy Back versus Apply versus sheet Esc/×, batch, pack and wizard controls ran in the final selection. Pack-only retains the ordinary route by the unchanged game-candidate predicate; no new dedicated pack-only click fixture.
- `GIT_MASTER=1 git diff --check HEAD` passed; the index was empty. Pre-edit snapshots of all 29 dirty tracked files were kept in memory only; all outside the named edit paths matched byte-for-byte. Reviewed the scoped deltas of overlapping files; no unrelated first-run hunks or title-accessory work was reformatted. `controls/action_list.rs` SHA-256 `9fb47f3d56ea9bb95941a5d23945b04763fa18e1e656e506a72f62c7b8b99e9f`; protected `locales/settings.json` SHA-256 `c96c0bd2c170f5ae1b19eb0c452a10cbedc885f7b081d187e6e117e148d4041a`.
- `rustfmt --check --edition 2024 --config skip_children=true` passed on all touched Rust files except `first_run_tests.rs`, which has three unrelated pre-existing formatting deltas left intact. Existing `navigation/shell.rs` unused `AppContext` warning remains. Touched production owners are pre-existing large files; the focused quick-page owner is 244 nonblank/noncomment lines. No cross-cutting split of existing dirty owners. The GPUI controls and current catalog witness exercise product behavior rather than source text or a fake submission. No workspace-wide lint or full-suite verdict.

## Nine dispositions

| Class | Disposition |
|---|---|
| `malformed_input` | No new parser. Missing loader/version/evidence values exercised without fabricating path or Minecraft version. No archive-validation claim. |
| `prompt_injection` | N/A: typed local UI and render-only fixture metadata, no instruction execution. |
| `cancel_resume` | Actual nested Escape and Back, root Escape/×, manual re-entry and retained dirty draft exercised. No new operation cancellation. |
| `stale_state` | Late discovery preserves focus and route. Details resolve from the current report by ID; an absent candidate has no stale detail snapshot. |
| `dirty_worktree` | Preserved external dirty files, unrelated hunks and existing locale bytes. Empty index; no staging, commit or push. |
| `hung_or_long_commands` | Timed monitors settled, temp roots removed, `pgrep -x caffeinate` reported none at teardown. Shared normal Cargo cache kept. |
| `flaky_tests` | Controlled GPUI clock; post-fix focused suites passed. No retries counted as a flake-rate measurement. |
| `misleading_success_output` | Actual UI entry, detail controls, measured reversal and reopened catalog; recorded the invalid compile-red and real focus red separately. Not physical/native visual evidence. |
| `repeated_interruptions` | Back before slide settlement → immediate keyboard re-entry → Escape, and repeated root close/reopen. No OS crash or physical rapid-input claim. |

## Unmoved dependencies and remaining evidence

No row-2/unlanded review API or patch, no Java Tag/compatibility or confirmation integration, no recovery refactor, no download or install. Existing precise import actions remain in the manual flow; there is no quick submit. No vendor work, extra checkout, source copy, physical desktop, remote access, capture attempt or workaround. No macOS desktop recording/native focus proof, Linux ARM64 or Windows AMD64 desktop run, native CJK/contrast matrix, or independent visual acceptance. Leave full row 8 and its native/independent acceptance open.
