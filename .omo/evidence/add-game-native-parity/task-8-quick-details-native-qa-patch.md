# Row 8 — local Quick Details QA patch receipt

**Evidence only.** `task-8-quick-details-native-qa.patch` packages the exact six-path candidate approved in `task-8-quick-details-native-source-gate.md`, reconstructed using that gate and the full `task-8-quick-details-native-source-scope.md`. It is not authorization to transfer, apply, build, or run anything.

**Patch SHA-256:** `3b22c6d31c451fc706898866d4bae607198f97815d3ee79511276c6fc190233a` (21,966 bytes, 539 LF-terminated lines).

## Byte verification

| Path (relative to `crates/block-ui/`) | Historical blob / state | Approved and measured postimage SHA-256 |
|---|---|---|
| `src/setup/first_run.rs` | `d0c7b7fa1237dfa97b4ef73c49f4d9bce8f4971c` | `9a272fc6c079d14804a15e0227b99dbde773726b521d7ed45e4a6ec914aa5b10` |
| `src/games/import_games.rs` | `7144f7d6ff9924b3e143862c0578a62843821bc1` | `ebb9f0020f9f715ce317c67833e34f5555f9436ed4f1567bf9eedb50a49ab411` |
| `src/games/quick_import.rs` | absent at B and H | `9c7e45e0b02a6b91f7f7481dd984a0d1c5a277304bcb36051ad39ccd48312cb3` |
| `src/overlays/drawer.rs` | `5463d47fa66b8ff20d269146ad6417dd5fb2b5d7` | `0002a711588ba61ee344a2544ec56e856eaece3821ae36a76b2b49d56cddbedd` |
| `src/overlays/overlays.rs` | `6edf6ba1cc80d6ec015c726951c4b132b0d0e5a6` | `69450ab70f60b876c83187ebaa0c7f433cafe2ca2397b6145b43de3625f0d71f` |
| `locales/wizard.json` | `b8ef34d6e23ced6fbda9fc93588146f34ddac02c` | `22c65c5a68c16fda8e6e56ceda25db043faf3063b96f302a9e7667f304a56d03` |

All five tracked B and H blobs were byte-identical. At the Git `-U1` coordinates from the gate, both sides were matched against their respective base and working-file offsets before selecting changes. Selection: first-run 441 plus the separate B:1010 composition; import 33, 37, 45, 118, 128, 144, 154, 239, 457, 569, 708, 723, 806, 1580, 1613, 1679 (omit the added manual `policy_draft` fragments at 118/144/708 and the added manual `policy_focus` clear at 708); drawer 215/597; overlays 531; wizard 873. First-run used working lines 932–938, then eight spaces and `row.description(` plus LF, then B:1012–1019 **verbatim**, including the original indentation, badges and accessibility tail. The new module was read as one regular 255-line file. No formatting or reviewed hash changes.

All **22 tracked replacements** were individually reversed after matching the new bytes at their adjusted offsets. The complete restored five byte strings matched fresh B reads, and the separately hash-checked new module was removed from the in-memory map. This replacement count is from reconstruction, not the patch's hunk count.

The serializer emitted six Git blocks with exact `a/`/`b/` paths, full blob IDs and three lines of unified context where available. The sole new-file block has `new file mode 100644`, a zero old blob ID, `--- /dev/null`, and `@@ -0,0 +1,255 @@`; tracked modes are `100644` with no mode changes. A separate parser consumed both the serialized buffer and the actual persisted bytes, requiring exact headers/path set, coordinates, counts, context and end of input. It found 22 serialized hunks (21 tracked, one new file). Forward replay from B matched all six approved byte strings, SHA-256s and header blob IDs; inverse replay matched all five original byte strings and removed the sixth key. No Git or filesystem patch application, including no `git apply --check`, was performed.

## Read-only Git provenance

`B=31ec17b848c7f1605c8a28f2883c2ac18fea90fa` — **Make the first-run skip action secondary**, tree `0cf2e282078c4a52b25170ef6d09d074ce47f0c8`. `H=4b3b845fc7da39ed162ef666538d3b10784df395` — **Define import review data and source identity**, local `main`, tree `767b29069f878653dd4a91b81ac7ac58376a841c`; used only to select reviewed portions of working diffs, not as the patch base.

- The recorded parent chain is B → `04e1477e3192c7d7ce0cbf850025284140461d0b` **Plan native parity for the Add Game workflow** → `97f62126e1513c2399c0ab9224a63db456d20f25` **Require reviewed local versions to register existing games** → H. The gate distinguishes those plan, registration (`game_import.rs::GameCandidate.version_id`) and directory/archive review changes from this presentation-only slice; no backports. `B:Cargo.lock` is `5087e175708407d94a12a57779a814f482e27b0f` and is not in the patch.
- `aaaa7cfa8ba2b13b120a5c6e773869273ce800fe` **Group action cards into menus and keep recommended setup available offline** is already an ancestor of B (`controls/action_list.rs::track_focus` and first-run Overview). Historical last touches: `9241d7c770302f7ff020c06795c8423c9269f739` **Refine the Authlib provider setup drawer** at `crates/block-ui/src/overlays/drawer_page.rs` (drawer stack Back and transition, B:169–210); `07f9ee75218e0d6c467cd7a5886cabb749f99524` **Make instances own launch settings and existing game data** at `crates/block-launcher/src/game_import/discovery.rs` (adjacent/official discovery, B:15–101). Neither owner is in the patch. Path/line semantics come from the source gate; the Git history queries below verify the commit provenance.

Exact commands used locally, with `g` expanding to `GIT_MASTER=1 GIT_OPTIONAL_LOCKS=0 GIT_NO_LAZY_FETCH=1 git --no-pager`. `B` and `H` are the full IDs above. `P` iterates the five full tracked table paths (prefix `crates/block-ui/`); `Q=crates/block-ui/src/games/quick_import.rs`; `ALL` is the six full paths in table order.

```sh
g branch --show-current
g rev-parse --show-toplevel HEAD "$B^{tree}" "$H^{tree}" "$B:Cargo.lock"
g rev-parse HEAD
g log --reverse --format='%H %P %s' "$B..$H"
g show -s --format='%H %s' "$B" aaaa7cfa8ba2b13b120a5c6e773869273ce800fe
g merge-base --is-ancestor aaaa7cfa8ba2b13b120a5c6e773869273ce800fe "$B"
g log -1 --format='%H %s' "$B" -- crates/block-ui/src/overlays/drawer_page.rs
g log -1 --format='%H %s' "$B" -- crates/block-launcher/src/game_import/discovery.rs
g status --short -- "${ALL[@]}"
g diff --cached --no-ext-diff --no-textconv --exit-code "$H" --
# Per tracked P:
g show "$B:$P"
g show "$H:$P"
g rev-parse "$B:$P"
g ls-tree "$B" -- "$P"
g diff --no-ext-diff --no-textconv -U1 "$H" -- "$P"
# New path:
g ls-tree "$B" -- "$Q"
g ls-tree "$H" -- "$Q"
```

Both `ls-tree` reads for Q were empty. Before and after writing the patch, scoped status showed the same five unstaged modifications and untracked Q, and the repository-wide cached diff was empty. All six local product working-file byte strings were unchanged; nothing was staged or committed.

## Future live preflight — not performed

- Require separate authorization for host access, transfer, application, build, run and rollback. Revalidate the approved Linux ARM64 checkout independently: the old `~/block-test-src` receipt is historical only. Require exclusive access, canonical checkout root, exact HEAD/tree B, a clean index and clean source checkout, with no local, untracked or ignored collisions affecting the candidate or build. Check live raw bytes of every tracked target against B, not just status. Require original regular owned files with expected modes, no symlink path components, hardlinks or unexpected metadata, and true absence of the new path (including dangling symlinks) in both live index and filesystem. Record modes, owners, links and baseline hashes. Stop on any mismatch; do not relocate, fuzz, adjust or rebase the patch.
- Confirm the exact patch digest and target paths independently before any separately authorized write. Plan rollback before proceeding: recheck ownership, exclusivity, topology and exact candidate postimages; restore only matched tracked bytes and metadata, and remove only the exact owned new module. Stop on drift; no broad reset, clean or checkout. An in-memory inverse is not a filesystem rollback receipt.
- For future testing, follow the source gate's two-root fixture and normal entrypoint: attested matching ARM64 ELF with no stale build/hardlink, owned disjoint binary, HOME, data and XDG paths, bound managed library, approved graphical runtime and egress isolation, no real credentials or player data. Wait for exactly two discovered games without navigation; Setup Game → named second row → literal second Game files path, `1.21.1`, and Java **Not checked**. Header Back must focus that same row; root × must focus Setup Game, each verifiable by direct Enter without intervening focus movement. Require normal motion and isolated before/after registration and source-data checks. No registration, launch, pack recovery, or Java verdict is in scope.

No source directory/copy, alternate index, build, test, formatter, host access, transport, network, credentials, Git write or product edit. No compiler, offline dependency/cache, live base/metadata, Cargo invalidation, native discovery, rendered identity/focus/motion, CJK/accessibility, persistence or disk rollback verdict. Only this receipt and its patch were written. The task-owned `/usr/bin/caffeinate -i -t 900` PID `55984` held `PreventUserIdleSystemSleep`; it was terminated and reaped (`-15`). `/bin/ps -p 55984 -o pid=,command=` returned 1 with empty output, and `/usr/bin/pmset -g assertions` no longer listed that PID. Permanent power settings were not changed.
