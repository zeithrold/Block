# Test-platform guidelines

## Scope and entry points

Use test platforms to answer a concrete development question: reproduce a fault,
check a changed behavior, inspect native presentation, measure a workload, or
verify a release artifact. Platform access does not make a full acceptance run
necessary. This document owns test selection and host-use policy; [host access
and existing authorizations](next-tasks.md#operations-user-2026-10-22),
[commands](../justfile), and [compatibility results](STATUS.md) remain separate.
Historical evidence reports describe their own runs, not prerequisites for every
new task. Explicit task acceptance requirements and CI gates still apply.

## Choose the evidence that changes the decision

Before running a check, name the failure it could detect and what would change
if it failed. Use the narrowest existing entry point that exercises that path.
Stop when the task's claim has sufficient evidence; do not repeat a successful
check without a relevant change or unresolved uncertainty.

- Documentation-only changes: inspect the diff, references and rule consistency.
  Do not build Rust, contact test hosts or recapture UI for prose alone.
- Contained code changes: start with the affected package/test. Use the
  [justfile](../justfile) for workspace commands, retaining `--locked`; use
  `just check` for workspace-wide verification, not as a prerequisite to every
  iteration or native observation.
- Shared core or cross-cutting changes: cover affected consumers and failure
  paths, then run the full workspace checks. Use CI's native matrix rather than
  repeating the same full suite manually on every test host.
- Native UI changes: before delivery, verify the affected pages, states and
  interactions on both Linux ARM64 and Windows AMD64 native desktops. Record
  each host's results separately, including any blocked checks. During
  iteration, start on one host. Extend coverage to other platforms when the
  changed dependency, platform branch or observed symptom calls for it.
- OS integration, packaging and architecture-specific changes: test the actual
  affected target and artifact. Cross-compilation establishes build evidence,
  not native execution. An OS VM can establish launcher interaction, but cannot
  establish missing hardware capabilities such as a working graphics driver.
- Authentication and game lifecycle changes: exercise the affected real flow.
  Offline fixtures do not prove Microsoft sign-in; reaching a menu does not prove
  world gameplay, normal exit or relaunch. Do not repeat unrelated sign-in or
  game/version/Loader combinations for a visual-only change.

Static scenarios, API drivers, screenshots, motion traces and manual interaction
are complementary tools. Choose among them by the claim: screenshots can show
layout, not focus restoration or animation; synthetic input that cannot operate
the desktop leaves that interaction blocked, not failed product behavior. Use
manual native observation when automation cannot answer the question, recording
what was actually observed. Full visual/product acceptance remains the user's
decision.

## Use hosts flexibly

The [host inventory](next-tasks.md#test-hosts-addresses-in-env) records known
working methods, not an exclusive tool or service-placement requirement. Choose
SSH, interactive desktop access, scheduled tasks, native capture tools or a
task-owned helper as appropriate. Existing authorization permits test-host
software installation and temporary services; stop those services after use.
Do not add a permanent orchestration layer for a one-off check.

Reuse the existing build checkout and Cargo/download caches on each host.
Do not create additional Git worktrees, clones, or separate source directories,
including for concurrent work, regression comparisons, or uncommitted changes.
If the existing checkout is dirty or in use, preserve it and coordinate access
instead of creating a duplicate. Linux AMD64 and Windows AMD64 builds and tests
may run in parallel on their respective hosts. Coordinate other heavy work when
it competes for the same host resources.

All test hosts may retrieve current source, including uncommitted changes.
Record the commit and relevant patch/snapshot plus the executable used; do not
substitute the host checkout's current HEAD for an older running binary. Do not
introduce per-file hashes, source fingerprints or receipt systems as routine
proof. Existing capture tools keep their own input contracts; replacing reviewed
evidence still requires their validation, not weaker assertions.

Exclude `.env`, credentials, Git metadata and player data from transferred source
snapshots. Do not copy `target/` between hosts; building an artifact for a
designated target and transferring that artifact for a packaging/runtime check
is different from copying build caches. Use task-owned data stores for fixtures;
never overwrite real worlds, configuration, source installations or credentials.
Do not put secrets in command text, logs or evidence. Test access does not
authorize destructive cleanup, publication or landing on a shared branch.

## Internal Git source distribution

The Mac keeps its GitHub `origin` unchanged. For internal testing, push the
selected committed revision to `refs/heads/test` on each intended test remote:

| Mac remote | SSH entry in `.env` | Host-local bare repository | Build checkout |
| --- | --- | --- | --- |
| `test-linux-amd64` | `LINUX_AMD64_SSH` | `~/block-test.git` | `~/block-test-src` |
| `test-linux-arm64` | `LINUX_ARM64_SSH` | `~/block-test.git` | `~/block-test-src` |
| `test-windows-amd64` | `WINDOWS_AMD64_SSH` | `D:/block-test.git` | `D:/block-test-src` |
| `test-windows-arm64` | `WINDOWS_ARM64_SSH` | `D:/block-test.git` | `D:/block-test-src` |

For the Windows ARM64 remote, the Mac's per-remote `receivepack` and `uploadpack`
settings invoke `powershell.exe -NoProfile -Command git-receive-pack` and
`powershell.exe -NoProfile -Command git-upload-pack` respectively. The default
SSH shell otherwise treats Git's single quotes as part of the D: path.

On the Mac, run `git push --no-follow-tags <test-remote>
<full-commit-sha>:refs/heads/test` for each intended host. If a push is not a
fast-forward, stop rather than force-pushing. Do not mirror all refs.

The build checkout on each host uses its own local bare repository as `origin`.
Before building, check `git status --porcelain` and stop if it reports changes.
Run `git fetch origin`, `git switch --detach <full-commit-sha>` and
`git rev-parse HEAD`; proceed only when `HEAD` matches the intended SHA. Git
push transfers committed history, not uncommitted work. This route covers
source distribution only, not Cargo dependency downloads.

### Post-delivery Git cleanup and sync

After delivering a final commit, sync all listed test remotes and their
existing build checkouts to that exact SHA, even if a host was not needed for
verification. Before changing a checkout, confirm it is not in use and inspect
its staged, unstaged, and untracked changes. Clear only delivery leftovers you
can verify are already captured in committed history; use a named stash
(including untracked files when needed) to keep the cleanup reversible. If
anything is unrelated or cannot be verified, leave the checkout untouched and
report it as blocked. Do not remove ignored files, caches, or test data.

Use the internal `refs/heads/test` push, fetch, and detached checkout above;
do not force-push. Confirm each test ref and checkout `HEAD` match the final
SHA and `git status --porcelain --untracked-files=all` is empty. Report the
result for each host, including any unreachable or blocked host.

## AMD64 desktop tools

- Linux (`LINUX_AMD64_SSH`): load `~/.cargo/env` explicitly for non-interactive
  builds. For the X11 desktop, use `xdotool` for input, `wmctrl -m` to check
  the window manager, and `maim -i <xid> <file.png>` for window capture.
  Verify the current display and window PID before acting. Use `strace` on
  test-owned processes when needed.
- Windows (`WINDOWS_AMD64_SSH`): launch GUI checks in the logged-in desktop via
  a one-off interactive scheduled task, match the window by PID, and unregister
  the task afterward.

## Reuse and report evidence

Reuse a prior result when the code path, dependencies, environment and recipe
supporting its claim remain applicable. A documentation-only commit does not
invalidate native evidence. After a relevant implementation, dependency, fixture
or environment change, rerun the affected checks, not unrelated pages or hosts.
Name the earlier run and the reason it still applies; do not report reuse as a
fresh execution. Preserve historical results and their limits.

Report the command or manual action, source/artifact, OS/CPU and relevant desktop
conditions, observed result and any local evidence path. Include Minecraft
version/Loader when testing games. Keep this in the task summary or existing
report; a new ledger or machine receipt is not required.

Use `passed`, `failed`, `blocked`, `not_run` and `unknown` literally. List omitted
checks by relevant scope and reason, not an exhaustive catalog of unrelated tests.
An unavailable host or graphics driver is blocked; a deliberately unnecessary
check is not run. Do not retry without a cause, relax expectations after failure,
or convert missing evidence into acceptance.
