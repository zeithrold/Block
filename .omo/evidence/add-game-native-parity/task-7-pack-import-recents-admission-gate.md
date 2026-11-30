# Row 7 gate — ordinary ZIP worker admission and recents · November 28, 2026

**recommendation: APPROVE — engine admission followed by the required ID-only file error only.**  
**blockers:** `[]` for this scope. Successful ZIP installation, native admission, and overall Row 7 acceptance are not approved by this gate.

**originalIntent:** Pack import should not displace versions a player recently used to create games. Earlier directory registration evidence did not exercise an ordinary ZIP.  
**desiredOutcome:** Admit a real local ZIP through the worker, observe the specific failure after admission, and reload the published material, catalog state, and ordered preferences without touching player data.

## userOutcomeReview

| Boundary | Evidence from the independently executed assertions |
|---|---|
| Input and admission | In-memory ZIP inspection found exactly `manifest.json` and `overrides/config/example.toml`. The manifest declares `Curse Pack`, vanilla `1.20.1`, and one required file by IDs `101/202` without a URL. The test wrote this archive into a fresh tempdir, called `inspect_for_creation`, subscribed to the real engine receiver, and called `Engine::install_pack` without seeding an instance or sending a simulated event. |
| Worker result | Exactly one matching `PackCreated` with the requested instance ID and name preceded the first matching `PackFinished`. Its result was `Err("pack files cannot be verified from their CurseForge IDs")`, not cancellation, timeout, proxy failure, or success. The test stops at that terminal message. |
| Durable state | The reopened catalog contained one member under that ID, named `Curse Pack` at `1.20.1`. Its **pack attachment was Pending**; its **selected target was Failed**, with the same diagnostic. Published `.block-pack/overrides/config/example.toml` contained the exact five bytes `value`; `.block-pack/pack.json` recorded exactly one missing file, `101/202`, required and selected. Staged bytes do not make a target Ready. |
| Recents | Independent preferences loads before dispatch and after terminal delivery both equaled `["1.21.4", "1.20.6", "1.19.4"]` in that order. The fixture's `1.20.1` is absent. This checks final disk state, not absence of any transient write. |

**Why this can be tested offline:** `create_pack` stages and registers the ordinary pack before the worker emits `PackCreated`. Installation reinspects the archive, writes Installing, and checks `has_missing_selected()` before `prepare` or target resolution. The error branch sets the target Failed without completing the pack attachment. Installing is source-traced, not independently sampled. Cargo offline mode protects dependency resolution; the worker's explicit loopback proxy and zero retries are client settings, not a process-wide network sandbox. The required-ID guard before transfer is what makes this fixture suitable. No network probe or remote operation was used.

**Why this is not native admission:** `games/modpack_import.rs:330–337,531–537,599–612,1316–1319` puts every required missing entry in the unresolved list, requires that list to be empty, and returns before dispatch when Start is ineligible. This run invoked the engine below that gate. It did not exercise the native event handlers (`runtime/events.rs:93–105`), show a player an error, or produce `PackFinished(Ok(()))` or Ready. Successful-install recents and native UI behavior remain unverified by this run.

## Independent reproduction and cleanup

Existing macOS ARM64 checkout, one PTY invocation, using the existing Cargo/Rustup caches and build target. Cargo's `HOME` and `TMPDIR` were `/tmp/block-r7zip-gate-2ilqlyza/home` and `/tmp/block-r7zip-gate-2ilqlyza/tmp`; the archive, data root and managed files lived under the test tempdir. Cargo deadline: 225 s.

```sh
CARGO_NET_OFFLINE=true cargo test --locked -p block-ui --lib \
  engine::pack_tests::ordinary_zip_admission_preserves_recents_when_required_file_is_unavailable \
  -- --exact
```

Exit **0**. The named test ran: **1 passed; 0 failed; 0 ignored; 640 filtered out**, 0.04 s test time; Cargo reported 0.47 s for the test profile. No other test or verification build was run. The runner identified its child PID **54705** (parent **54704**) as `/usr/bin/caffeinate -i -t 240`, terminated and waited for it (`-15`); post-cleanup `/bin/ps -p 54705` returned 1, no output or error. The disposable root was absent, including as a symlink, on a separate recheck. Shared compilation caches retained. No formatter, alternative route to a denied check, code/Git edits, desktop, real player data, mutation, or exploit work. This report is the only authored artifact.

## Checked artifact identities (SHA-256)

| Bytes checked | Digest |
|---|---|
| `crates/block-ui/src/runtime/engine.rs` (145,689 bytes; before and after run) | `f7cdbbf6cf3680552b1fbd2a5de71121a671f6142b47efce7d00427e1363a1a5` |
| Engine minus exactly the unique 63-byte test declaration, in memory (145,626 bytes) | `d52a50d2c9461cefb1f21a3dd55321c758fb73233a866ab4da9548dc65c8f3af` |
| `crates/block-ui/src/runtime/engine_pack_tests.rs` (5,958 bytes; before and after run) | `da80288b375812e2a21118743ea65a7bf9ccab82d5eb48e04c2ee07cd88f1a79` |
| Decoded ZIP (416 bytes) | `ee6c121e76f6f327d49b44446d1dcec496496b1e7d8d8d9618b3e414d47afa08` |
| Executed `target/debug/deps/block_ui-1fe09623da226e98` (before and after) | `138765eed7e9f4b982bfe2336b670c7b85fb00d3fab2505e46e3f3cc642e8a53` |
| `Cargo.lock` | `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1` |
| `task-7-pack-import-recents-claim.md` (original advisory) | `63effb48af11877e406c1e4b754202f2339ea467ba195c61c796e996b2b2e1dd` |
| `task-7-pack-import-recents-admission-claim.md` | `75ed493e83a73453ca4887703ed2eb03a061b8fe79fab7f79b5f419dfa6fc2c8` |
| `task-7-pack-import-recents-admission-code-review.md` | `407dcbb329328b13556d47a1591e0a3d00cb77e7e8dbd222dd5cc9333589059f` |

At zero-based offset 86,686 I removed `#[cfg(test)]\n#[path = "engine_pack_tests.rs"]\nmod pack_tests;\n\n` from a byte buffer only. The result matched the **already-mixed pre-wiring source**, not a clean HEAD claim. I did not change the file or infer a fresh build from an executable hash.

## Independent programming / remove-ai-slops review

**Retain (`R`) the one test.** This is not a removal certificate, source grep, tautology or implementation replay. A dropped admission event, premature success, incorrect persisted status, missing override, or insertion of the imported version changes an independently checked result. The harness supplies the input and initial recents, not the messages, catalog outcome, or staged bytes. Launcher coverage at `library/pack_tests.rs:771–842` overlaps the refusal but does not see engine delivery or UI-owned preferences. `engine.rs:3528–3586` covers successful setup history, not an admitted ZIP failing. One end-to-end worker case distinguishes these contracts without copying a selection matrix. No deletion-only tests, unnecessary production extraction, parsing, normalization, or new production seam. The test's JSON decode reads the actual persisted descriptor; it does not reconstruct it from the input.

Maintenance notes, not blockers: the embedded archive is less editable than a readable recipe, and exact error text and descriptor-object equality could reject a harmless wording or schema extension. The message wildcard filters unrelated events rather than dispatching the protocol. With the prescribed pure-line measure the new module is 118 lines and the existing engine goes from 3,438 to 3,439; no production behavior was introduced by the declaration. The code review explicitly covers both skills, test overlap and plausible failures, junk/overfit classes, size, fixture cost, proxy scope and lack of a production seam. My direct review agrees. No mutation or broader quality gate is claimed.

**Other checked paths / evidence limits:** Scope came from `.omo/plans/add-game-native-parity.md:143–151` and `.omo/ulw-execute/ledger.jsonl:215–218`. Read both admission reports, original advisory and actual test in full. Checked `.omo/evidence/add-game-native-parity/task-7-manual-qa.md` as context only; no desktop result from that matrix was reused for this verdict. Source trace: under `crates/block-ui/src`, `runtime/engine.rs:420–493,1539–1559,3038–3061`, `settings/appearance.rs:33–68`, `settings/global_config.rs:93–100`, and the UI gate/handlers above; under `crates/block-launcher/src`, `library.rs:72–88,173–321`, `modpack/{archive.rs,curseforge.rs,mod.rs,descriptor.rs}`, `catalog/{creation.rs,mod.rs}`; client setup in `crates/block-download/src/lib.rs:334–374`. No notepad path was supplied. No full-suite, lint, release, Linux, Windows or native verdict. The successful-install gap in the original advisory remains open; it is not a failure of this narrower criterion.
