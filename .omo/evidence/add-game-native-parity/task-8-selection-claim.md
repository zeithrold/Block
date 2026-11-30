# Row 8 — scoped selection alignment

**Disposition: existing selection geometry passes in GPUI; no production edit.** No material pre-fix alignment failure or independent selection `ActionRow` caller was found. Do not infer completion of full row 8 or native desktop acceptance.

## Scope and callers

- Read row 8 in `.omo/plans/add-game-native-parity.md:151–163`, `task-8-atomic-drawer-gate.md`, `controls/action_list.rs`, `controls/components.rs::selection_card` and `choice`, both production callers, the selection-reveal and import Drawer consumers, and the Wizard wrapped-row consumer.
- `games/import_games.rs::render_sources` (Card at 1292) uses a named `RadioButton` over the full card. The separate game-count/View button navigates; it is not a second radio or an ActionRow trailing decoration. `render_list` (Card at 1520) uses a named `CheckBox` with an independent data-location button in the metadata. The two Cards are the actual import selection surfaces. The content supplies the card height and wraps within its right gutter; the absolute selection fills that height and already centers the indicator via `.items_center()`. This is the shared owner, not a caller-level offset. The standalone DataPolicy choices use `radio_row` with centered flex alignment; they are not a third `selection_card` or an ActionRow.
- Production `ActionRow::new` calls are in `accounts/{authentication,browser_wait}.rs`, `games/{browser,game_wizard}.rs`, and `setup/first_run.rs`. They navigate, perform commands, toggle disclosure, or show an unavailable action, not a checked selection. First-run game-entry buttons dispatch paths/presets; Wizard Version/Loader/Location and available OptiFine open editors or pickers, while unavailable OptiFine is a disabled action. The actual choices in the opened pickers are separate controls. Neither import renderer calls `ActionRow`.
- Ordinary ActionRow still uses `.items_start()` and a 1.5 px leading inset, with `.self_center()` for the trailing slot. Its wrapped-copy regression passed. No centered ActionRow variant, Card migration, title-accessory change, new list, or attempt-2 logic change is justified. `selection_card`, Radio/Checkbox and read-only Cards remain intact. The missing future row-11 list was neither added nor claimed.

## Rendered GPUI findings

Temporary test-only probes used existing selectors and `gpui_base` accessibility snapshots in the product Drawer under `ProductRoot`. The table gives the actual reported viewport and debug bounds in logical px, not a 360×720 physical window. Every indicator was 16×16 with 16 px right inset. The measured vertical center delta was **0 px** in all listed cases; the probe asserted a half-device-pixel tolerance.

| Viewport | Rendered choice | Row x/y/w/h | Indicator x/y | Row and indicator center Y |
|---|---|---|---|---:|
| 360×768 | Source radio | 20 / 283 / 320 / 112 | 308 / 331 | 339 |
| 432×768 | Source radio | 20 / 283 / 392 / 112 | 380 / 331 | 339 |
| 504×768 | Source radio | 20 / 283 / 464 / 112 | 452 / 331 | 339 |
| 360×768 | Candidate checkbox, long wrapped version | 20 / 507.5 / 320 / 346 | 308 / 672.5 | 680.5 |
| 432×768 | Same wrapped candidate | 20 / 507.5 / 392 / 274 | 380 / 636.5 | 644.5 |
| 432×768 | Unsupported, unchecked disabled checkbox | 20 / 507.5 / 392 / 116 | 380 / 557.5 | 565.5 |
| 432×768 | Saved, checked disabled checkbox | 20 / 631.5 / 392 / 86 | 380 / 666.5 | 674.5 |
| 432×768 | Standalone Shared policy radio | 20 / 386 / 392 / 188 | 380 / 472 | 480 |
| 432×768 | Standalone Isolated policy radio | 20 / 582 / 392 / 188 | 380 / 668 | 676 |

The source radio stayed centered when Tab-focused; snapshot name `Minecraft Launcher. 1 game`. Tab also reached the separate View `Button` named `1 game`. Candidate `one`, `unsupported`, and `saved` exposed `CheckBox` with those names; the disabled two retained disabled/checked state and ignored clicks. Existing `import_list_keeps_bulk_selection_and_uses_only_header_back` toggled an enabled candidate with Space without changing the neighbor, and the separate `import-data-one` `Button`, named `Temporarily isolated. Adjust the data location for one`, reopened DataPolicy with Enter after Back restored its focus, without selecting `one`. The policy radios exposed `RadioButton` and names beginning `Shared.` and `Isolated.` followed by their distinct fixture directories. The selection-reveal owner independently checks current whole-card centering during motion/wrapping and distinct checkbox/Adjust keyboard activation.

Two exploratory runs went red on keyboard assertions added to the *extreme* wrap fixture: first the added bounded Tab search did not reach the candidate, then a modified attempt involving fixture replacement and pointer selection failed the accessibility-node expectation. The long card extends below the viewport in both measured sizes; these probes did not establish that scroll/focus geometry or a production alignment regression. The completed run measured wrapping there and used the separate visible product fixtures for keyboard coverage. Do not infer Tab reachability for the extreme scrolled case. No production source was changed between probe runs, and the temporary probes were removed rather than left as new tests.

## Commands and worktree verification

Single existing checkout; HEAD `97f62126e1513c2399c0ab9224a63db456d20f25`. Baseline ran before test instrumentation. Each filter below used `TMPDIR="$owned_tmp" CARGO_NET_OFFLINE=true caffeinate -i cargo test --locked -p block-ui --lib FILTER`, with a per-run owned root. Probe runs used `TMPDIR="$owned_tmp" CARGO_NET_OFFLINE=true caffeinate -i cargo test --locked -p block-ui --lib drawer::tests::import_ -- --nocapture`: two exploratory runs exited 101 (10 passed/1 failed each, described above); the completed probe exited 0 (11 passed/627 filtered). Final source-only functional checks use the pre-probe bytes, not a saved binary. Results are passed/filtered, not additive:

| Filter | Baseline | Final restored |
|---|---:|---:|
| `action_list` | 3/635 | 3/635 |
| `selection_reveal` | 3/635 | 3/635 |
| `import_games` | 12/626 | 12/626 |
| `drawer::tests::import_` | 11/627 | 11/627 |
| `game_wizard` | 63/575 | — |
| `wizard_component_menu_rows_stack_and_grow_with_their_content` | included above | 1/637 |

All baseline and restored filters exited 0. `GIT_MASTER=1 git diff --check HEAD -- crates/block-ui/src/controls/action_list.rs crates/block-ui/src/controls/components.rs crates/block-ui/src/games/import_games.rs crates/block-ui/src/games/game_wizard.rs crates/block-ui/src/overlays/drawer_tests.rs` and `GIT_MASTER=1 git diff --cached --exit-code` both exited 0. SHA-256 before/after equality was verified for those five files plus `controls/selection_reveal_tests.rs`, `games/game_wizard_tests.rs`, and `setup/first_run.rs` (all under `crates/block-ui/src`). Unchanged code size (nonblank/noncomment) includes ActionRow owner's 316 lines, components' 1,889, import's 2,096, Wizard's 3,560 and Drawer tests' 1,589; splitting these pre-existing owners would change protected scope, with no alignment fix to make. No new parameter, verification layer, naming smell, or retained test. No staging, commit, push, delegation, or extra checkout/source copy.

## Nine ultraqa dispositions

| Class | Disposition |
|---|---|
| `malformed_input` | No parser or boundary change; long synthetic version string exercised rendered wrapping, not malicious import input. |
| `prompt_injection` | N/A: no instruction channel or model integration. |
| `cancel_resume` | Existing Drawer import tests passed unchanged; not a new cancellation claim. |
| `stale_state` | Selection and separate policy focus exercised through existing Back/Enter; source/Drawer logic unchanged. |
| `dirty_worktree` | Protected files matched pre-probe digests; index empty, unrelated work untouched. Only this evidence remains from the task. |
| `hung_or_long_commands` | All watched runs exited and owned roots removed. Patch-time LSP requests timed out; Cargo compiled the probes and restored tests. No timeout was treated as success. |
| `flaky_tests` | Baseline and restored suites both passed; completed probe passed. Two different exploratory assertions failed as described, not retry-to-green evidence or a flake-rate claim. |
| `misleading_success_output` | Nonzero locked test selections and explicit row/indicator bounds; no pre-fix geometry red, fix, 360×720 fixture, or native desktop pass claimed. |
| `repeated_interruptions` | Existing focus-restore/re-entry and selection-reveal reversal passed; no hardware stress or OS interruption run. |

**Cleanup and limits.** Each watched batch created its root via `mktemp -d "${TMPDIR:-/tmp}/block-row8-selection.XXXXXX"`, used an EXIT trap with `rmdir` and `test ! -e`, and emitted a `CLEAN` receipt. All five suffixes (`dxQtHM`, `05BRrN`, `gflJlL`, `9xmXKG`, `SZFoEu`) were confirmed absent; `pgrep -x caffeinate` exited 1 after completion. No power settings were changed. Completion notifications were the watcher. Results are Darwin arm64 GPUI geometry, simulated keyboard and GPUI accessibility snapshots only. Physical macOS, Linux ARM64, and Windows AMD64 desktop verification, capture, and remote access were not run. No full workspace `just check` or complete row-8 acceptance claim.
