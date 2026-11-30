---
slug: external-drop-window-routing
status: cancelled
phase: archived_by_owner
intent: clear
review_required: true
plan_path: .omo/archive/external-drop-window-routing.md
plan_sha256: 16d0a8c2eb21defbbf257e568bf535d81e175266bf32f34e7359737df8e88f49
review_round_id: 41d879cb-3d45-4646-81e7-4f7fd0dbaaea
review_round_limit: null
round_status: approved
pending-action: none; execution explicitly cancelled, not a selectable plan
review:
  plan_reviewer:
    status: approved
    workspace_root: /Users/zeithrold/Documents/Develop/Native/Block
    runtime_home: null
    target: .omo/plans/external-drop-window-routing.md
    round_id: 41d879cb-3d45-4646-81e7-4f7fd0dbaaea
    plan_sha256: 16d0a8c2eb21defbbf257e568bf535d81e175266bf32f34e7359737df8e88f49
    launch_id: 82329a30-b6fd-4f14-bdf4-0deb0a4b38f2
    session: st_01a1f2ad
    result: OKAY; Windows AMD64 and ARM64 CI required, Windows desktop acceptance deferred; genuine X11 remains an execution prerequisite. Final file digest and reviewer receipt matched.
approach: Unify native inbound text/URI reception in GPUI-owned windows across Linux X11/XWayland and native Wayland, Windows and macOS; page-owned live hit-tested regions; Authlib migration; preserve legacy real-file behavior; maintain exact-version 0.3.9 core and three native-backend patches without selector patch or dependency upgrade.
scope_amendment: Windows desktop unavailable; defer N4 without blocking implementation or delivery. Both Windows CI architectures and focused backend tests required. Earlier desktop gates/receipts below are historical.
---

# Draft: external-drop-window-routing

## Affected user and ideal state
Affected users: launcher users dragging an Authlib quick link from a browser; users interacting with overlapping launcher windows; maintainers adding an external-drop consumer.

| ID | Ideal property | Reason |
| --- | --- | --- |
| IS-1 | Foreground windows receive ordinary clicks across their visible area even when another Block instance has an open provider drawer. | A drag receiver must not intercept unrelated desktop input. |
| IS-2 | Browser Authlib quick links work in native Wayland as well as X11/XWayland, Windows and macOS. | A Linux display-backend choice should not remove the requested workflow. |
| IS-3 | Only a visible, eligible region receives an accepted payload, exactly once; movement, scale changes, cancellation and teardown cannot route to an obsolete page. | Bounds and lifecycle belong to the rendered UI and its window. |
| IS-4 | Existing path drops and Authlib parsing, discovery, duplicate checks and consent retain their observable behavior. | Infrastructure changes must not change product or trust boundaries. |
| IS-5 | A maintainer declares accepted data and region behavior without creating native drop windows or parallel event loops. | Native reception has one owner per application window. |

| ID | Current gap | Reason |
| --- | --- | --- |
| GAP-1 | Independent Linux ARGB root-child receiver can cover another instance. | Native target owns desktop input separately from the product window. |
| GAP-2 | RawWindowHandle::Wayland maps to no target and an unsupported error. | Current block-drop only implements Linux XDND. |
| GAP-3 | DropTarget API is raw handle + geometry + string channel tied to Authlib. | Page and platform transport are coupled. |
| GAP-4 | GPUI FileDropEvent only carries ExternalPaths, whereas browser quick links require external text/URI ingress. | Shared and platform event contracts need a coherent extension. |
| GAP-5 | Current tests do not prove new native text routing, multiwindow ownership or Wayland protocol completion. | Unit and synthetic fixtures alone cannot establish desktop drag delivery. |
<!-- Who this output touches (a customer, another programmer, a program or agent consuming it - often more than one) and how each uses it today and will use it after. -->
<!-- IS-n | property of the ideal state: nothing snags, feels odd, regresses, or degrades for them | reason -->
<!-- GAP-n | difference between IS-n and today | reason | closed by todo(s) -->

## Components (topology ledger)
| ID | Outcome | Status | Evidence |
| --- | --- | --- | --- |
| C1 | Shared typed payload and window event lifecycle | active | vendor/gpui-pre/src/interactive.rs; vendor/gpui-pre/src/window.rs |
| C2 | Native backends deliver data through their existing window owners | active | registry gpui-pre-linux, gpui-pre-windows, gpui-pre-macos and gpui-pre-platform 0.3.9 |
| C3 | Page declares receiver region; Authlib uses existing business flow | active | crates/block-ui/src/lib.rs:1798-1948; accounts/authentication.rs:931-958 |
| C4 | Native multiwindow and source-application acceptance plus regression tests | active | docs/test-platforms.md; docs/gui-acceptance.md:192-198; justfile |
<!-- Lock the SHAPE before depth. One row per top-level component that can succeed or fail independently. -->
<!-- id | outcome (one line) | status: active|deferred | evidence path -->

## Open assumptions (announced defaults)
| Assumption | Default | Rationale | Reversible |
| --- | --- | --- | --- |
| Internal stack | Keep GPUI 0.3.9 and Rust; maintain source patches rather than upgrade or edit Cargo cache. | Existing maintained patch and pinned dependency contract. | Source extension reversible; external dependency patch breadth needs approval. |
| Test strategy | Regression-first for routing/decoding/lifecycle; tests alongside implementation; real native QA mandatory. | Root-cause changes require behavioral evidence. | Yes |
| Budget | No paid services or new infrastructure. | Existing local/test-host setup. | Yes |
| Scale | Desktop window/visible-region routing only, not an operating-system drag framework. | Existing launcher audience and consumers. | Yes |
| Audience | Existing supported desktop users; no new compliance/distribution target. | No requested audience change. | Yes |
| Planning safety | No implementation, build, desktop operation, source transfer, commits or push in this planning session. | Cancelled Linux work remains stopped; new request authorizes planning only. | N/A |
<!-- Record any default you adopt instead of asking, so the user can veto it at the gate. -->
<!-- assumption | adopted default | rationale | reversible? -->

## Findings (cited - path:lines)
- crates/block-drop/src/lib.rs:18-45,48-84,132-165: current API and Authlib text extraction.
- crates/block-ui/src/lib.rs:1815-1844: X11 handles accepted; native Wayland rejected.
- vendor/gpui-pre/src/interactive.rs:692-759 and src/window.rs:5656-5706: path-only platform file-drop bridge.
- Cargo.toml:25: native backend comes through gpui-pre-platform =0.3.9, outside current gpui-pre vendor snapshot.
- vendor/gpui-pre/PATCHES.md: only gpui-pre core package is currently maintained in-tree; registry-cache modification is prohibited.
- docs/test-platforms.md: native evidence is backend/host specific; missing tools/hosts remain blocked, never inferred passes.
- justfile: full gate is just check; all Cargo build/test/check commands retain --locked.
- Architect advisory launch failed before spawning because no provider in its configured chain is connected. Parent owns architecture analysis; explore/detail/research lanes remain read-only.
- Independent parent read of the cached gpui-pre-linux-0.3.9/src/linux/wayland/client.rs:2884-3030 confirms GPUI already owns wl_data_device events, requests text/uri-list, converts entries only with Url::to_file_path, and explicitly rejects empty path lists to prevent text drops. The required capability is extending existing ingress and ownership, not creating a separate Wayland connection.
- Independent parent read of crates/block-drop/src/linux.rs:247-372 confirms actual target creation is an override-redirect root-child ARGB InputOutput window with StackMode::ABOVE. The module header's InputOnly/child-of-app description is stale and must not drive the plan.
- Cached gpui-pre-platform-0.3.9/Cargo.toml selects gpui-pre-linux, gpui-pre-windows and gpui-pre-macos at =0.3.9; all three native packages exist in the local source cache. Context7 docs were consulted but describe latest APIs; pinned source is authoritative for planning.
- Existing host inventory documents Linux ARM64 KDE Wayland with XWayland, but no planning task contacted a host. Current automation readiness and actual backend/artifact identity must be verified by the executor before acceptance.

## Decisions (with rationale)
- Intent CLEAR; architecture-scale; review_required true by default. Stance: one-by-one, switchable by the user.
- Native Wayland belongs to this planning outcome because the immediately preceding discussion identified it as a separate gap.
- Proposed topology for owner approval: C1 shared inbound event/commit contract; C2 four display paths (Linux native Wayland and XDND, Windows, macOS); C3 live page-region/Authlib migration; C4 real native regression evidence and existing-file compatibility.
- Keep inbound text separate from the existing FileDropEvent translation. Parent independently verified vendor/gpui-pre/src/window.rs:5656-5705 activates the app and synthesizes a mouse-up for file submit; text/rejection must not borrow those side effects.
- Parent independently verified accounts/authentication.rs:666-792: identification reuses ProviderAddress::parse, fills a suggested name only when empty, clears HTTP consent; saving/discovery is a separate explicit action.
- Proposed owner dependency decision: add maintained source patches for gpui-pre-linux, gpui-pre-windows and gpui-pre-macos 0.3.9 from verified locked archives. gpui-pre-platform remains the registry selector. No pin upgrades or cache edits.
- Detail-design advisory completed: proposed offer/window identity, last-frame hit-testing, release ticket bound to draft and edit revision, truthful protocol acceptance, strict bounded payload decoding, and preservation of the legacy file route. These are recommendations to encode and verify in the complete plan, not implemented or natively proven behavior.
- Research is sufficient for the approval brief. Do not explore further unless scope changes or the plan-consultant/reviewer identifies a concrete missing fact.
- Plan-consultant default dispatch failed before spawning because its provider chain was unavailable. The same native agent was successfully dispatched with connected model chatgpt-subscription/gpt-6.2-astra, receipt st_01a1f250; completed read-only with no further owner questions.
- Consultant findings integrated: distinguish callback delivery from committed Copy; preserve separate legacy-file and text side effects; correlate native offers; stable logical region identity across repaint; keep well-formed malformed Authlib-address diagnostics; pre-write eligibility/busy check; real Engine/store/HTTP-counter proof; observable debug-only legacy-file receiver; two-instance cancel-button overlap; distinct native Wayland/native X11/XWayland/Windows/macOS evidence.
- Parent independently checked ProviderAddress::parse and canonical_url in block-auth/src/authlib.rs:611-678: percent errors are diagnostics and URLs gain a trailing slash. The native fixture expected address is https://example.com/api/.
- Parent read docs/next-tasks.md historical decision 16. Approved full-platform/pinned-backend-patch scope replaces its no-vendoring restriction for this change; plan requires an explicit current-guidance update while retaining history.
- Plan includes 9 implementation rows with tests and 4 final-verifier rows across 6 waves, implementation categories deep-low (1,8,9) and deep-high (2-7). No product files were edited, and no builds/tests/native actions were run.
- Structural self-check passed: exact template heading order, 9 column-zero implementation rows and 4 final rows, per-task category/references/acceptance/happy+failure/commit fields, all 5 ideal-state mappings and no unfilled body placeholders. Digest was computed from the same regular-file descriptor after no-follow traversal through workspace/.omo/plans.

## Scope IN
- Plan main-window drop reception, typed page regions, Authlib migration, native Wayland quick-link support, removal of the offending independent drop receiver, platform-specific and existing-file-flow regression proof.
- Plan full main-window migration on Linux X11/XWayland/native Wayland, Windows and macOS; retire old drop surfaces per backend during the eventual cutover.
- Retain block-drop Windows system_reduce_motion ownership even if its native drop adapters become unused.
- Tests: regression-first for contracts and platform protocol state, tests with each implementation task; real browser and file-manager native acceptance separately per affected backend.

## Scope OUT (Must NOT have)
- No current implementation; no restarting cancelled Linux patch or probes.
- No game import workflow redesign, internal reordering/drag-out features, data/schema/authentication changes, dependency-version upgrade, publication or unrequested commit.

## Open questions
- No discoverable blocking unknowns remain. The approval brief explicitly requests full platform scope and maintenance of the three pinned native backend patches; these cross-cutting owner choices are not silently authorized.

## Approval gate
status: approved-for-plan
Proposed approach: full window-level migration on all existing supported OSes, including newly supported native Wayland quick links; maintain pinned backend source patches; preserve file, parsing, trust and explicit-save behavior.
Approval authorizes: writing .omo/plans/external-drop-window-routing.md, mandatory plan-consultant gap analysis, then default-on native plan-reviewer review until approval or bounded non-convergence.
Approval does not authorize: implementation, technical probes, builds, GUI operation, remote changes, commit, push or restarting cancelled Linux work.
Next workflow action: run plan structure and coverage checks, bind complete plan by canonical no-follow file descriptors and SHA-256, initialize review round, dispatch one native plan-reviewer.
Approval response: request_user_input approve_drop_plan returned "Approval: Approve (Recommended)" after user requested the dismissed question be shown again. Full scope, pinned patches and default-on review approved; no implementation approval.

## Review convergence ledger
- Round 1 initialized with complete-plan SHA-256 above. Native plan-reviewer is the only high-accuracy lane.
- Round 1 launch receipt: st_01a1f25b, launch a97f5b1a-c76f-4fed-bc32-f62977eba6fd, round 9c381f7b-9cf3-446b-94d6-6a781122cabf; in flight. Wait only for this task's terminal result.
- Accepted blockers (frozen after round 1): B1, protocol-conflict/IS-2, XdndStatus must answer hover before drop while XdndFinished reports commit; B2, unreachable native QA/IS-2, no current Windows AMD64 desktop or guaranteed true X11 session in active inventory; B3, unreachable QA/IS-4, QA file receiver lacks an originating same-window file drag.
- Round 1 terminal receipt matched st_01a1f25b and the complete live no-follow digest 6c8b0bbb6bc238c886e67be4d8bb4342805f29fd9f712ff202ec9ed96d27f9ba. All three findings are eligible; native reviewer verdict changes_requested. No product changes or probes.
- Proposed closures for round 2: B1 Todo 5 now replies provisional XdndStatus on position/hover and waits for commit only for Finished, with a source-waits-for-status test. B2 execution lead must secure current authorized Windows AMD64 and genuine X11 routes before Todo 1 passes; missing resources block Todo 1/N2/N4 and no retired VM or CI fallback is authorized. B3 debug-only file scene now includes existing FileDragView-style outbound source and separate typed PathBuf restoration count; N5 must perform the native out-and-back gesture.
- Round 2 structure check passed via an observed independent Python process, exit 0, tasks 9/finals 4, digest 0eb5997dcb5401fab36b0c60ca87ed190c1c952544db972d825f550e9dc6a82e. The checker was corrected to detect indentation using spaces/tabs, not newline-matching whitespace; no nested task row was present.
- Round 2 launch receipt: st_01a1f261, round 6abd6732-712d-440c-927f-16b6306da61f, launch 846882cf-75b1-4d47-b71d-2f98649d4f33, SHA-256 0eb5997dcb5401fab36b0c60ca87ed190c1c952544db972d825f550e9dc6a82e. In flight; do not change the reviewed plan or duplicate this reviewer.
- Round 2 completed changes_requested; session st_01a1f261 and no-follow live digest matched. It no longer raised B2/B3 and identified one eligible regression in the B1 fix: B1a, IS-4 compatibility, text Hover rejection must not block a possible text/uri-list legacy file before data can be classified. This is a directly introduced regression/eligible finding, so one fresh round is permitted after the minimal correction.
- Proposed B1a closure: shared contract and Todo 5 now accept provisional legacy-file candidates independently of text callbacks, classify bytes before emitting file events, and explicitly test a status-waiting source delivering a file URI once versus rejecting an HTTPS URI in the same file-only window with zero activation/mouse-up.
- Round 3 structural check passed (observed process exit 0), 9 implementation/4 final rows, complete live no-follow SHA-256 48257b969a099ff89acfefef8a9d51c36e7853538908c53ba70fca5251563e62.
- Round 3 in-flight receipt st_01a1f265, round 5a81399b-4dfd-4a42-a380-1ced6ffc5198, launch f4fa2950-6c1b-44db-8afb-96f840c095e6; wait for this exact reviewer and keep the bound plan unchanged.
- Round 3 changes_requested; exact session st_01a1f265 and live no-follow SHA-256 matched. B1a no longer raised. Eligible findings: B1b, existing compatibility regression/IS-4, preserve TEXT/STRING explicit file URIs independently of narrow product text formats; B4, unreachable trust-boundary proof/IS-4, private block-auth scripted server cannot observe example.test drops. Parent independently verified pinned X11 accepted atoms/conversion and block-auth private random-port server implementation.
- Proposed B1b closure: generic contract/Todo 5 preserve TEXT-only and STRING-only legacy file offers independently of product-text policy, with file-only receiver success and HTTPS rejection cases for each atom. Proposed B4 closure: block-ui-owned live loopback listener, actual-address quick link and request/store observations after drop and nonconsented Save; same-listener consented Save is a required positive control, with explicit shutdown after control completion.
- Round 4 structural check passed, process exit 0, 9 implementation/4 final rows; live no-follow digest 04025595e3091c04832af25b53e33e44cb47dd769e756f8632fadcfa735a85e9.
- Round 4 in-flight receipt st_01a1f26b, round 62a87cec-a003-464e-98d0-79e3a7e07796, launch 06b31630-698c-41b9-a7b0-cd3ff3083285. Await this exact completion; bound plan remains unchanged.
- Round 4 completed changes_requested; receipt st_01a1f26b/live no-follow digest matched. B1b/B4 no longer raised. New eligible blocker B5, concrete compatibility conflict/IS-4: Todo 4's finish prerequisite still referred only to optional text Copy, excluding a successfully dispatched legacy file with no text receiver.
- Proposed B5 closure: generic contract and Todo 4 explicitly separate committed text from successful released legacy-file dispatch, with bytes consumed/Copy negotiated before finish. No text subscriber is needed for file success. Paired no-text-callback backend cases require local-file dispatch+finish once versus HTTPS dispatch/finish zero; original late-file cancellation tests are retained.
- Round 5 structural check passed, process exit 0, 9 implementation/4 final rows; live no-follow digest 94ce3aae1bf80196df819d2bfeb8f85d94c98c4c2f67b5bf86f9194541648842.
- Round 5 in-flight receipt st_01a1f26f, round 7d2448e5-f25c-4b61-a3ce-aab52f04595b, launch 0b57f330-b23d-4aec-8e95-96a1f261168b. Await this exact result with the plan unchanged.
- Round 5 changes_requested; session st_01a1f26f and live no-follow digest matched. B5 no longer raised. Eligible B6, provider/protocol conflict: absent Wayland data device can also remove clipboard offers, so paste cannot be guaranteed. Eligible B7, IS-1 QA gap: wheel and text selection must be tested under the same X11/XWayland overlap as the click interception, not only without overlap. Parent verified the optional data-device creation and clipboard read's required current offer.
- Proposed closures: B6 global fallback contract/Todos 4 and 8 distinguish working clipboard + unsupported drag (prove paste) from missing compatible device/offer (prove manual entry and honest copy only). B7 Todo 3 supplies a debug-only real-overflow/populated-field fixture, and N3 on X11 and XWayland requires overlapping wheel, native text selection and Cancel click, observing B changes and unchanged A at each step.
- Round 6 structural check passed, process exit 0, tasks 9/finals 4; complete no-follow digest 277d6a47e7031774b68f6511095e6ddc9fa79105949f35b740e314945d7ae86b. All accepted new blockers are source-backed protocol/compatibility risks or unreachable ideal-state proof; scope is unchanged.
- Round 6 in-flight receipt st_01a1f277, round cd13dea5-ebf0-41a6-96f4-f39b3115acab, launch af76b509-0dee-4d80-9b0f-3d2768b4ecef. Await this exact reviewer without changing its artifact.
- Round 6 changes_requested; st_01a1f277/live no-follow digest matched. B6 no longer raised. Eligible B7a is an introduced IS-1 fixture-identity gap: provider-add opens management editing, whereas auth-authlib-provider-add opens the authentication Drawer with auth-provider-cancel. Parent independently read providers.rs:205-224 and scenarios.rs:475-483. Minimal fix names the authentication fixture explicitly in both setup and N3 launch.
- Proposed B7a closure: Todo 3 explicitly seeds auth-authlib-provider-add in scenarios.rs:481-483, excludes management provider-add, and N3 explicitly launches both processes with that exact scenario and uses its populated/overflow authentication Drawer.
- Round 7 structural check passed, process exit 0, 9 implementation/4 final rows; complete no-follow digest e9575d00ecf0093bdcfc8202b0b519fb1d1584007a5ec9b2197e6f75a6c46644.
- Round 7 in-flight receipt st_01a1f27a, round 75312060-9433-456a-a10f-e23092427832, launch 4ae4d40a-2d83-4990-8fc9-5f55254060e1. Await this exact result, no edits to bound artifact.
- Round 7 terminal result OKAY, exact session st_01a1f27a, no blocking contradiction. Final live canonical no-follow read/hash matched approved digest e9575d00ecf0093bdcfc8202b0b519fb1d1584007a5ec9b2197e6f75a6c46644 (observed process exit 0). No plan changes followed approval.
- All accepted blockers B1/B1a/B1b, B2, B3, B4, B5, B6, B7/B7a are closed for planning by the unconditional final review. Windows AMD64/genuine X11 availability remains an explicit execution startup prerequisite, not claimed verified.
- Final artifact: .omo/plans/external-drop-window-routing.md, 6 waves, 9 implementation tasks (3 deep-low, 6 deep-high), 4 final verifiers. Planning checks: structural validation and bound native plan-reviewer approval. No builds, Rust tests, GUI/host probes, product edits, commit or push occurred.
- Non-blocking notes: none yet.
- Continue only when a round adds a new eligible blocker or closes an accepted blocker; approval with notes is approval. No fixed round cap.
- Completion requires matching persisted session receipt and live canonical no-follow digest; stale, duplicate or changed-artifact results are inconclusive.
<!-- When exploration is exhausted and unknowns are answered, set status: awaiting-approval. -->
<!-- That durable record is the loop guard: on a later turn read it and resume at the gate instead of re-running exploration. -->
