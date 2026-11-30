# Row 4 — material-to-membership integration claim

November 28, 2026 · **No integration witness added.** The checkout has separate `cfg(test)` owners for material integrity and catalog membership, but no consumer of both. This report is the only workspace edit. Row 4 remains open.

## Evidence

Reviewed the complete `task-4-recovery-contract.md`, `task-4-catalog-fence-gate.md`, and `task-4-published-material-regate.md`, then traced their fixture owners and callers in the checkout. Source paths below are relative to `crates/block-launcher/src/`.

| Boundary | What the checkout actually does |
|---|---|
| `modpack/archive/session/staging.rs` and `staging/published_material{.rs,/tests.rs}` | The material fixture stages a real projection in a private `TempDir`. Its expected manifest derives entries and hashes from fixture literals, not staged output. It checks the operation, instance and candidate key plus the closed set of projected entries and bytes. `ExpectedManifest::verify` returns `Result<()>`; it neither grants insertion authority nor hands verified material to a consumer. Its only callers are the verifier's own tests. |
| `catalog/storage/fence{.rs,/tests.rs,/tests/write_failure.rs}` | The fence fixture independently freezes and confirms an operation. It builds a Pending `Instance` through ordinary creation in a separate disposable control catalog. `commit_membership` reopens the header, checks proposal metadata and the fixture slot, then acts inside the real catalog transaction. It takes only a catalog, operation ID and `&Instance`: neither the proposal nor the header supplies a trusted expected manifest or evidence about material at the proposal's directory. Its resume and direct-commit callers are confined to the fence fixture. |
| `catalog/storage.rs`, `catalog/creation.rs`, `library.rs` | The fixture uses the real transaction and ordinary `delete_instance`; the test-only deletion hook revokes insertion permission inside that transaction. The test-only ordinary creation hook rejects a reserved fence ID. `Library::create_pack` is the ordinary descriptor path, not a consumer of the fixture verifier or fence resume. |
| `modpack/batch/operation.rs`, `persistence/operation_namespace.rs` | A confirmation header freezes item identity and selection. Reopening it does not supply an expected projected manifest or grant insertion authority. The separate namespace creator only creates an empty directory; it grants no ability to reopen or recover an operation and is not wired to these checkpoints. |

## Missing consumer contract

There is no admission or recovery consumer that obtains an independent expected manifest for the **confirmed operation, instance UUID and candidate key**, verifies the stable material for the **same directory the catalog proposal will attach**, and authorizes an attempt at the existing membership transaction **only on successful verification**. The transaction must still decide first insertion, existing membership or retirement independently of material integrity. Neither a matching header nor an intact tree can stand in for first-insert permission.

Visibility changes alone cannot supply that contract. Calling `verify(...)?` and then `resume(...)` from a test would make the test the only code that enforces the ordering and associates the verified tree with the proposal. A catalog-empty assertion after an ordinary byte mismatch would then only prove that the test did not call the catalog. Adding a new fixture coordinator would define the missing policy rather than witness it; routing through ordinary creation would test descriptor adoption, not the proposed handoff. No authority or storage design was selected.

Once an independently owned handoff exists, one distinguishing witness would drive it with ordinary unequal bytes in stable disposable material, observe rejection and an empty live catalog, correct the bytes and observe exactly one Pending first insert using the original permission, then use actual `delete_instance` and retry with intact material to observe retirement and an empty catalog. The prior checkpoint tests separately cover integrity and membership; neither proves this combined lifecycle, and no such result is claimed here.

## Verification and limits

Source review and caller search only. No tests, builds, or checks were rerun: there is no source or test diff, and separate fixture passes cannot establish this integration. No production reachability, storage ownership, crash durability, or whole-row acceptance is claimed. No Git, network, remotes, extra checkout, permissions changes, workspace-check bypass, real player data, vulnerability reproduction, exploit fixture, or native GUI was used.

Cleanup: task-owned `/usr/bin/caffeinate -i -t 300` (PID 59299) held `PreventUserIdleSystemSleep`. After stopping the owned session, `ps` returned 1 with no row for that PID and `pmset -g assertions` returned 0 with no assertion for it.
