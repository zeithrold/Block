# Row 2 re-entry implementation

Implementation and focused verification on macOS ARM64. The previous escalation receipt is unchanged; independent acceptance is not claimed here.

## Changes

- Shared a comparison-only component identity and category vocabulary between archive validation and directory review. Unix inventory charges entries and prunes excluded names before stat or descent, opens permitted directories relative to the parent handle without following links, and reports uncertainty instead of partial counts for incomplete permitted inventory. Non-Unix inventory remains Unknown.
- One archive projection supplies Plain evidence, projected-destination validation, bounded hashing, review, and extraction. Raw entries and implicit parents are validated first. Exact spellings survive; Modrinth client overrides follow base overrides. Plain computes permitted mod evidence once; exact version metadata remains separate and schema 1 still records declarations rather than effective overlay bytes.
- Only existing managed pack reselection and install retry share descriptor-aware inspection. A validated Plain descriptor cannot override a usable competing root or break an ambiguity; the fallback requires the exact sole structural candidate and matching declarations. Public extraction and new creation stay strict. Preparation still reads the original staged `.block-pack/overrides`; no schema change or new recovery path.

## Behavior exercised

- The prior independent gate receipts are the red for Unicode exclusions and omitted Plain mod descendants. The focused regressions now pass: equivalent excluded names and an over-depth excluded subtree preserve the external-directory counts; moving the depth control to a permitted name yields Unknown. No syscall trace was collected.
- Public Plain inspection, extraction and `Library::create_pack` agree on the no-extra, omitted, and equivalent-omitted cases: known Vanilla and zero client mods, identical effective overlays/digests, only `options.txt` staged, one instance per UUID and correct fresh reselect. The permitted unverified file still appears in direct extraction and makes unedited submission require a target. Wrapped and ambiguous roots, recognized markers, portable collisions, layer precedence, all four formats, and alias/name controls ran in the focused suites.
- A prior writer (`target/debug/deps/libblock_launcher-4380a0b0fe9ae223.rlib`, artifact SHA-256 `888ed4ee8042a585cd34e63a5dc8fb5b01edbe8f21af1929dfb1fffd6c940dbe`) produced and reopened a real schema-1 instance with an omitted-only root marker using a stdin-compiled Rust observer. Both `rustc --edition=2024 -L dependency=target/debug/deps --extern block_launcher=<prior-artifact> -o <fixture>/observer -` and the observer exited 0. The offline Library regression uses that exact writer-produced descriptor (SHA-256 `292b8c5569d87218a1da55486a25f1ad7bee59eb08b554c1ae3255306c307252`), the staged `dummy` bytes, and the production catalog API to assemble an isolated managed instance. All three fresh inspection calls reject the legacy ZIP; existing reselect restores the saved source label, Vanilla 1.21.4 and choices. Public extraction and new UUID creation reject the recovered offer. Direct offline install accepts declaration-compatible substituted `other` bytes, but publishes original staged `dummy`; changed declarations fail without altering the baseline or descriptor. Schema-1 matching is not authentication of reselected bytes.

## Exact checks

| Command | Final result |
| --- | --- |
| `cargo test --locked --offline -p block-launcher --lib game_import` | 21 passed, 0 failed; exit 0 |
| `cargo test --locked --offline -p block-launcher --lib modpack` | 85 passed, 0 failed; exit 0 |
| `cargo test --locked --offline -p block-launcher --lib library::pack_tests` | 18 passed, 0 failed; exit 0 |
| `cargo test --locked --offline -p block-launcher --test catalog_registration` | 15 passed, 0 failed; exit 0 |
| `cargo clippy --locked --offline -p block-launcher --lib --tests -- -D warnings` | exit 0 |
| `rustfmt --edition 2024 --config skip_children=true --check <19 touched Rust paths>` | exit 0 |
| `bun run <programming skill>/scripts/typescript/check-test-junk.ts <six touched test owners>` | no findings; exit 0 |
| `GIT_MASTER=1 git --no-optional-locks diff --check -- <21 scoped paths>` | exit 0 |

The first archive run encountered compile-time integration errors and then a test adapter that trimmed a deliberately invalid offer; the first Library run found the test helper enumerated directories, not files. All were corrected. Strict Clippy initially found a collapsible conditional and test `unwrap_err` calls; fixed without suppressions and reran all four suites. Apply-patch diagnostic requests timed out in the LSP daemon; Cargo and rustfmt supplied the final diagnostics. No workspace-wide or cross-platform suite, native desktop, or remote check was run.

## Scope and cleanup

The initially clean row-2 source scope now contains only the saved patch's 19 paths, shared filtering, and the two authorized Library call sites. The index remained empty; HEAD is `97f62126e1513c2399c0ab9224a63db456d20f25`. No Git writes, additional checkout, user data, UI, rows 7/8, or unrelated recovery edits. Existing large owners were not broadly split: archive validation and review boundaries were separated where this change required it, while existing parser tests and the Library integration harness stayed with their owners.

The disposable prior-writer fixture was removed and its path verified absent. The bounded task-owned `/usr/bin/caffeinate -i -t 1800` (PID 31010) was terminated and reaped (`wait=-15`); `ps -p 31010 -o pid=,comm=` returned exit 1 with no process. No permanent power settings changed.
