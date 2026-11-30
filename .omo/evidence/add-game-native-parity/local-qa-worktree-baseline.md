# Local native QA worktree baseline

Setup only, 2026-11-28 (macOS ARM64). The one-off authorization applied only to the detached worktree listed below. No composition or native acceptance was attempted.

| Check | Observed result |
| --- | --- |
| Primary Git top level | `/Users/zeithrold/Documents/Develop/Native/Block` |
| Destination before creation | Absent (including symlink check); not registered in `git worktree list --porcelain` |
| Local base commit / QA HEAD | `4b3b845fc7da39ed162ef666538d3b10784df395` |
| Local base tree / QA HEAD tree | `767b29069f878653dd4a91b81ac7ac58376a841c` |
| QA Git top level | `/Users/zeithrold/Documents/Develop/Native/Block-native-qa` |
| QA HEAD state | Detached (`symbolic-ref --quiet HEAD` returned 1) |
| QA status | Empty porcelain (`--untracked-files=all --ignore-submodules=none`) |
| Monitored creation / overall setup | Exit `0` / exit `0` |

Creation command from the asserted primary top level:

```sh
GIT_NO_LAZY_FETCH=1 GIT_OPTIONAL_LOCKS=0 GIT_ALLOW_PROTOCOL='' GIT_TERMINAL_PROMPT=0 \
GIT_MASTER=1 git --no-pager -c core.hooksPath=/dev/null -c core.fsmonitor=false \
  -c submodule.recurse=false worktree add --detach \
  /Users/zeithrold/Documents/Develop/Native/Block-native-qa \
  4b3b845fc7da39ed162ef666538d3b10784df395
```

```text
Preparing worktree (detached HEAD 4b3b845)
HEAD is now at 4b3b845 Define import review data and source identity
WORKTREE_ADD_EXIT=0
SETUP_EXIT=0
```

The primary snapshots before and after worktree creation, taken before writing this note, matched exactly. Status was scoped to the primary checkout (`-- .`), included all untracked files, and ignored submodule internals. Only its digest was recorded; no dirty paths or contents were copied into QA.

| Primary snapshot field | Before and after |
| --- | --- |
| Branch | `main` |
| HEAD | `4b3b845fc7da39ed162ef666538d3b10784df395` |
| Index SHA-256 | `ceef073c28921b23157df4080972dff3e7977914f884395abbe45f0eac1d56a3` |
| NUL-delimited porcelain SHA-256 | `b3bad9a7ccb8311632dc1b3c6581567df6cf84d6dab034f47c6156b38d275d55` |

The worktree was left in place. No builds, tests, test hosts, remotes, staging, commits, or primary history/index updates were performed.
