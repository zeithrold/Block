# Row 8 — neutral Java fact only

**Claim for independent review:** Quick Details now shows an ordinary read-only fact, “Java runtime — Not checked.” It follows Minecraft when that field exists, precedes the loader, and is still shown when Minecraft is unknown. The Simplified Chinese and Japanese strings are “Java 运行环境：未检查” and “Java ランタイム：未確認.” `wizard.json` uses the existing `zh-Hans` key and full-width colon convention for CJK. “Not checked” describes the absence of an assessment; it is not a warning, a missing-installation claim, or a compatibility result.

Layout: the existing Quick Details scroll body remains the sole details scroller; Java uses the same fact renderer and wrapping as its neighbors. Back remains the only detail action. No style, navigation, defaults path, probe, severity Tag, confirmation, or compatibility policy was added.

## GPUI evidence

Darwin ARM64, existing checkout. Command prefix: `cargo test --locked --offline -p block-ui --lib -- --exact`. Final run: **5 passed, 0 failed, 634 filtered out**, 0.41 s, exit 0.

- `first_run_tests::initialization_opens_the_setup_center_and_a_report_only_reports_a_count`
- `drawer::tests::first_run_quick_details_reverse_to_the_clicked_game`
- `first_run_tests::late_discovery_keeps_choice_order_and_saved_imports_stop_reminding`
- `drawer::tests::import_source_button_counts_its_selected_games_and_keeps_list_access`
- `drawer::tests::import_data_mode_keeps_unchecked_selection_and_restores_focus`

The unchanged first-run journey passed first. The extended journey then failed before the production edit with `missing rendered control: quick-java-runtime`. At 360×720 under reduced motion, the final journey observes the Java fact's positive-height bounds inside the detail viewport and above the loader for the warning-bearing fixture with no Minecraft version. It checks that Back is the only observed Drawer button or link. Existing nested Escape and candidate focus, root Escape/focus/Enter/Close, empty reopened catalog, untouched source sentinel and entry count, and retained manual draft assertions remain intact. Two intermediate assertion attempts were corrected: the nested Drawer does not show root Close, and geometric inclusion alone counts covered Overview controls. The final assertion scopes observed actions by Drawer ancestry.

The plain fact renderer exposes bounds but not literal glyph text through this harness; the GPUI test does not assert the copy. The locale JSON and exact lone new entry were checked separately. `rustfmt --edition 2024 --check` passed for both touched Rust files. Existing large journey and locale files were not split because the request limits the edit to the current owner and exact new locale entry.

## Integrity and open evidence

All 22 digests in `task-3-target-evidence-reviewed-manifest.sha256` matched before and after. Workspace fingerprints (excluding `.git`, Cargo `target`, and `.senpi` harness state) were used for scope comparison without Git. The owned `caffeinate -i -t 900` process was stopped; `ps -p 75676` returned no process. Test invocations used individually owned temporary directories and removed them on exit.

No desktop was driven: the approved driver was unavailable recently and native driving was excluded from this task. macOS ARM64 native visuals, Linux ARM64 native visuals and CJK shaping, Windows AMD64 native visuals, contrast, and screen-reader output remain unverified. The GPUI run is not a native visual QA pass. No Git, remote, distribution, or additional checkout was used. The independent gate, reason-Tag evidence and full row 8 remain open.
