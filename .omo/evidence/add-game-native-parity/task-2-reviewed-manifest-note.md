# Row 2 gate supplement: reviewed file checksums

`task-2-reviewed-manifest.sha256` reconstructs the original gate listing. The original temporary `source.sha` was removed at teardown; this is not a recovered copy of that file. Before publishing the reconstruction, I verified that SHA-256 of the **listing bytes** was `3f7036b93bc385d77c4e55cc51c9a3cce0741d8323b2f40f297b3cfe21648261`, exactly the digest recorded in `task-2-reentry-gate.md`. The durable file passed that same check, and `shasum -a 256 -c` verified all 21 checkout-relative paths.

## Original ordering and algorithm

From the Block checkout root, with Bash brace expansion and `$Q` a temporary directory, the gate ran:

```bash
printf '%s\n' Cargo.lock crates/block-launcher/Cargo.toml crates/block-launcher/src/{library.rs,library/pack_tests.rs,game_import.rs,game_import/filtering.rs,game_import/directory_review.rs,game_import/directory_review/{tests,inventory}.rs,modpack/{archive,curseforge,descriptor,mod,mrpack,plain,prism,review}.rs,modpack/archive/{tests,overlay_review,paths}.rs,modpack/archive/tests/identity.rs} > "$Q/owners"
xargs shasum -a 256 < "$Q/owners" > "$Q/source.sha"
shasum -a 256 "$Q/source.sha"
```

There is **no sort**: the left-to-right argument order above is the line order in the durable manifest. Each record is the lowercase hex SHA-256 of the file bytes, two ASCII spaces, the checkout-relative path and one LF, including the final LF. The aggregate hashes those records verbatim, not concatenated file contents, Git blobs or the owners list.

## Before staging

Run from the checkout root. Stop on failure of either check:

```bash
f=.omo/evidence/add-game-native-parity/task-2-reviewed-manifest.sha256
printf '%s  %s\n' 3f7036b93bc385d77c4e55cc51c9a3cce0741d8323b2f40f297b3cfe21648261 "$f" | shasum -a 256 -c - &&
  shasum -a 256 -c "$f"
```

This verifies working-tree file contents, not staged blobs or unrelated paths. No product or Git writes, Cargo, native desktop or remote work. The checksum command ran under a command-scoped macOS sleep inhibitor and exited; no permanent power setting changed.
