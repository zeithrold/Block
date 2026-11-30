# Block: Pilot Task List

Date: 2026-10-21; updated 2026-11-06. The current checkpoint below incorporates the compact UI delivery; dated assessments and checklists retain their historical evidence and do not override it. E01–E03 evidence calibration, including source-stamped Windows verification, was completed 2026-10-24. This file replaces `gpui-ui-parity-plan.md` and `gpui-ui-parity-goal-prompt.md` as the entry point. Milestone II execution prompt: [archived goal prompt](archive/codex-goal-prompt.md).

## Development milestones (user decision, 2026-10-23)

| Stage | Focus | Owner / current state |
| --- | --- | --- |
| Pilot Milestone II | Basic usability: real features and end-to-end flows work. Interaction polish is deferred. | DeepSeek; complete at `f2a5fd7`, with documented compatibility and environment boundaries. |
| Pilot Milestone III | Interaction quality: inspect and fix interactions one by one, including visual presentation, navigation, input, focus, overlays, motion and feedback. Architecture design is deferred. | Codex; compact UI increment implemented at `d7b65da`, with full local checks and Linux ARM64 native verification. Full-product user acceptance and other-platform verification remain pending. |
| Pilot Milestone IV | Begin architecture design, using the working product and interaction findings as inputs. | Future stage; implementation of a redesign needs its own scope. |
| v0 | First public unstable release. | Future stage; release preparation and publication are separate from Pilot completion. |

These stages supersede the earlier combined Pilot acceptance gate and the rule that architecture waits for v0. Milestone II still requires real behavior rather than placeholders, safe persistence, and explicit compatibility limits. An interaction defect that blocks a core flow remains a Milestone II usability issue; visual or interaction refinement belongs to Milestone III. Only the user's review sets Accepted in Milestone III. Missing visual acceptance does not by itself block Milestone II completion.

## Current checkpoint (2026-11-06)

- The compact UI increment is delivered: all pages use 360×720 logical content bounds; collections use list → detail → editor navigation; setup/import, authentication, Settings/About, crash help and overlays are adapted. Scroll snapshots/restoration, exit guards, retained drafts and focus restoration have regression coverage.
- `just check` passed, including 599 UI tests and 3 framework tests; Python's 23 tests passed. Native app builds passed on macOS ARM64 and Linux ARM64. Linux ARM64 evidence covers 98 scenes in both themes (196 captures, 196/196 content assertions), actual input journeys and normal/reduced-motion toast traces.
- Delta archival/removal, research, implementation and owned QA-resource cleanup are complete for this increment. Earlier paused 9/19 task counts are historical. See the final "恢复交付验收" section in [the handoff](../UI_REFINEMENT_HANDOFF.md) and the local [delivery index](../target/ui-refinement-20261105/DELIVERY.md).
- Delivery records identify implementation `d7b65da` and handoff `9fa9c3e`, with a clean tracked worktree at delivery and neither commit pushed. This documentation update does not verify current remote CI, push commits or publish a release.

Remaining work:

1. Complete the user's page-by-page visual and interaction acceptance. The current scene contracts do not inherit older React/reference equivalence conclusions; no `Accepted` marker changes here.
2. Verify the compact increment on the other applicable native platforms, retaining the documented compatibility limits. Linux ARM64 evidence and macOS build success do not establish Windows/macOS native interaction acceptance.
3. Obtain remote CI and package evidence for the delivered revision before release. The historical 2026-10-25 run (`d9041b0`, `40153043866`) had five of six jobs pass and a Linux AMD64 D-Bus link failure; its package jobs were skipped. It is not evidence for this increment. See [current status](STATUS.md) and the [glibc baseline report](linux-glibc-baseline.md).
4. After the interaction stage, proceed to Milestone IV architecture design; prepare and publish v0 as a separate stage.

The compact increment did not repeat live Microsoft authentication or game gameplay acceptance. Black XWayland full-screen recordings do not prove cross-window motion; the handoff records the narrower usable evidence. Full gate logs, native evidence and remaining limits are summarized in [STATUS.md](STATUS.md#current-checkpoint-2026-11-06).

## Historical handoff snapshot (2026-10-23, reviewed HEAD `f2a5fd7`)

- DeepSeek completed Milestone II under the scoped v8 prompt in the [archived goal prompt](archive/codex-goal-prompt.md). Codex's handoff review confirmed artifact counts and links; the subsequent Milestone III screenshot/source assessment found content and comparison issues listed below. Neither review repeats native E2E or sets Accepted. v6/v7 are in Git history.
- CI: latest completed four-platform run is green at `df2db40` (run 39885268348); `c8406ad` and `f2a5fd7` documentation runs are still in progress at this review. Windows ARM64 is green with an uploaded artifact at `82b3847` (run 39823711474). Pending runs retain their own result.
- Native app evidence:
  - macOS: live PKCE and Device Code; Welcome → Vanilla → main menu → Stop; relaunch and play without signing in again; overlay, IME and real quick-link drag checks passed.
  - Windows AMD64: Device Code; atomic Welcome; Vanilla → main menu → Stop; Q6 loader flows (Fabric/Quilt/Forge/NeoForge/legacy Forge), separated mode, crash help, interrupted-download retry, real quick-link drag.
  - Linux ARM64: native 1.16.5/1.18.2 wizard → Play → menu → Stop with Azul runtimes; LWJGL2 picker restriction.
  - Linux AMD64: native Welcome → Vanilla → menu → Stop; Q9 D6 short-display/reduced-motion/input checks; Authlib fixture sign-in + real avatar + injected 1.20.6 menu; provider icons; X11 quick-link drag.
  - Windows ARM64: native launcher build, Welcome, catalog, install, offline account and restart persistence passed; game rendering is blocked by the VM's missing OpenGL ICD, a recorded best-effort boundary.
- Windows Settings/SOCKS5/storage, loader and older-version flows, OptiFine re-import, queued Play, and lifecycle race fixes have evidence in STATUS.md and target/parity-shots/.
- Milestone II evidence complete: screenshot set prepared (native matrices, mapping manifest, React references/explained gaps, E2E index, per-page real-data captures, master index), plus post-revoke live re-sign-in and avatars on all five platforms. Game-menu/relaunch checks passed on macOS, Windows AMD64 and Linux ARM64; Linux AMD64 live-account game launch was skipped for time, and Windows ARM64 rendering is environment-blocked. Milestone III (Codex) owns interaction review and acceptance.
- Milestone III backlog: follow the ordered checklist below, including macOS system reduced motion, transition-frame audit and actual Settings/Accounts fit at 1280×720. The historical screenshot handoff provided structural coverage, but three real-data captures showed wrong pages and some same-name pairs represented different tasks/states. E01–E03 are corrected on 2026-10-24: six account images, 74 source-audited semantic cases and twenty asserted failure/loader-state images across macOS and Windows AMD64. Windows source retrieval, fingerprinted native build and fixture tests passed; see [evidence-calibration.md](evidence-calibration.md). These corrections do not set visual acceptance.
- Git audit: all 14 Block worktrees are clean and all local branch commits are reachable from fetched remote refs. The screenshot directory is ignored and remains local; uploading source does not upload it. The user keeps Block-UI local without committing/uploading its capture-tool changes.

## CI coverage (2026-10-23)

CI update (2026-10-23): Windows ARM64 is included in the automatic push/PR matrix alongside Windows AMD64, Linux AMD64/ARM64 and macOS ARM64. All five platforms retain native architecture guards and the same full verification script, use a 60-minute timeout and upload their own verified `block-<platform>` executable. The separate manual Windows ARM64 workflow and the redundant macOS Metal compiler preparation step are removed. Windows shares the supervisor-death, native child-process cancellation/pipe capture, launch-context/redaction and symlink protection regressions, with an additional junction-isolation test. Unix permissions/signals and Windows file-sharing tests retain their necessary OS-specific assertions. CI results apply to the revision they ran against; local test-host work follows [test-platform guidelines](test-platforms.md) without duplicating the full CI matrix. Automated checks do not close the production desktop/visual checks in M04.

## v0 product intent and recovery policy (user decisions, 2026-10-23)

These decisions refine the assessment backlog below; they are product requirements, not claims of implemented or verified behavior. On 2026-10-23 the user authorized the custom-chrome increment and subsequently the shared Toast/Drawer component work. Their implementation and verification boundaries are recorded separately. Other product changes remain planning work unless separately requested.

- **Audience:** welcome players coming from PCL who do not understand Java and want to create a game with very few decisions, play with friends, and understand failures. Adopt this ease-of-use expectation rather than reproducing PCL's entire feature set.
- **Home:** retain the prototype's restrained Home with minimal design changes. Preserve its composition, visual character, primary action and lightweight selection entry points; limit adjustments to necessary state semantics, readability and demonstrated defects. Keep the primary play action and necessary context concise; place detailed configuration, installation diagnostics and management in their respective flows. Do not turn Home into a dashboard, add permanent status panels or substantially rearrange it to satisfy individual backlog findings.
- **Window chrome:** macOS traffic lights must be removed; integrating or repositioning them is not an acceptable substitute. This supersedes the earlier native-traffic-light requirement. Preserve a usable close/minimize/drag path within the restrained product chrome. The previous Windows/Linux system titlebars were an implementation choice, not a prohibition on custom chrome. The authorized implementation uses published GPUI APIs for client decorations and records actual platform/compositor constraints. Do not claim that fixed-size windows or native rendering require a system titlebar. The macOS removal and Windows/Linux custom-chrome increment are approved for implementation; visual acceptance remains with the user.
- **Daily use and page responsibilities:** in the ordinary Bundled experience, present one player-facing Game with its name, version and associated saves/mods/settings, rather than requiring users to understand Instance/Profile relationships. Keep Separated mode as an advanced capability and preserve the existing underlying catalog. Home is for playing and switching the current game/account; Games is for creation and management, Accounts for identity tasks, and Settings for launcher behavior and new-game defaults. Restore the last valid game/account selection on reopening, reuse valid sign-in, and do not repeat technical setup for an already configured game.
- **Launcher during gameplay:** default to minimizing Block after a successful game start and restoring it after the game exits. Provide a setting to keep the launcher window visible instead. Keep preparation, download and launch failures visible; define and verify a reliable success signal rather than treating process creation alone as proof that the game is usable. Restore the same game context and show failure help when appropriate. Closing Block must leave the independently supervised game running. Restoration applies while Block is still running; it must not relaunch a launcher the user closed.
- **First run (updated 2026-11-06):** Enter the Home-sized setup overview directly, with Account before Game and language selection in the top bar. The standalone Welcome/Start step is removed. Either task may be completed first or deferred; each Wizard saves independently. Existing adjacent `.minecraft` games and official-launcher installations are copied; the latter supports batch selection. Recommended setup pins a stable Vanilla release with automatic Java; Custom setup retains explicit choices. The state-based footer retains preparation, continued pack import and direct Home choices. Completed work survives cancel/skip/restart. See [the current scene review](scene-review-status.md); the [October implementation and validation plan](onboarding-implementation-plan.md) remains historical evidence.
- **Java:** detect existing installations and reuse a compatible one before downloading another. Compatibility includes the target game's requirements, OS and architecture; an incompatible installed Java does not satisfy detection. If no compatible runtime exists, download the most suitable compatible runtime from official sources. Most suitable does not mean newest. Keep manual selection in Custom installation and put technical version/path information in secondary detail.
- **Scope:** use global official sources. Do not add BMCLAPI, China-specific mirrors/acceleration or an end-to-end OptiFine download/install flow to v0. Existing user-supplied official OptiFine JAR support is not removed by this scope decision. Do not actively promote Offline mode in onboarding or Home.
- **Modpacks:** the eventual first import scenario is a local modpack file sent by a friend. Modpack capability is deferred beyond the current v0 scope, with no promised follow-up milestone; do not make it a v0 gate or present a nonfunctional third onboarding choice. Format coverage and service/download constraints require their own later assessment.
- **Failure help:** explain the observed problem in plain language, distinguish a known cause from a hypothesis, offer an actionable next step when supported, and provide one-click diagnostic export for difficult cases. Export should assemble useful game/loader/Java/system context and relevant logs without login credentials; users share the resulting file themselves.

The three recovery levels below describe product behavior, not P1/P2/P3 backlog priority. Classify by the proposed action and evidence, not merely by the error name. Use Level 1 only for verifiable, reproducible resources owned and managed by Block; changes to user choices require Level 2, and unsupported or uncertain remedies require Level 3.

| Level | Product behavior | Examples and boundaries |
| --- | --- | --- |
| 1 — Automatic recovery with Toast | Perform bounded recovery without confirmation and show a concise Toast stating what Block is doing. Update/coalesce feedback for the same task rather than stacking messages. Keep progress in the task page; if recovery fails, retain the error and next actions there. | Resume/retry the same interrupted download; reacquire a managed file with a trusted expected checksum after failed verification; fetch missing dependencies from the already selected official installation plan; repair an incomplete Block-managed runtime installation using the same selected compatible version. Do not overwrite unverified user changes, touch a running session, silently switch versions/sources, or retry indefinitely. Lack of sufficient ownership/integrity evidence excludes automatic replacement. |
| 2 — Explain and ask before changing state | Explain the proposed change, its target and likely effect, then offer an explicit action. Keep the current state if the user declines. | Adjust memory/JVM arguments; select a different Java for an existing game; change game/loader versions; disable/replace mods; reset configuration; move/delete player data or retained storage copies. An unsupported diagnosis is not sufficient to recommend any of these as a known fix. Never modify an external Java installation automatically. |
| 3 — Explain limits and support handoff | State what is known, what remains uncertain and any supported next step. Offer one-click diagnostic export for technical handoff. Do not apply speculative fixes. | Unknown crashes, uncertain mod conflicts, unsupported runtime/graphics environments, and ambiguous ownership/lock/session failures. Do not delete reservation markers, terminate processes or remove mods as a generic repair. A clear environment limitation may be explained confidently even when Block cannot repair it. |

Apply the levels to common remaining cases as follows:

| Case | Classification and next step |
| --- | --- |
| Interrupted network transfer or failed checksum of a managed download | Level 1 within bounded retries and trusted resource identity; after exhaustion, retain a clear failure with Retry/details rather than an endless Toast loop. |
| Missing or incomplete managed Java for the selected plan | Level 1 when the required version is known and the destination is owned by Block; choosing a different runtime for an existing game is Level 2. |
| Detected incompatible user-selected Java | Level 2: explain and offer selection of a compatible runtime without changing the external installation. Initial Quick start provisioning follows the automatic Java rule above. |
| Memory/JVM, mod, loader or game configuration changes | Level 2 only for an evidence-backed proposal; uncertain cause or no supported proposal is Level 3. |
| Expired sign-in or denied account access | Explain and provide a sign-in/retry action under Level 2; never silently switch identities or fall back to Offline mode. No technical export is necessary for a straightforward sign-in requirement. |
| Explicit disk-space or permission failure | Explain the affected location and offer a specific user-controlled action under Level 2. Do not silently delete files, change permissions or relocate data. Ambiguous causes use Level 3. |
| Existing active session, unexplained lock or stale reservation | Wait for a known active operation where applicable; no destructive automatic recovery. Explain a known recovery procedure under Level 2, otherwise use Level 3 and preserve evidence. |
| Unsupported graphics/runtime environment or unknown game crash | Level 3: explain proven limits, label hypotheses and offer diagnostic export. Do not promise an automatic driver/environment fix. |

## Pilot Milestone III: ordered To-Do

Assessment baseline: Native `5538bf3`; prototype `fd2713b` with the existing local capture-tool changes. The assessment inspected all 71 Windows light scenario comparisons, representative dark/macOS scenarios, the 72 real-data page captures, current source and archived live/motion evidence. It did not produce a new native interaction PASS. The checkboxes below track complete items; M04 has a completed first implementation increment, with its remaining platform and acceptance boundaries recorded separately. Original finding IDs are retained; V01/V02, R01/R02, H05 and M04 add the agreed onboarding, Java, recovery, daily-use and window-chrome requirements. P1/P2/P3 indicate experience priorities, not security severity.

Judge the product by task clarity, truthful state and recoverability under the product decisions above. Use the prototype as a reference, retain its restrained Home, and do not treat every prototype detail as an unconditional pixel target. Preserve fixed-size windows, functional close/minimize/drag behavior, in-window overlays, published unmodified GPUI crates, per-Wizard setup persistence, real authentication, official-source installation, safe persistence and queued launch. Remove macOS traffic lights under the new window-chrome requirement rather than preserving native decorations as a blanket constraint. Onboarding now uses the Account/Game overview and Recommended/Custom paths in the 2026-10-24 decision. Keep architecture design in Milestone IV and accessibility work deferred. Only the user's review sets Accepted.

### 0. Correct the review evidence first

- [x] **E01 — Replace three incorrect real-data captures.** Complete on 2026-10-24: all three incorrect light images replaced, both themes refreshed (six PNGs), every replaced image/receipt archived immutably and title/viewport/unique-content assertions enforced before publication. macOS records commit + working-source/binary hashes; Windows's rebuilt binary and both account captures record the verified source fingerprint and immutable commit identity. See [evidence-calibration.md](evidence-calibration.md). File existence alone is not coverage.
- [x] **E02 — Audit semantic equivalence in the comparison manifest.** Source audit complete for 74 current stems on 2026-10-24. Removal objects, provider creation/editing, Vanilla/Fabric, search/catalog empty, expired/closed auth and Welcome task strategies have explicit scopes. Registry/generator retain unknown historical focus/scroll/commit fields, merge checked receipts and label reused list/detail images without counting independent full-state parity. See [evidence-calibration.md](evidence-calibration.md).
- [x] **E03 — Make fixtures represent the states under review.** Complete on 2026-10-24: `home-error` has an actual Failed target and Retry download; search-empty, zero-compatible-builds, loading and request failure are distinct. Two fixture tests pass on macOS and Windows AMD64, and twenty light/dark scenario captures pass page/content/hash checks. The old incomplete Home images are archived; current Windows/macOS review paths use the corrected fixtures. Synthetic identities/initials and forced reduced motion are recorded. Use live skin evidence and recordings for avatar/motion review; [details](evidence-calibration.md).

Exit criterion: expected pages and task states are visibly correct, comparisons state their limits, and static fixtures are not presented as live behavior or motion acceptance.

### 1. Correct action and state semantics

- [ ] **S01 — Make Back, Cancel, Close and Finish mean different, consistent things.** The account wizard's top Back cancels the whole flow, while its footer Back changes steps; completion still exposes exits that discard the prepared identity. Reserve Back for a previous step, label task exit by its consequence, and emphasize Finish on completion. Apply the same rule to game editors where Back currently discards drafts. Protect costly prepared state where needed without adding confirmation to every navigation action. Verify the destination, discarded state and restored focus through the native app.
- [ ] **S02 — Distinguish drafts, previews, durable saves and immediate actions.** Replace `Saved for this session` in persistent Settings with accurate saved-state wording. Give irreversible, immediately applied Profile mode conversion a footer that cannot imply Cancel undoes it or Save is still required. Make appearance preview and leaving Settings with unsaved edits understandable; explicitly evaluate draft retention versus a targeted discard prompt instead of silently introducing autosave. Verify save/restart, cancel and conversion behavior separately.
- [ ] **S03 — Put player tasks ahead of implementation details.** Replace first-level UTF-8 byte limits, raw byte counters, refresh-credential terminology and catalog/transaction descriptions with clear outcomes and next actions. Keep necessary validation and truthful unknown states. Use task summary, recovery details and optional diagnostics as separate levels; never invent file names, overall percentages or remaining time.
- [ ] **G01 — Keep Bundled mode's visible objects coherent.** Avoid presenting the same Game and Initial Profile as separate beginner decisions. Make removal titles and buttons name the same object; reserve explicit Instance/Profile relationships for Separated mode. Distinguish the inspected item, the Home selection and a running session; reconsider `In use` where it only means selected. Preserve the existing catalog model and one-way conversion policy.
- [ ] **R01 — Apply the agreed three-level recovery policy.** Assess each recovery action against the policy above. Bound automatic retries, verify ownership/integrity before replacement, and show coalesced action-specific Toast feedback. Preserve a persistent failure and next action after exhaustion. Require explicit confirmation for configuration/user-data changes; preserve sessions, external runtimes and user modifications. Verify recovery, declined changes, exhausted retry and unsupported cases through native flows before claiming completion.
- [ ] **R02 — Make difficult failures understandable and exportable.** Lead crash help with a plain-language explanation and the best supported next action; separate observations from suspected causes. Assess the existing diagnostic/export capability and add a one-click package of relevant logs and game/loader/Java/system context with credentials excluded. Verify the export is useful to a helper, handles partial/missing logs, reports export failure and can be located by the user. Creating an export never sends it to another person automatically.

Exit criterion: a user can predict what each action changes, what survives leaving/restarting, and whether a label describes selection, installation or a running game.

### 2. Complete the daily launch flow

Review Home → switch game/account → Launch → download or queue → Running → Stop → launch again as one continuous task before doing broad cosmetic changes.

- [ ] **H01 — Give running and stopping their own task presentation.** Remove installation-resource counts such as `0 resources verified · overall total unknown` from Running; eliminate repeated Running/PID text and keep PID in diagnostics. Present preparation, download/verification, queued launch, starting, running, stopping and failure distinctly. Verify that Stop provides continuing feedback until the actual session state changes.
- [ ] **H02 — Make account switchers focus on selection.** Move per-row Remove actions into account management or a clearly secondary menu. Reduce repeated environment text and redundant search controls, while preserving enough provider information to distinguish same-name identities. Show Clear when relevant. Verify selection, keyboard navigation, Escape and return focus in the actual sheet.
- [ ] **H03 — Make the launch target and queue consequences explicit within restrained Home.** Preserve the prototype's minimal composition, visual character, arrangement and portrait Home; make only necessary state/readability corrections in existing elements. Use concise existing context for the current game and essential version/loader information instead of adding dashboard cards or permanent status panels. Review which target queued launch binds to, how selection changes affect it, and how users cancel the queue without confusing that action with stopping installation. Distinguish no-account, no-game and fully empty states with one relevant next action. Use account-first onboarding without promoting Offline mode; preserve the backend's ability to prepare/download without sign-in where otherwise available. Review focused before/after comparisons against the prototype to guard against unnecessary Home redesign.

  Home action-state correction (2026-10-23): the primary action now explicitly uses the Primary variant for Create/Launch/Retry download/Download instead of overriding only an Outline button's idle colors. Native rendered regressions cover normal, hover and pressed readability in both themes. Continue desktop review of pointer, keyboard-focus and disabled states; this correction does not close H03 or set Accepted.
- [ ] **A01 — Correct provider-specific identity markers.** Accounts currently share a generic Account icon path that adds a blue Microsoft-style Grid marker and badge treatment even for Offline identities. Represent Microsoft, Offline and Authlib accurately; use a real provider icon when available and an explicit fallback otherwise. Verify both themes with mixed account types. This is a presentation defect, not evidence that authentication used the wrong provider.
- [ ] **H04 — Improve real skin rendering without replacing identity data.** Preserve crisp Minecraft face/hat pixels when enlarged; inspect the current scaled full-skin crop and renderer sampling on real displays. Keep transparency, real cached skin data and initials fallback. Use suitable smooth scaling for ordinary provider artwork rather than forcing all images into pixel rendering. Verify Home, list and selector sizes on Windows and macOS.
- [ ] **H05 — Complete the daily launch and window lifecycle.** Restore the last valid game/account selection and reuse valid authentication without repeating technical setup. Assess the current lifecycle, then provide default minimize-on-success and restore-on-exit behavior, with a persisted keep-window-visible alternative. Define a supported launch-success signal and retain visible progress/errors before success; verify early exit, normal exit, crash, stop, repeated launch and each preference on supported native platforms. Keep the original game context, avoid repeated minimization/restoration or stealing focus after a manual window action, and preserve independent game survival when Block closes. Do not reopen a user-closed launcher as an exit side effect. Record unsupported platform observations rather than silently equating process creation with success.
- [ ] **D01 — Organize downloads by installation/repair task.** Lead with the game, current phase, known progress and recovery actions. Move observed-resource verification groups, cache hits, hashes and transport counters into details. Keep progress indeterminate when the full total is unknown. Evaluate file detail as a subview of the same sheet instead of an additional dialog; if stacking remains, verify Back/Escape order and scroll restoration. Confirm retry preserves the existing game and queue behavior remains clear.

Exit criterion: the selected target is clear, queue/stop/retry consequences are predictable, running UI contains no installation-only residue, and interrupted installs recover without duplicate games.

### 3. Refine game management and creation

- [x] **V01 — Implement the first Account/Game onboarding increment.** The 2026-10-24 implementation offers Home-sized Welcome and source selection, independent task saves, batch copy import, and Recommended/Custom game setup. Recommended pins stable Vanilla with automatic Java and a default name/location; Custom retains deliberate component choices. Cancellation, skip/restart persistence, selection and return routing have automated regressions. macOS fixture input and motion checks pass. Modpack import remains outside scope. Remaining platform/live-provider acceptance and the subsequent detailed account/game Wizard review are tracked separately in [the execution record](onboarding-implementation-plan.md); this checkbox does not set Accepted.

  Follow-up (2026-10-24): the 160 px Welcome control now shrinks toward the actual pointer exit crossing and keeps partial fill through reversal; the central group moves up about 27 px. All five native gates pass (631 macOS tests; 629 on each Windows/Linux architecture). Desktop replay, synthetic versus normal-engine coverage, capture formats and the recovered Linux AMD64 disk failure are recorded in [the platform follow-up](onboarding-platform-followup.md). Detailed account/game Wizard polish and user acceptance remain separate.
- [ ] **V02 — Assess and enforce reuse-first automatic Java preparation.** Detect existing compatible Java installations before downloading a new runtime. Validate game/OS/architecture compatibility and runtime usability, define deterministic selection among compatible candidates, and download a suitable official runtime only when none qualifies. Do not interpret newest as best or alter an external Java installation. Keep the recommended path automatic, show concise preparation/reuse status, and retain technical/manual controls in the custom path. Verify compatible-existing, incompatible-only, no-runtime and failed-provisioning cases.
- [ ] **G02 — Rebalance game details and contain long paths.** Surface the useful game/installation/launch summary before repeated immutable-component explanations push preferences below the fold. Explain fixed version/loader choices once. Show a managed-location label or short path by default, with a way to inspect/copy/open the complete location; constrain wrapping or ellipsis inside cards. Verify long Windows/macOS paths and names without shrinking all text.
- [ ] **G03 — Make the OptiFine entry reach the relevant editor.** OptiFine and Instance settings currently both open the general Instance editor, whose initial fields precede the OptiFine section. Either provide a focused OptiFine editing context or reveal/focus that section reliably. Retain the game identity, official-JAR import, compatibility checks, cancel/save behavior and reinstall semantics. Verify the native landing position and draft handling.
- [ ] **W01 — Choose containers by task complexity.** Evaluate right-pane subpages for version, loader, runtime/location and OptiFine tasks that need long lists or multiple fields; keep short confirmations as Dialogs and quick selections in appropriate sheets/popovers. Preserve the single-window/component-library requirements. Avoid duplicate background titles/Done footers behind a section dialog. Reduce first-level catalog/keyboard explanation so useful results remain visible, while retaining explicit ARM64 disabled-version reasons.
- [ ] **W02 — Fit component tiles to normal content.** Eliminate default-state truncation such as `Automatic Ja…` and `Download, then sel…` using concise values and complete essential status. Compare four-across tiles with two-by-two or compact-row variants within fixed windows. Keep the four component concepts without treating square geometry as a requirement; do not hide required information solely in a tooltip.
- [ ] **W03 — Make review emphasize actual choices.** In Custom installation, lead with game, version/loader, account, intentional overrides and the consequence that creation begins downloads. Put exhaustive defaults behind an expandable summary; replace undifferentiated Change links with clear targets. Quick start uses concise installation context without adding an exhaustive review step. Remove redundant Bundled Game/Profile summaries. Verify that change/return preserves drafts and failed downloads remain retryable after successful creation.

Exit criterion: entry points land in the intended context, common fields and decisions are easy to find, normal content is readable, and review explains the impending action without exposing unnecessary internal concepts.

### 4. Refine account and settings tasks

- [ ] **A02 — Make the default Microsoft action easy to find.** Put the primary sign-in action near its explanation and keep Device Code as a clear alternative. Keep copy/open/approve/wait actions in a readable order on the device screen; avoid duplicated waiting/security explanations that push browser recovery below the fold. Preserve real browser authorization, source URLs, expiry and cancellation semantics; do not reproduce the prototype's local approval simulator.
- [ ] **A03 — Adapt account flow presentation to the identity type.** Keep Offline support secondary rather than actively promoting it in onboarding or Home; evaluate a shorter local-name/confirmation presentation within account management. Use an explicitly named character-selection stage for multi-character Authlib accounts instead of forcing identical four-step wording. Show real character names/avatars where available and put UUIDs in details. Preserve transient preparation, final confirmation and secure persistence; verify each provider's back/cancel/finish paths.
- [ ] **A04 — Keep the Authlib trust destination visible.** Present provider identity, actual endpoint and HTTP(S) context near credential entry. Unify Identify/Recognize wording and distinguish recognized, existing and unsaved providers. Keep drag, paste and manual entry, including an honest Wayland fallback. Give confirmable HTTP risk a consistent treatment distinct from operational failure, while preserving explicit acknowledgement and password/token boundaries.
- [ ] **T01 — Explain effective settings and their scope.** Make new-game defaults, this game's settings and Separated Profile overrides understandable through effective values and their sources, not only inheritance prose. Keep existing games unchanged by new defaults. Consolidate the memory input, step controls and repeated value into a compact control without losing the 1–32 GB policy, validation or IME protections. Verify save/cancel and new-versus-existing behavior through native flows.
- **T02 — Superseded by the 2026-10-24 automatic-storage decision.** Storage is selected from the portable/installed launch shape, and Settings → Storage reports effective paths read-only. Migration, relocation, cleanup and new storage-choice UI are not in scope; see [the implemented behavior](STATUS.md#verification-notes).
- [ ] **T03 — Describe connection tests within their actual scope.** Keep results beside the current proxy draft and state that testing does not save it. Describe the endpoint tested without implying every CDN/loader service is healthy. Keep retry/concurrency/speed limits readable and move low-level transport qualifications into secondary detail. Verify draft edits invalidate stale results and a later Save persists the intended configuration.

Exit criterion: users can identify the service receiving credentials, understand what Finish saves, distinguish settings scopes, and understand connection-test results.

### 5. Converge visual language, motion and platform behavior

- [ ] **C01 — Review the shared Toast and Drawer increment on native desktops.** The implementation now reuses Base ToastManager/ToastStack and Base Sheet with product presentation, gestures and retained exit. Toast timing uses Sonner's 400 ms CSS ease and 200 ms swipe-out instead of the original short entrance and stack springs. Drawer entrance now has the prototype's separate panel/backdrop Bézier curves and 2 px closed offset; [matched foreground frame measurements](drawer-motion-comparison.md) support curve alignment while preserving startup-time differences. A four-platform motion check (2026-10-24) records the drawer entrance on Windows AMD64/ARM64 and Linux AMD64/ARM64 and the Home/frame and bounded pane paths, with rapid reversal, reduced-motion hard cuts and physical compositor video; The initial report did not cover Toast timing. The [motion repair follow-up](motion-platform-fixes.md) adds deterministic Toast traces, fixes exit lifecycle coordination and records successful ordinary/reduced Toast analyses on all five platforms. The Windows ARM64 motion behavior was manually observed by the user on 2026-10-24 because the automated replay could not detect it; that scoped observation is not product acceptance, **no platform has passed acceptance**, and the documented rapid-frame sampling gap remains separate. See [the initial observations](motion-platform-verification.md). Continue desktop comparison, including interrupted swipe/drag, expansion/collapse, focus return, short-window content, light/dark appearance and system reduced motion on the supported desktop backends. Keep Home's composition and action rails intact. Follow [implementation and remaining To-Do](toast-drawer-implementation.md); task-specific recovery feedback, nested drawers/snap points and native blur remain separate decisions. Automated checks do not set Accepted.

- [ ] **S04 — Standardize visual hierarchy across complete tasks.** Define consistent page/section headings, field labels, values and secondary explanations, building on the shared font, palette, sidebar and footer tokens. Improve differentiation between selected, hovered and focused controls; compare a less dominant input focus treatment without losing feedback. Verify light/dark and both primary desktop platforms; do not misclassify OS font rasterization as a broken font implementation.

  Shared viewport focus correction (2026-10-23): remove the drop-shadow focus style that filled transparent Home/detail/scroll regions gray after a blank-area click. The common scroll adapter now draws a 2 px inside outline for keyboard focus, with a transparent center and no layout change; pointer focus has no extra fill. Continue reviewing actual pointer/keyboard behavior in both themes and on supported desktop backends, including scroll containers inside dialogs and drawers. This fixes the shared cause without closing S04 or setting Accepted.
- [ ] **M01 — Review actual transition behavior, not matching timing constants.** Review continuity, scope, interruption and Home/management geometry together. Follow the user's navigation rules: management-to-management switches crossfade the sidebar and content horizontally with a small start delay; sidebar selections within a page animate only the right content. Prefer short, bounded travel to reduce motion discomfort. Preserve reduced-motion behavior and keep architecture design in Milestone IV.

  Home/frame increment (2026-10-24): the user authorized common Home/management height, Home-width/sidebar equality and staggered expansion. Preferred visible sizes are 360×720 / 1152×720 with a fixed 360 px desktop sidebar and shared 56 px title area. Home and sidebar transition first; the full transition takes 380 ms after the user requested a faster sequence, native width starts at 130 ms, and detail starts at 200 ms (170 ms after sidebar). Retained outgoing visuals, reverse/interrupt handling and immediate reduced motion are implemented. The local gate passed 566 tests; 371 foreground macOS replay paint samples confirmed unchanged origin/height and ordered pane/width starts. [Implementation and evidence](home-management-frame.md). Windows AMD64, Windows ARM64, Linux AMD64 and Linux ARM64 physical origin/height, rapid-return and reduced-motion checks are recorded in [motion-platform-verification.md](motion-platform-verification.md) (Windows ARM64 display-clamped to 1114; Linux raw traces use documented platform-shaped analysis). To-Do: obtain user proportion/motion review and review long content/scaling/near-edge fallback. Keep M01/M02 and Accepted open.

  Management navigation follow-up: horizontal travel is capped at 12 px for the sidebar and 20 px for the right content after the user requested a slightly longer content slide. Sidebar/content use 200 ms tracks with a 40 ms start gap; child content uses 180 ms while the sidebar stays still. Outgoing snapshots crossfade, timing starts at the first incoming paint, and queued Tab traversal follows a clean live focus tree without blocking new text input. The local gate passed 573 tests; 246 foreground macOS pane paints verified the 12/20 px limits, observed 37–43 ms gap, stable geometry and child-page scope. The compact Brand/menu alignment (2 px name/version gap and a `pilot M2` badge), 16 px title-divider end gaps and left-aligned Home primary action were inspected in the native Mac app. To-Do: obtain user motion review and repeat native scope, keyboard/IME, reduced-motion and heavy-first-layout checks on Windows/Linux. Keep M01 and Accepted open.
  User review follow-up (2026-10-24): the user manually observed the Windows ARM64 motion behavior because the automated replay could not detect it; this is not product acceptance. **No platform has passed acceptance**; broader M01/M02 and scenario-by-scenario review remain Pending. The automated Windows ARM64 100 ms reversal replay still lacks an intermediate paint; the manual look does not rewrite that measurement. See [the scoped manual observation and final native results](motion-platform-fixes.md).

- [ ] **M02 — Verify content budgets in fixed windows.** Test actual Settings/Accounts at 1280×720 on macOS, plus Home, low-position windows, scaling differences and long content on the other platforms. Keep primary actions stable and content scrolling bounded; adapt padding, secondary text and column/tile layouts to available height. Check the whole system frame as well as client bounds: the current fit helper estimates space from display bounds and retains a 540px minimum, not an exact OS work-area guarantee.
- [ ] **M03 — Complete native interaction verification.** Exercise Tab/Shift-Tab order, top-layer-only Escape, return focus, search/list scroll restoration, visible/focused validation errors, Chinese IME, rapid forward/back navigation and every motion scope under system/app reduced-motion settings. Retain the pending macOS system Reduce Motion and transition-frame checks. Separate genuine keyboard/mouse results from synthetic-input limitations; static scenario captures do not satisfy this item.
- [ ] **M04 — Remove macOS traffic lights and integrate custom chrome on Windows/Linux.** The macOS result must contain no native traffic lights and no reserved gap for them; retain the prototype's restrained top area and provide working close/minimize/drag behavior through unmodified published GPUI APIs. The user authorized the titlebar-removal/custom-drag production increment on 2026-10-23; this does not authorize the rest of the product backlog or a broad redesign. Account for Windows hidden-titlebar behavior and Linux client-side decorations, including X11 compositor fallback and Wayland decoration negotiation. Record unsupported configurations without presenting the old system-titlebar choice as a product prohibition or claiming universal support. Verify fixed sizing, button/drag hit testing, overlay interaction, minimize/restore, independent game survival and fitted window bounds on actual supported platforms. Strict Linux WM size enforcement remains a separate pending boundary and does not block this authorized first increment.

  Production increment (2026-10-23): the first implementation removes the native titlebar/traffic lights and adds separate custom drag, Minimize and Close controls to the launcher and crash help. Formatting, all-target/all-feature checks, strict Clippy and all 517 workspace tests passed. macOS and XFCE X11 production core checks have evidence; test resources were cleaned up. Earlier macOS interaction receipts and a later binary/argv provenance launch are separate runs, and Linux modal input/visual verification remains incomplete. The requested first titlebar/drag increment is complete for the tested macOS, Windows AMD64 and XFCE X11 environments; broader M04 verification remains open. Windows AMD64 native build and core titlebar/drag/minimize/restore/close checks passed. Exact PID/argv/binary hash, zero top inset and +80/+40 movement are recorded. Its screenshots have an unrelated NVIDIA popup over the lower-right body and do not constitute clean full-Home visual acceptance. Finish the platform-specific native checks, content-bound fitting, modal interaction and independent-game lifecycle acceptance before closing M04. Details: [window-chrome-implementation.md](window-chrome-implementation.md).

  Remaining M04 To-Do (English, recorded after the first increment):

  - [ ] Verify the production app on Linux ARM64 with both native Wayland and Xwayland, and on Windows ARM64. Preserve exact source/binary/PID/argv provenance; earlier standalone probes do not close these production checks.
  - [ ] Preserve usable content dimensions across client decorations, including Linux's 20 px shadow insets. Check Home and actual management pages on short displays and at different scaling settings before changing the restrained Home composition.
  - [ ] Verify and enforce fixed sizing on supported Linux WM paths: edge dragging, titlebar double-click, maximize/tiling shortcuts and window menus. Use published APIs; document unsupported combinations without claiming universal enforcement.
  - [ ] Verify modal header/button hit testing, covered background actions, top-layer-only Escape and focus restoration in the production Windows/Linux app. Keep anchored-menu behavior distinct from Dialog/Sheet scrims and account for synthetic-input limitations.
  - [ ] Verify closing Block while a supervised game runs, busy-state window controls, and crash-help Return to instance without accidentally quitting the newly opened window.
  - [ ] Repeat macOS core interactions in one run with recorded executable hash, actual argv, PID and window ID. Keep the existing interaction run and later provenance/Home-capture runs separate until then.
  - [ ] Confirm real Windows header double-click recognition and fixed geometry; the current two-click helper sequence alone does not establish recognition.
  - [ ] Capture unobstructed Windows light/dark Home and management views without the NVIDIA popup, then request user visual acceptance. Keep M04 and Accepted open until their remaining gates are satisfied.

  Native feasibility update (2026-10-23): isolated probes confirmed hidden system titlebars with working core drag/minimize/restore/close/dialog interaction on Windows AMD64, XFCE X11/Linux AMD64, KDE Wayland/Linux ARM64 and, in the GPT-6 Luna follow-up, KDE Xwayland/Linux ARM64. Correct Xwayland hit targets for the measured CSD insets; uinput moved the window +48/+32 while an XTest move request left it stationary, so do not treat an inert automation path as a product defect. A minimal header preserved size in the initial tested edge-drag/double-click paths; the stock Linux TitleBar exposed unwanted maximize/zoom behavior. CSD content bounds differ by environment, and strict fixed sizing remains pending: KWin advertises resize capability and the GPUI X11 backend does not advertise fixed WM size hints for `is_resizable: false`. Identify a compatible constraint mechanism or prove the supported user-facing WM paths before claiming enforcement. Read [window-chrome-feasibility.md](window-chrome-feasibility.md) and [xwayland-compatibility-investigation.md](xwayland-compatibility-investigation.md) before integration. Production integration is tracked separately from this probe evidence; no game-session or visual acceptance is claimed.
- [ ] **T04 — Refine About and define release traceability separately.** Lead with product identity, Pilot/unstable channel, version and help; make output/build diagnostics secondary and copyable. Preserve truthful missing commit/fingerprint information in local builds. Define required source metadata for v0 release artifacts without treating this assessment or a wording change as release readiness.

Exit criterion: full tasks remain readable in both themes and fitted windows, real skins are clear, motion is coherent and interruptible, and actual input/platform checks have explicit evidence. Submit grouped review to the user; leave Accepted pending until reviewed.

## Decisions (user, 2026-10-21)

1. The main agent (Codex until v7, DeepSeek from v8) may commit and push directly to `main` ("bulldozer" mode). No PRs. No force-push and no history rewriting.
2. Delete the old ledgers and evidence before the first baseline commit. Do not archive them or let them enter Git history. Do not rewrite existing history.
3. No accessibility work for the foreseeable future.
4. Windows are fixed-size. Users cannot resize them.
5. Delete all GPUI patches and the `vendor/` copies. Use the published crates unmodified.
6. ~~Dialogs become real native windows rendered by GPUI.~~ Superseded by 19.
7. The combined Pilot completion definition and architecture-at-v0 rule are superseded by the 2026-10-23 milestone split above.
8. The full backend is in scope, using official sources only. Mirrors such as BMCLAPI are not supported for now.
9. The user owns a genuine Minecraft account. User-assisted live sign-in waits until the morning of 2026-10-22, Asia/Taipei, when the user is available; use Offline accounts and local fixtures meanwhile.
10. Project-authored docs, code comments, commit messages and UI strings committed from this work are in English. Preserve original third-party source and license text.
11. Legacy ARM64 game support is best effort: investigate and try viable upstream runtime/native-library combinations, record actual outcomes and explain proven incompatibilities. No blanket promise of old-version support and no silent compatibility bypasses.
12. OptiFine uses an external download from optifine.net followed by automatic validation and installation of the user-selected JAR. No bundling, redistribution or manual file-placement requirement.
13. Finish P0/P1/P2 foundations before expanding page/backend work. Prepare native light/dark screenshots and the comparison board for user visual acceptance on 2026-10-22; immediate per-page taste approval is not a prerequisite for continuing independent work.

## Decisions (user, 2026-10-22)

14. Quick Play falls back to the legacy `--server`/`--port` arguments for versions without `--quickPlayMultiplayer`. Disable it with a reason only where neither form is supported.
15. Legacy ARM64 support for LWJGL 3-era versions is built into the product: verified official LWJGL ARM64 artifacts and an official ARM64 Java 8 runtime, substituted explicitly. LWJGL 2-era versions stay disabled on ARM64 with the reason.
16. Authlib quick-link drag and drop is mandatory, as in the prototype. Published GPUI only supports file drops, so one dedicated crate may implement an owned native drop target with scoped unsafe code. GPUI itself is never patched, vendored or swizzled.
17. The main agent may delegate bounded tasks, including the prototype screenshots, to subagents running cheaper models or lower reasoning effort. Verification verdicts stay with the main agent.
18. A feature counts as verified only when exercised through the native app. API-driver smokes prove the backend only.
19. Retract the separate-native-window scheme for dialogs and drawers. Rebuild them as in-window overlay components (prototype-aligned dimmed scrim, blocked background interaction, Escape close, focus contained and restored on close) on the gpui-kit/gpui-component Dialog and Sheet primitives; keep the project's own content components and palette. Windows remain fixed-size. Use the component library's animation/overlay machinery instead of hand-rolled equivalents.
20. Use gpui-kit/gpui-component components wherever they meet the motion and presentation requirements, instead of building our own.
21. The CI matrix includes Linux ARM64 (`ubuntu-24.04-arm`).
22. Block supports running on Windows ARM64. The test host is a Windows-on-ARM VM on the Mac; the user installs the Rust platform on it. Launching Minecraft natively on Windows ARM64 is best effort, like decision 11: record real outcomes, explain limitations, no silent bypass.
23. Review order: finish the overlay refactor and recapture first, then send one grouped visual review. Accepted is set only from the user's review.
24. Windows AMD64 and Linux AMD64 share one physical machine. Never run heavy tests or builds on both at once; agents coordinate host use.
25. Add account from Home navigates automatically to the Accounts management page's Add account page, as the prototype's `/accounts/new` does. It is not an overlay, and no separate page or component is built for it.

## Operations (user, 2026-10-22)

- The Windows AMD64 workspace lives on D: (`D:\block-src`, `D:\block-target`). Cleaning temporary Codex/pilot folders and destructively cleaning the Linux VMs to free space were approved and done.
- Agents may install software on the test hosts (capture tools, Java, sccache, Python, Git and similar) without further approval.
- Multiple agents may collaborate through Git on dedicated branches. No force-push; main history is never rewritten.
- Agents may use the hosts' overlay addresses for machine-to-machine services; temporary services stop after use.
- Source access authorization (user, 2026-10-24): all test hosts may retrieve the current project source as needed for validation, including uncommitted fixes. Record the commit, relevant patch/snapshot and executable used; omit `.env`, credentials, Git metadata and player data from transferred snapshots. Routine runs do not require source fingerprints. This authorization is not a verification or acceptance result.
- Supply required environment values through the host's authorized environment or secret mechanism, not literal command text, logs or transferred files. The Microsoft client ID is public; account credentials remain host-local.
- The number of agents may grow as needed.
- WireGuard overlay: Mac hub with `10.77.0.0/24` routes only, no full tunnel. It carries SSH, Git, VNC, the Authlib fixture and Minecraft servers.
- Default service placement: Git and the Authlib fixture on the Mac or Linux ARM64; Minecraft servers on Linux AMD64; VNC on each host. Temporary task services may use another suitable test host; stop them after use.

## Test hosts (addresses in `.env`)

The rebuilt Linux ARM64 VM was recorded on 2026-11-17. SSH access to the
current Windows ARM64 host was verified on 2026-11-27. Use the `.env` entries
below; the retired VMs' addresses and service arrangements are historical.
Retirement does not record deletion of any VM or its data.

| Current host | Observed environment |
| --- | --- |
| Linux ARM64 `LINUX_ARM64_SSH` | Debian 13, KDE Wayland with Xwayland, 4 CPUs, 3.8 GiB RAM, 228 GiB available disk. SSH, Git, Python, Spectacle, Noto CJK fonts and Secret Service packages are installed. Vulkan enumerates llvmpipe software rendering; native Block execution and credential-backend availability have not been tested. |
| Windows ARM64 `WINDOWS_ARM64_SSH` | `passed` (2026-11-27): non-interactive SSH ran Windows PowerShell 5.1 and returned exit code 0. CIM reported Windows 11 Pro (build 26100), ARM64 processor (architecture code 12), 4 logical processors, 8 GiB visible RAM and 33.5 GiB free on C: at probe time. The PowerShell process reported `ARM64`. |

After setup on Windows ARM64, a fresh SSH session ran Git 2.56.1.windows.1,
Rust/Cargo 1.100.0 and `just` 1.59.0. A native Rust smoke program compiled,
linked and printed `arch=aarch64`. Git source distribution now uses the
[D: bare repository and checkout](test-platforms.md#internal-git-source-distribution).
For `just check` over SSH, prepend Git for Windows' `bin` directory to the
session PATH so `just` can find `sh`. Java was not found on the SSH PATH;
desktop launch, Minecraft and x64 translation were not tested by these probes.

First Windows ARM64 `just check` at `31ec17b848`: `fmt-check` passed;
`check-code` exited 101 while building `ring 0.17.14` because `clang` was not
found. Clippy and tests did not run. Log: `D:/block-check-31ec17b848.log`.

On the same revision, Visual Studio's ARM64 Clang 22.1.3 resolved the `ring`
build failure. Formatting, `check-code` and Clippy passed. The default-parallel
test build ran out of memory during compilation/linking; rerunning the full
`just test` with `CARGO_BUILD_JOBS=1` exited 0 without changing the code or
page file. These are results from two runs, not a single successful default
`just check`. Logs: `D:/block-check-31ec17b848-clang-db1f12.log` and
`D:/block-test-arm64-j1-557a7334.log`.

The rebuilt Linux ARM64 VM has no Rust toolchain, `just`, project checkout or Java command.
Install stable Rust with `rustfmt` and `clippy`, `just`, and the Linux desktop
development packages listed in the [CI workflow](../.github/workflows/check.yml)
before building. `pkg-config` is also missing; `xdotool` and `libsecret-tools`
are useful for interaction and credential-backend checks. Existing screenshot
and graphics tools have only been inventoried, not verified in native Block use.

### Retired host inventory

| Host | Notes |
| --- | --- |
| WireGuard overlay | Mac hub `10.77.0.1/24` on UDP 51820 at the fixed Mac LAN address; peers `10.77.0.11` (Windows AMD64), `10.77.0.12` (Windows ARM64), `10.77.0.21` (Linux ARM64), `10.77.0.22` (Linux AMD64). Configs/keys outside the repo under `~/block-wireguard`. The Mac must forward between peers (`net.inet.ip.forwarding=1`) |
| Linux ARM64 `LINUX_ARM64_VM_SSH` | Debian 13, KDE Wayland + Xwayland, `10.77.0.21`. Prepend `~/.cargo/bin` to `PATH`. Run GUI apps on Xwayland `:1` with the session Xauthority; capture with Spectacle (scrot returns black), drive with `xdotool` |
| Windows AMD64 `WINDOWS_AMD64_SSH` | Windows 10, `10.77.0.11`, PowerShell, output in GBK (use UTF-8 scripts or `-EncodedCommand`). The SSH session has no desktop, so start GUI apps with `schtasks /create /it`. Work in `D:\block-src` / `D:\block-target`; C: is small. Python, Git Bash and sccache are installed. Subagent `scp` uploads may be refused; pipe base64 over SSH stdin instead. Capture with `scripts/snap-native-windows` |
| Windows ARM64 `WINDOWS_ARM64_SSH` | Windows-on-ARM VM running on the Mac, `10.77.0.12`; same PowerShell/scheduled-task rules. C: only. Python and Git Bash are installed; the Rust platform comes from the user (decision 22) |
| Linux AMD64 `LINUX_AMD64_VM_SSH` | VMware guest on the Windows AMD64 host, `10.77.0.22`. Start it DETACHED (WMI `Win32_Process.Create`, never as the last command of an SSH session) with `vmrun -T ws start "D:\Virtual Machines\Block-Debian-AMD64\block-debian-amd64.vmx" nogui`. Also reachable with `ssh -o ProxyJump="$WINDOWS_AMD64_SSH"`. Its login keyring relocks after a reboot. Shares the physical machine with Windows AMD64 (decision 24) |

Prefer an existing checkout when available. Task-owned worktrees or snapshots are allowed when isolation is useful; follow [test-platform guidelines](test-platforms.md) for workspace permissions, data safety, evidence reuse and verification scope. Never copy `target/` or player data between hosts.

## Existing Pilot work checklist

P0–P5 below are historical work-package names, not the new milestone numbers. Built and native functional evidence feed Milestone II; visual and interaction acceptance feeds Milestone III.

- [x] **P0 Baseline:**
  - Snapshot-commit the prototype.
  - Move still-valid product decisions into an English `docs/STATUS.md`.
  - Delete the old ledgers and evidence before staging any Block baseline commit; keep them out of Git history.
  - Commit the retained working tree to `main`, push, and check CI.
- [x] **P1 Platform simplification:**
  - Use unpatched GPUI and drop `vendor/`.
  - Make windows fixed-size; on macOS use the native traffic lights (historical implementation; the 2026-10-23 product decision now requires their removal).
  - Turn dialogs and drawers into separate GPUI windows (superseded by decision 19).
  - Delete the overlay, inert, paint-scale and accessibility code.
- [x] **P2 Comparison tool:** a `--scenario` debug flag, a native screenshot script and a side-by-side board.
- [x] **P3 Inventory:** list every prototype page, state and feature in `STATUS.md` as the completion checklist.
- [x] **P4 Pages.** Each page ships with its full real backend (native evidence per STATUS; user acceptance remains user-only):
  - [x] Home, including real account avatars (Authlib fixture native; Microsoft live skin on all five platforms)
  - [x] Accounts and sign-in, including provider icons and quick-link drag and drop (Windows/macOS/Linux native)
  - [x] Games and Game Wizard, including legacy Quick Play and productized legacy ARM64
  - [x] Settings (including memory 1–32 GB, SOCKS5/proxy, storage relocation)
  - [x] About and Welcome: atomic first-run account and game commit (native on Windows, 1ac4564); acceptance pending
  - [x] Cross-page work: motion, reduced motion, short displays, IME, keyboard and the inventory items
- [x] **v8 In-window overlays (decisions 19, 20):** Sheets, Dialogs and full-window Auth/About views on gpui-component. Separate surface windows deleted; Windows + macOS native checks and both scenario boards recaptured; visual review with the user pending.
- [x] **v8 Windows ARM64 (decision 22):** native arm64 build on the VM, hosted/manual CI job with artifact, manifest ARM64 natives and runtimes, native Welcome → install/offline/restart; game launch best effort recorded (reaches Java 21 + LWJGL 3.3.3 natives, blocked by the VM guest lacking an OpenGL ICD).
- [x] **v6 STATUS.md restructure:** Built / Native E2E / Accepted columns, a smoke matrix and a legacy ARM64 table instead of the ledger.
- [x] **v6 Native end-to-end flows:**
  - Windows AMD64: Q6/Q10/Q5 flows (Welcome/loaders/Settings/separated/crash/retry/older reps/Quick Play joins); macOS limited to the v8-required Mac-only checks (overlay, CJK IME, D3 drag, Q3 bounded attempt).
  - Each remote host: Linux ARM64 and Linux AMD64 Welcome → Play → menu → Stop; Windows ARM64 native launcher UI/install/offline/restart.
- [ ] **P5 Verification across Milestones II and III:**
  - [x] Required recent install/launch smoke on all four hosts (API driver), plus legacy Forge on Windows.
  - [x] Older representatives per loader and the legacy ARM64 table.
  - [x] Milestone II: complete screenshot evidence set prepared (`target/parity-shots/m2-artifacts.html`: matrices, mapping, references/explained gaps, E2E index, per-page real-data captures).
  - [ ] Milestone III: complete the comparison board and user visual/interaction acceptance using that set.
  - [x] Milestone II: app access revoked, then live-account re-sign-in and real avatars verified on all five platforms; macOS, Windows AMD64 and Linux ARM64 passed game-menu/relaunch checks. Linux AMD64 live-account game launch was skipped for time; Windows ARM64 rendering is environment-blocked by the missing OpenGL ICD.
  - [x] CI green at completion: four platforms + manual windows-arm64 workflow green (one Linux ARM64 help-claim flake bounded at 0/70).

Report Milestone II usability, Milestone III interaction acceptance, Milestone IV architecture design and v0 release readiness separately. Recorded skips and platform limits remain explicit; Milestone III acceptance is not a Milestone II gate.

## Needs the user

- [x] Grant macOS Screen Recording permission to the terminal running Codex.
- [x] Provide the official OptiFine 1.21.1 JAR.
- [x] Enable "Allow public client flows" on the Azure app registration. Device Code sign-in requires it.
- [x] Sign in with the genuine Microsoft account (macOS PKCE/Device Code, Windows, both Linux hosts done).
- [x] Revoke Block's app access in the Microsoft account (a refresh token was printed once in a diagnostic transcript), then re-sign in for the final live-account check (done on all five platforms; re-revoking the new test grant is optional).
- [x] Install the Rust platform on the Windows ARM64 VM (native build + tests run there).
- [x] Linux AMD64 keyring was unlocked for the live check; it relocks after a reboot and only needs attention again for future saved-account runs.
- [ ] Milestone III (Codex): review native screenshots and behavior page by page after reference/mapping gaps are resolved or explained.
- [x] Download an official OptiFine JAR for one older Minecraft version for the older-representative smoke.
- [ ] Optional: provide an Authlib provider account for live-provider verification.
- [x] Quick-link drags were verified with real browser drags on Windows, macOS and Linux X11.

## Pilot Milestone IV: architecture design inputs

- Evaluate per-page entities, engine polling versus async events, and boundaries in `lib.rs` and `game_wizard.rs`.
- Evaluate lint tidy-up and dead abstractions as part of the design; the milestone split does not itself authorize a broad rewrite.

## v0: first public unstable release

- Validate the agreed novice path: account sign-in → Quick start → stable-release Vanilla with reuse-first automatic Java → Play, plus understandable recovery and one-click diagnostic export. Keep Home restrained. These are requirements pending assessment/implementation/native acceptance, not new completion claims.
- Prepare release packaging, signing and distribution, and define the public compatibility/known-issues statement. Pilot packaging exists as a check-gated GitHub Actions workflow producing unsigned per-platform artifacts (`dmg`/`zip`/`msi`/`tar.gz`/`deb`/`AppImage`) without publishing; signing, installers acceptance and the public compatibility statement remain open. See [pilot builds](pilot-builds.md).
- Publication requires a separate release action; the stage definition does not publish anything.
- Modpack import (local file first), end-to-end OptiFine acquisition, accessibility and mirror download sources (BMCLAPI) remain deferred without a scheduled milestone. Existing official user-supplied OptiFine JAR support remains within its recorded compatibility limits.
