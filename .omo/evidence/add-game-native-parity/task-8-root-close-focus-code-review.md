# Row 8 — independent root × focus code review

**Verdict: PASS for the eight-line assertion; no blocking finding.** This is a source and byte-provenance review, not the executor's test result, the eventual gate, or native acceptance.

## Byte provenance

I read the full claim and the complete existing journey and `inspect_quick_details_and_return_to_candidate` helper. I hashed the current raw bytes of `crates/block-ui/src/setup/first_run_tests.rs`, then removed only lines 561–568 in memory: the single `assert_eq!` block, including its trailing newline (305 bytes at zero-based offset 23,691). The retained prefix and suffix were copied from the original raw buffer, without re-encoding.

| Bytes hashed | SHA-256 | Claim |
|---|---|---|
| Current file | `ee1f84781aba3a1d8bdb23ddb6a92794ef863198807a5735d7084ed36b61dd3b` | Match |
| Reconstructed preimage | `65dd11fa35eebe48d58142eafad44bb93f1942035c51d6e4fadd8ff35572654f` | Match |

The assertion follows the existing post-× logical dismissal/Overview check and precedes the catalog and source observations. Nothing in the helper, discovery fixture, Escape/Enter sequence, catalog check, source sentinel and entry count, or retained manual draft identity/value check changed.

## Production path and observation

- **Capture and ownership.** In `setup/first_run.rs`, the Overview `setup-game` row tracks the stable overlay trigger handle and dispatches `Action::Game`. With discovered games, `games/quick_import.rs::open_quick_import` sets the root page to `Page::Quick`, focuses that trigger, then opens the Import Games Drawer. `overlays/overlays.rs::Overlays::open` captures the invoking focus and `open_surface_sheet` passes it to `overlays/drawer.rs::DrawerLayer::open`; the open sheet takes focus.
- **Pointer × versus Escape.** The test clicks the live `drawer-close` bounds, not an action or model method. The header button's callback in `DrawerLayer::panel` directly calls the revision-scoped `dismiss_surface_overlay`. Escape enters through the Sheet's keyboard Cancel/close-request route, with nested selector interception where applicable; they converge at the same dismissal owner. Quick Details is another distinct case: the owner routes dismissal to `ImportGames::Back` and `games/import_games.rs` returns to the candidate opener without retiring the Drawer. The helper checks exactly that after nested Escape. Root Escape then retires the Drawer and checks Game focus, and the existing Enter reopens it before the pointer click. Thus × tests a distinct input and wiring path, not a second retirement algorithm. There is no Enter after ×.
- **Retirement.** At root, `dismiss_surface_overlay` removes the logical entry, runs `import_games_closed`, and calls `DrawerLayer::close` without replacing the saved return handle. The layer marks the matching presentation closing; on `PresencePhase::Absent`, `render` calls `retire`. Retirement takes the saved handle and defers focusing it when no Drawer is active and no dialog owns focus. The logical-stack assertion alone does not demonstrate that the focus return happened; the added assertion observes the settled result.
- **What is measured.** After the simulated pointer click and `run_until_parked`, with no intervening focus-moving input, the GPUI snapshot for the rendered `setup-game` node must report `Some(true)`. A missing node, absent focus observation, or `Some(false)` fails. This checks the target in the 360×720 reduced-motion GPUI journey; it does not pin a focus handle, intermediate event, or retirement timing. It does not prove that × re-entry via Enter works, that focus is never transiently elsewhere, that animated exit or dialog/reopen races behave correctly, or that OS accessibility, visible focus indication, or native Linux/Windows interaction works.

## Four test questions

1. **Observable contract:** Dismissing the root Quick Discovery Drawer with its rendered × leaves the Overview Game control focused. The assertion message names the action and outcome inside the unchanged broader journey; the existing function name is not a dedicated focus-test name.
2. **Credible regression:** Pointer dismissal could still remove the logical root entry but let the close button's focus handling leave focus on the retiring control or redirect it to the window fallback instead of Game. The dismissal check and root Escape/Enter could stay green while this assertion reads `None` or `Some(false)`. Loss of the saved handle in shared retirement is another failure this assertion can catch, but one that may also break Escape. This is source reasoning, not a mutation result.
3. **Coverage gap:** Before the insertion the × branch checked dismissal and unchanged catalog/source; its later pointer click on Game can set focus again and therefore masks a failed return. The neighboring Escape assertion and Enter cover the keyboard path, and the helper covers nested Back and candidate focus. `overlays/drawer_tests.rs::import_header_keyboard_back_and_close_preserve_dismissal_policy` covers generic dismissal and invoking-handle return with an injected Progress page; it does not exercise the first-run Quick Discovery/Overview Game trigger wiring. Extending this journey adds the missing observation without another fixture or test declaration.
4. **No test-only production seam:** The existing live bounds lookup, simulated pointer input and semantic snapshot suffice. The diff does not add a getter, inject a focus value, expose a handle, or call the dismissal owner directly.

## Rust and overfit review

The assertion uses the existing typed `Option<bool>` observation, compares it to an independent exact expectation, and does not erase missing data with a default or a panic extraction. It introduces no new API, explicit allocation or clone, unsafe code, cast, arithmetic, enum branch, resource, async task, or lint suppression. Its `cx.update` usage and assertion layout match the neighboring root-Escape check. The test module already exceeds the 250-pure-LOC threshold (now 2,652 under the programming skill's line filter); the existing broad journey and file structure are carried because this is an eight-line, review-only slice, not a refactor. No other Rust issue found in the insertion.

**Test ledger: `R` — retain the root × focus observation.**

- **Cannot fail / change certificate:** `Some(true)` is neither derived from the result nor a check for the presence of the patch. A closed Drawer with the wrong focus is a distinguishable runtime outcome.
- **Mock echo / fabricated postcondition / capability restatement:** The synthetic discovery fixture supplies candidates, not the post-click focus. The checked value is live node state, not a capability flag or a fixture-provided receipt.
- **Implementation mirror / input transcript:** No private focus field, callback count, action transcript, handle identity, or retirement sequence is asserted. The input is a click; what is checked is the rendered control's eventual focus.
- **Source grep / prose pin / copied inventory:** IDs locate live controls, not source lines or translated prose. The diagnostic text is not asserted. The selector is a deliberate dependency on identifying the intended control in the test harness.
- **Duplicate contract / layer replay / near-duplicate cases / seam keeper:** The repeated lookup shape witnesses a different event path with a distinct failure mode. Neither the generic Drawer coverage nor nested candidate focus owns this exact journey, and no new declaration, shared-helper replay, or test-only production seam is introduced.
- **Misnamed:** The inherited name describes setup initialization and discovery counts. The added diagnostic names precisely the extra observation; it does not promise post-× Enter or native acceptance.

## Review boundary

The claim records one focused Cargo test pass on Darwin ARM64; I did not rerun it or independently verify its process teardown. No code edits, tests, build, mutation, Git, network, or host QA/operations were performed for this review. This was a short read-and-hash review with no long-running job or inhibitor started; there was no review-owned inhibitor to tear down. Native acceptance and the eventual gate remain separate.
