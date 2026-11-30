# Row 3 — loader evidence repair, pending independent gate

**Result:** An explicit/inherited main limits the compatible loader families; it does not supply a loader build. A child that repeats ModLauncher or BootstrapLauncher now retains its parent's exact NeoForge `1.20.1-47.1.106`. An empty version field is a supplied but invalid build: a parent declaration blames the parent, a child declaration blames the child. Without a declaration there is no build origin; the diagnostic identifies the document whose effective main needs a pin.

## Scope and decision

`game_import/classification.rs::declared_loaders` exposes the existing supported version-ID and Maven coordinate evidence without deriving a build from an entry point. The directory/legacy `detect_loader` adapter still takes the first declaration in its established precedence order and uses its previous heuristics in the absence of one. `game_import/metadata.rs`, including directory `launch_identity`, is byte-identical to HEAD (`GIT_MASTER=1 git diff --exit-code HEAD -- crates/block-launcher/src/game_import/metadata.rs`, exit 0).

`modpack/candidates.rs::target` reads the already checked child-first chain. It retains the effective main's family set and origin separately from an optional `(declaring document, family, normalized build)`. It checks compatibility, validates the selected build at its own origin, and blocks conflicting families rather than choosing one by enumeration order. The closer declaration wins for a different build of the same family across documents; contradictory builds in the selected declaring document are rejected. This uses the existing MC, entry-point and build validators; it does not change archive admission or directory registration into a new policy.

## Regression evidence

The two new public `inspect_routes` regressions were run before production changes, against the rejected manifest. Result: **2 failed, 2 existing passed**, exit 101. The restated ModLauncher child was blocked at `Garden` instead of Ready; the empty inherited build also named `Garden` instead of `1.20.1`. Both passed after repair. A third public regression checks conflicting exact Forge/NeoForge declarations under a shared main. Inputs are ordinary inert two-document ZIPs.

| Final observation | Result |
|---|---|
| Parent pins NeoForge; child omits or repeats the parent's compatible ModLauncher or BootstrapLauncher | Parent and child Ready with the same literal MC, family and build |
| Child switches to Fabric Knot but only NeoForge is declared; or declares both Forge and NeoForge in one document | Blocked at `Garden` |
| No build in either document; both explicitly state ModLauncher | Each blocked at its own effective main, without a fabricated parent pin |
| Parent declares empty or `preview` Forge build; child repeats ModLauncher | Both blocked at `1.20.1` |
| Parent declares valid Forge; child explicitly declares empty Forge | Child blocked at `Garden`; no fallback to the good parent build |

Final-source checks on Darwin ARM64 (bounded 600-second monitors, all exit 0):

- `cargo test --locked --offline -p block-launcher --lib modpack`: **97 passed**.
- Same command with filters `game_import` and `library::pack_tests`: **21** and **19 passed**.
- `cargo test --locked --offline -p block-launcher --test catalog_registration --test catalog_fingerprint`: **15** and **2 passed**.
- `cargo clippy --locked --offline -p block-launcher --lib --tests -- -D warnings`: passed. An intermediate collapsible-if finding was fixed by restoring the committed directory adapter, not by suppressing the lint.
- Scoped `rustfmt --edition 2024 --config skip_children=true --check`, `GIT_MASTER=1 git diff --check` and the installed test-junk detector on `targets.rs`: passed. Some editor LSP requests timed out; the actual compiler and Clippy completed.

## Handoff and proof limits

All 23 entries of `task-3-repair-reviewed-manifest.sha256` matched before editing. At completion exactly five source files differed from that receipt; final SHA-256 below, paths relative to `crates/block-launcher/src/`:

```
ce1d2ccd64448a2abcb5599e3613cae8d4272b9f3292f797a9be4ef4dadc6d50  game_import.rs
af72698aec309adbd0ffd58f27ca47459bc40548c9d75947a37d888030d1f83e  game_import/classification.rs
beb3298dc8fcecb30fe5abaad15eae75a3074a0a457ed09b08420dc9c63d6ae4  game_import/metadata.rs
65bbd7fb636750a9f3188d4f501394d0c5098f2456329db28a3d15678f883f83  modpack/archive/tests/versions/targets.rs
39e187d12140e92b138808193888e15ade07aebbb742a73b41f483d2d8985386  modpack/candidates.rs
```

The other 18 files, including both mixed UI files and the archive/session/intake/Library cancellation owners, matched the independent gate byte-for-byte. The cancellation checkpoints within `candidates.rs::enumerate` were not edited. No staging, commit, dependency change, extra checkout, remote, desktop or launch. No new end-to-end cancellation timing probe; the previous gate's accepted timing evidence is not presented as a new run. These focused tests do not certify every third-party launcher format, a native workflow, or gate approval.

HEAD remained `4b3b845fc7da39ed162ef666538d3b10784df395`; index empty. Task-owned `caffeinate -i -t 2700` (PID 64426) held `PreventUserIdleSystemSleep`. Terminated only that session and verified the PID and assertion were absent using `ps` and `pmset`.
