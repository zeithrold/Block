# Row 3 — localized preview evidence

November 28, 2026 · Darwin arm64 · headless GPUI. Test-only extension of the existing shortcut regression; no production change.

## What the test proves

The repaired desktop [runtime re-gate](task-3-readonly-desktop-review-runtime-regate.md) covered mounted **English** GPUI names. Its predecessor source-reviewed `document` interpolation for zh-Hans and ja. The existing picker test formats a planned status and looks for `absent`; it neither reads localized mounted button names nor verifies the full localized reason. `cjk_wrapping_tests.rs` shapes the Import Games policy note, not the ZIP preview.

`crates/block-ui/src/games/modpack_import/preview_shortcut_tests.rs:85–109` reuses the mounted four-row preview in the copy-drawer shortcut context. It switches the live view through zh-Hans and ja and reads two separate buttons per locale:

| Locale | Ready `b` button | Blocked `lost` button |
|---|---|---|
| zh-Hans | `查看 versions/b/b.json 的详情` | `查看 versions/lost/lost.json 的详情` |
| ja | `versions/b/b.json の詳細を表示` | `versions/lost/lost.json の詳細を表示` |

At lines 124–139, the existing click opens `versions/lost/lost.json`. The fixture document declares `id: lost` and `inheritsFrom: absent`, with no `absent` document. The selected row’s production status formatter returns exactly `缺少版本“absent”。` and `バージョン「absent」が見つかりません。`. That distinguishes the failing parent `absent` from the opened version `lost`. The renderer passes this formatter’s output to a plain GPUI `note`; the snapshot API does not capture that text. This is an **executed formatter assertion on the clicked row**, not a painted-message or native accessibility-tree assertion.

The expected strings are independent literals, not output from `tr!` or a second translator. English checks and the existing Back/focus journey are retained; the localized probes do not replay the journey or require new fixtures or production seams. A fallback to English, a generic or wrong-document accessible name, or use of the opened version in place of its missing parent would fail the new assertions. No production mutation was run under the test-only restriction.

## Exact offline terminal receipt

```sh
CARGO_NET_OFFLINE=true cargo test --locked --offline -p block-ui --lib -- modpack_import::preview::tests::shortcuts::shortcut_step_back_restores_named_opener_unless_focus_moved --exact
```

Monitor `mon_533AXJ04Y54JD1JX`, terminal `bash_2`. Recovered from both the original monitor completion event and the saved terminal output; no relaunch. Started `2026-11-28T10:07:56Z`, finished `10:08:16Z`; Cargo, summary filter and watcher exit **0**.

```text
running 1 test
test modpack_import::preview::tests::shortcuts::shortcut_step_back_restores_named_opener_unless_focus_moved ... ok
test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 643 filtered out; finished in 0.48s
ROW3_CJK_CLEANUP scratch=/private/tmp/block-row3-cjk.bUJsXJkt state=absent inhibitor=83141 ps_exit=1 assertion_count=0 pmset_exit=0
```

The task-owned `caffeinate -i -t 890 -w <supervisor-pid>` was reaped; PID 83141 was absent and `pmset` showed zero assertions owned by it. The scratch path was absent as both a file and a symlink; a read-only `lstat` during recovery also returned `ENOENT`. The initial wrapper (`mon_MV1E47TXEGG2ZKTG`) exited 2 on shell quoting before starting Cargo or the inhibitor and left no matching scratch root. Only one Cargo invocation ran.

## Scoped SHA-256

Paths relative to `crates/block-ui`. The shortcut test has 164 nonblank, non-comment lines; its before-edit hash was `f9b5417f47d1f49a5c22feea7d208f2bd88bc9f15864b1ae8fbfc75f7716c233`. Its recovered hash matches the one recorded before the test completed.

| Path | SHA-256 |
|---|---|
| `src/games/modpack_import/preview_shortcut_tests.rs` | `7d4e904dc82ff8fd34234d0aad773a796b92fdae326b076c60fe69df9af3d8a5` |
| `src/games/modpack_import/preview.rs` | `8d6994e31843ce86a57304128e0058c37f8bb9dfb233c55d0d271dd8cbb0f880` |
| `src/games/modpack_import/preview_copy.rs` | `c4632b5d6bc31e32595fb5dcaac23ca63b57da0346bfecd68cca00823add58e6` |
| `locales/modpack.json` | `ab53fe7c63c11aef7e6135388c67ef6ce2061b52eb1848b5c824a38a13e2c568` |
| `src/games/modpack_import/preview-fixtures.hex` | `e665a7d255e1b3bf08ab80a6c75db4ee1f0f7aef0c5d60453e8f9c52742bbaa3` |
| `src/games/modpack_import/preview_tests.rs` | `3eb22bf9ff4593023fb6ada0fc7273937c8fbac699aaafb35215574294feb7a1` |
| `src/overlays/cjk_wrapping_tests.rs` | `6f33bdf7dd15af5b279a76733c61e9bd103bb32e906c77f063a9a2c54021aefe` |

No source changed during receipt recovery. LSP diagnostics timed out during the earlier test edit; the exact Cargo test compiled and passed. No broad checks, denied-check retries, Git operations, network, other hosts, prototype edits, or publication.

**Still unverified:** native screen-reader announcements, native Linux ARM64 shaping, Windows AMD64 acceptance, and full Row 3 acceptance. This run does not change the prior test-target Clippy finding.
