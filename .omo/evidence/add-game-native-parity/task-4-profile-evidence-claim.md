# Row 4: profile evidence decoder — implementation claim, independent gate pending

November 28, 2026 · macOS 27.0.1 (26A434), ARM64. Only new source: `crates/block-launcher/src/modpack/batch/profile_evidence.rs`, SHA-256 `2fd70bb2ce8ae15f79b57bfbb303f68ca425fa3f52e6dbb9c465189d36357e81`. No module declaration or production caller was added.

## Decision and caller contract

Read the full source-capacity and recovery contracts, projection escalation, actual `game_import/profiles.rs` and `batch/operation.rs`. The live reader establishes the filenames and compares the two relevant JSON values for a reused profile key. Its filesystem normalization, last-wins object parsing, and prefix-of-256 behavior are **not** ZIP precedents. `operation::GameSource` is an already-confirmed decision; the decoder neither produces nor consumes it.

`decode` takes two optional complete byte slices in fixed slots: `launcher_profiles.json`, then `launcher_profiles_microsoft_store.json`. The caller must identify the exact members directly under the admitted game root, use that snapshot's bytes, and distinguish proven absence from truncated, unreadable or unbounded input. The decoder cannot establish provenance from a byte slice. A document error returns no facts, including none from a valid sibling.

The three named object levels use serde map access, not a general JSON parser. Each document has its own inclusive byte and record limits. Record keys are compared as decoded strings within each map. Each occurrence of `profiles`, a profile key, `lastVersionId` or `gameDir` must be unique at its relevant level. Other settings are parsed as JSON values and discarded, not inspected for policy. Only the two relevant values are held alongside each key until cross-document comparison finishes. This temporary serde representation can occupy more memory than the input; 4 MiB is a **document size limit**, not a heap usage claim.

For a reused key, equal relevant values produce one fact pair; unequal values preserve both pairs in a conflict. This comparison happens before reducing values, so missing and JSON null do not accidentally agree. Remaining keys are independent records; no version grouping or choice of winners. Returned fields distinguish missing, present but unusable (non-string or blank), and the SHA-256 of the original nonblank decoded UTF-8 spelling. Nonblank strings are neither trimmed nor normalized. A later consumer can hash a known exact candidate spelling for comparison without retaining the original supplied name or path. This uses the same collision-resistance assumption as the archive digest; it is not authentication. Results have no serialization or debug formatting, and errors contain no input text.

No host path, ZIP reader, logging, write, source resolution, shared fallback, exclusion, projection, header, catalog or insertion permission. Whether an archive directory exists, which rows are affected, and whether a selection is admissible still belong to later owners.

## What actually ran

`rustc 1.99.0 (b940084d7 2026-09-28)`, `CARGO_NET_OFFLINE=true`, task-private `TMPDIR`. The stdin crate root had just `#[path="<absolute checkout source>"] mod profile_evidence;` (SHA-256 `fd65d679233c8970add6e53a5942df24c534a9cf5337b4a9219e3ff1d87fbf2e`). No replacement decoder, copied product source, dependency resolution or additional checkout. Matched the cached dependency fingerprints to `target/debug/.fingerprint/block-launcher-c9b76f06690073ff/test-lib-block_launcher.json` (`8cb7a2259d1cc8cc44ab2c8df22029a5557c9c43f58b69989090751e7ff4a28d`), using the existing `Cargo.lock` (`bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1`).

```sh
# D = checkout target/debug/deps; T = task-private temporary directory
rustc --edition=2024 --test -D warnings -C debuginfo=0 -L "dependency=$D" \
  --extern "serde=$D/libserde-bdc79566bc6b032d.rlib" \
  --extern "serde_json=$D/libserde_json-f57aceee1db70d0e.rlib" \
  --extern "sha2=$D/libsha2-6c68fb2e2b4260f3.rlib" -o "$T/verified" -
"$T/verified" --test-threads=1
rustfmt --edition 2024 --check crates/block-launcher/src/modpack/batch/profile_evidence.rs
```

Locked versions: serde 1.0.229, serde_json 1.0.154, sha2 0.10.9. Final binary SHA-256 `993b257ff03f07c10f6f44bed9a1a9765f96ea7dfbb339b61af7998cd93900c1`. **4 passed, 0 failed, 0 filtered; formatting passed.**

| Benign in-memory cases | Observed |
|---|---|
| Two documents padded to 4,194,304 bytes each; one extra space. Two disjoint sets of 256 empty records; 257 in one document. | Both equality cases accepted (512 facts for disjoint sets); first excess rejected in either independent limit. |
| Duplicate root field, duplicate decoded profile key, duplicate null/text directory and duplicate identical version; absent/wrong object shapes, truncated input, trailing document and invalid settings syntax. | Even with a good first member, the pair returned `InvalidDocument`, not partial evidence. |
| Same key and association across files, escape-equivalent ID and different display names/settings; then different version and directory on that key. | One agreeing record in the first case; both exact ID/directory pairs in one conflict in the second. |
| Identified version with absent/null/blank directory; numeric or absent version with a nonblank directory; leading space on nonblank spelling. | Missing and unusable remained distinct and the other field survived for exact comparison. |

A disposable **combined** stdin mutation rejected the byte equality boundary, allowed duplicate record fields, inverted the reused-key comparison, and collapsed missing into unusable. All four tests failed at the corresponding assertions (exit 101); no source file was mutated. Editor diagnostics timed out; the final compiler run denied warnings. No full workspace build, archive integration, Minecraft/loader run, GUI, remote access or independent gate was performed.

## Preservation and cleanup

All 22 paths in `task-3-target-evidence-reviewed-manifest.sha256` matched before editing and after verification. All 29 recorded hashes matched, including that manifest itself, `Cargo.lock`, live `game_import/profiles.rs`, and the four existing batch owners (`operation`, `budget`, `capacity`, `copy`). No Git operation or user game files. The new source measures 246 nonblank/noncomment lines by the supplied rule; move adjacent tests to a sibling when scope permits before extending this owner.

Removed only `verified` and `mutant`, then their empty directory `/private/tmp/row4-profile-rw6rblcw`; verified absent. Released only task-owned `/usr/bin/caffeinate -i -t 1800` PID `81537`, observed holding `PreventUserIdleSystemSleep`. `/bin/ps -p 81537 -o pid=,command=` returned 1 with no row; `/usr/bin/pmset -g assertions` returned 0 with no entry for that PID.
