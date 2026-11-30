# Local QA — independent Row 3+8 byte gate

**PASS — materialized source only.** Verified the existing authorized checkout `/Users/zeithrold/Documents/Develop/Native/Block-native-qa` directly, without consulting `st_01a22232` or using the composition receipt as proof of the current bytes.

Read `local-qa-row-3-8-composition.md` and the clean launcher, navigation, and desktop source gates. Parsed the per-path manifests in their companion preflights: 27 launcher endpoints and 17 composed UI endpoints. The eight Row 8 H→N entries matched the desktop table's intermediate entries; the final UI comparison used D, not N, on the three overlapping paths. The launcher, UI D, and combined expected manifests matched the published desktop code gate.

| Check | Observed result |
|---|---|
| Git top level and identity | Authorized QA path; detached HEAD `4b3b845fc7da39ed162ef666538d3b10784df395`, tree `767b29069f878653dd4a91b81ac7ac58376a841c` |
| Index | All 1,489 stage-0 path/mode/object entries matched H; cached raw diff empty |
| Materialized endpoints | All 44 per-path SHA-256 values matched; every endpoint was a regular file with mode `0644` |
| Actual combined manifest | `6bf78e19d116f34292452e651beb2b0110de247cf758d16a46f4517fbe5c54ad`, computed from disk as path-sorted lowercase `SHA-256`, two spaces, checkout-relative path, and LF including the last record |
| Outside the selection | All 1,462 other tracked paths matched H by raw Git blob hash and Git mode |
| Inventory | Exactly 27 approved tracked modifications and 17 approved nonignored untracked additions; no ignored files or other extra files. The physical walk, excluding the administrative `.git` pointer, found 1,506 files or links and 99 directories, including exactly four required new parent directories (`0755`). No extra directories. |

Read-only Git commands were `rev-parse`, `symbolic-ref --quiet HEAD`, `ls-tree -rz --full-tree HEAD`, `ls-files --stage -z`, `diff --cached --raw --no-renames --no-ext-diff --no-textconv -z HEAD --`, and `ls-files --others --exclude-standard` with and without `--ignored`, both NUL-delimited. Every invocation used `GIT_MASTER=1`, disabled optional locks and lazy fetch, and allowed no transport protocols. Rechecked detached identity, index equality, and both untracked inventories after the raw byte pass.

Only this receipt was written, via `apply_patch` in the primary checkout. No builds, tests, runtime or native acceptance, source writes, network or test-host access, new checkout, staging, commits, or plan/ledger changes. This gate does not close either row.
