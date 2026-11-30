# Row 1 — native CLI compatibility, November 27, 2026

**PASS: native offline recipe planning on macOS ARM64. N/A: CLI registration. This is not F3 desktop approval.**

## What the CLI exposes

Read `crates/block-cli/src/main.rs` in full and the independent row 1 gate reports (`task-1-gate.md` and `task-1-gate-attempt-2.md`). The latter approves the repaired launcher core, not its consumers: its public API observer reopened one `Registered` child with an unregistered parent, and rejected changed, unreviewed, and unsupported chains. Those are independent core observations, not results of this CLI run. The attempt-2 report reviewed here has SHA-256 `04de23cc24324e431aad82e00c5bdd4f341164f37d3ad5f9e7c40964649c97d4`.

`block-launch` exposes `plan`, `prepare`, `launch`, and `execute`. No subcommand performs discovery or calls `Catalog::register_existing`. `Action::Plan` calls `compile_recipe`: `LaunchRecipe::load` → `resolver::resolve` → `plan::compile` → JSON. `RecipeSource` offers Mojang and local manifest inputs, not catalog Instances; this resolver returns `existing: None` (`crates/block-launcher/src/resolution/{recipe,resolver}.rs`). The CLI cannot exercise the row 1 registration transaction, review receipt, inheritance revalidation, or registered-instance launch resolution. No new entry point, test substitute, or API probe was used.

## Native execution

Existing checkout only, Darwin ARM64. No Cargo was started during the hold; the single invocation below began after confirmation that the workspace worker's bounded batch had finished. It used the ordinary Cargo cache/target and did not report a build-lock wait.

```sh
CARGO_NET_OFFLINE=true TMPDIR="$P/tmp" /usr/bin/caffeinate -i \
  cargo build --locked --offline -p block-cli --bin block-launch
target/debug/block-launch --help
# P is a fresh task-owned root for each plan run; bin is the absolute build path.
env -i PATH=/usr/bin:/bin HOME="$P/home" TMPDIR="$P/tmp" "$bin" \
  --cache-only --data-dir "$P/data" plan --recipe "$P/recipe.json" --output "$P/plan.json"
```

Cargo exited **0** (dev build, 7.86 s). Actual binary: `target/debug/block-launch`, Mach-O 64-bit executable arm64, SHA-256 `b0f804396d90c99e9a4fb702dc92823a6abc006a4425836da8d69d128e8b4f99` (matched before the second plan run; no second Cargo invocation). `Cargo.lock` matched before and after the build: `ac0fb38a7b5cd406f7becce670f00d6048763059c90b7310acb1d696966e091e`. `--help` exited **0**, stderr empty; stdout listed the four commands plus Clap's `help` and global `--data-dir`/`--cache-only` (stdout SHA-256 `a10423669ae972efdcd088999f667c5791c06456f0232b480b0bfc49efc4a61e`).

Used the documented `plan --recipe … --output …` path (`docs/recipes.md:47–62`) with `--cache-only`. In each root the unchanged, token-free `examples/vanilla-offline.json` was copied solely as fixture data (`recipe.json`); no user data or source tree was copied. The CLI ran in that root with an empty inherited environment apart from the explicit `PATH`, `HOME`, and `TMPDIR`. Logs went under the temporary home, independent of `--data-dir`.

| Case | Actual exit and streams | Actual outputs |
| --- | --- | --- |
| Empty data root (`/tmp/block-partial-cli.myKpSgj6`) | **1**; stdout empty. Stderr: `Resolving recipe for instance vanilla-1_20_6`, then `Error: missing offline metadata: /tmp/block-partial-cli.myKpSgj6/data/metadata/version_manifest_v2.json`, caused by `No such file or directory (os error 2)`. SHA-256 `be72692d6bdf965bc3f7a58688f2b4b082f0f2fadf93cf39bc612bebdb0b5d6a`. | No `plan.json`, `data/block.toml`, or `data/instances`. `data` contained only an empty `metadata` directory and zero-byte `storage.lock`. The cache-only metadata branch returns the local read failure before its HTTP branch. |
| Metadata-only root (`/tmp/block-partial-cli.vQGXJ8gO`) | **0**; stdout empty with `--output`. Stderr contained only `Resolving recipe for instance vanilla-1_20_6` and newline (45 bytes, SHA-256 `f83cbd808d8e365125f3683d7f3ee7eef3869b2650ca23e11d7c1a2d9c0bdfb6`). | Parsed `plan.json`: schema `2`, instance `vanilla-1_20_6`, Minecraft `1.20.6`, Vanilla/Mojang recipe, target `macos/aarch64` (`os_version` reported `27.0.1`). Size 1,873,563 bytes; SHA-256 `f845a93dde643f2b05415995ca8353954c92b73cb863a3df9f84903fed97c9fa`. No `data/block.toml`, `data/instances`, or `data/preparations`; the only added files inside `data` were the storage lock and two cache-object locks. |

Empty stdout/stderr and empty cold-run storage lock SHA-256: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`.

The positive control seeded only the following checked-in JSON metadata, under `crates/block-launcher/tests/fixtures/manifests/`. The version document matched its upstream SHA-1, and the two cached resource objects matched upstream SHA-1 and byte size. All six temporary input files matched their before-run SHA-256 after planning; in the cold run the recipe copy and repository example also matched before/after.

| Fixture | SHA-256 (before = after) |
| --- | --- |
| `examples/vanilla-offline.json` | `a9c151add16f6dbefaa49f3332627f74764692e4d89b9181837cf08e3663ab8a` |
| `official/version_manifest_v2.json` | `ac37f92737df1a9d7660047136fedd3edebd90bd6e552f53ddc3f222079bc8fa` |
| `official/versions/876ef010b51e9e646712d8322e383a84859d3b39.json` | `e25adfd8fe13c23465518b3059b8e44257f3f057425c61cbee5cf1bcd27f53a5` |
| `resources/java-runtimes.json` | `b490908c9bda7f4ed5220145dee8dd1ee9ad92a210080adec3c183b0f0a50a8b` |
| `resources/asset-16-2087a13d9498d9c91df5cbe474a0314650dd6218.json` | `d54727d5d6ef3b22ded33f58ce5235d69b77279dad1a9e4b75b57ae894da97ba` |
| `resources/runtime-mac-os-arm64-java-runtime-delta.json` | `ec4453a01d281c408b5e5a210a5783aea22adb54944f5d6335bba92dc25d9bf4` |

## Cleanup and limits

Both command monitors exited; both owned temporary roots (including plan, logs, and fixtures) were removed and checked absent, including as symlinks. The command-scoped `caffeinate` returned with the Cargo command. The workspace-worker status subscription was stopped. Only this evidence report is retained outside the ordinary Cargo build outputs. No credentials, user saves, user launcher roots, network fetches, installation, Java/game launch, product edits, or Git commands.

This proves the current native binary's documented standalone plan path both respects a cold cache and compiles a plan from local metadata. It does not prove catalog registration, source-disk non-mutation during registration, desktop interaction, game/runtime preparation or execution, authentication, or another platform's behavior.
