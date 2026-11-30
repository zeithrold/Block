# Row 4 — standalone per-volume peak arithmetic claim

**Implementation result:** verified locally on November 28, 2026 (Darwin arm64,
`rustc 1.99.0 (b940084d7 2026-09-28)`); independent gate is separate. This
does not accept row 4 or confirm the row-3 commit.

## Boundary

The only new Rust source is `crates/block-launcher/src/modpack/batch/capacity.rs`
(SHA-256 `ff5e46015e1d468e247353e84b35b72eaa00e822fa6a92935c44d9f9631204e4`,
154 nonblank/noncomment lines). Projected output limits remain a separate check.
There is no module wiring or caller. The future caller owns allocation estimates
(including overhead), the serial stage schedule, volume resolution and matching
capacity snapshots. Paths sharing a free-space pool must use the same resolved
ID. Same-stage inputs for one ID coexist; retained bytes carry forward and
temporary bytes expire before the next stage. Count a newly allocated tree that
will become retained at allocation, not again at the same-volume move. Bytes
already allocated are omitted, not credited. If a temporary allocation spans
work that might otherwise be split into stages, the schedule must group its
overlap in one stage or supply its live footprint in every affected stage.

The snapshot check uses 16 MiB once per scheduled volume and distinguishes
unknown capacity, shortage (with required and available values), and overflow.
It does not probe the OS or actual filesystem capacity, estimate unknown
downloads, reserve space, or test extraction, publication, retry or UI.

## Commands and results

From the existing checkout, with `d` the owned temporary directory:

```sh
src=crates/block-launcher/src/modpack/batch/capacity.rs
budget=crates/block-launcher/src/modpack/batch/budget.rs
manifest=.omo/evidence/add-game-native-parity/task-3-target-evidence-reviewed-manifest.sha256
uname -sm
rustc --version
rustc --test --edition 2024 -D warnings "$src" -o "$d/tests"
"$d/tests"
rustfmt --edition 2024 --check "$src"
/usr/bin/shasum -a 256 -c "$manifest"
/usr/bin/shasum -a 256 "$manifest" "$budget" "$src"
```

The actual source compiled in place, and all five local tests passed: two
private copies of shared content retained as overrides + baselines + seeds
(60 bytes together versus 40/20 split); early 100-byte peak with overlapping
temporary allocations and a retained sibling; equality versus one byte short
and unknown on the second volume; retained, temporary and combined overflow;
and margin overflow. The first formatting check found two wrapping differences;
`rustfmt --edition 2024 "$src"` corrected them and the final check passed.
The editor diagnostics service timed out; the requested standalone compile
with warnings denied completed successfully.

For each test, a one-edit mutation was piped from memory to
`rustc --test --edition 2024 -D warnings - -o "$d/mutant-N"`, then
`"$d/mutant-N" <test-name-filter>` ran the corresponding test. The five
mutations (drop accumulated retained bytes, carry temporary bytes forward,
reject equality, saturate combined bytes, shrink margin by one) all compiled
and all failed their intended assertion with exit 101. The in-place source
was not mutated.

Before and after, all 22 paths in the reviewed row-3 manifest matched,
including `modpack/mod.rs`. The manifest hash remained
`2255ed2831dd452729e6223c9d0d5e497f766cb76a28077f45768d287f03d82a`;
the approved budget remained
`8543ac9bb226c0220a4488b55663f47c30d01eac6141f8a263adafa5d78b3b23`.
No Cargo workspace run, Git invocation, remote, second checkout, native app,
game data changes or live disk fill.

## Teardown

Created `/private/var/folders/9h/tzfvkgtn37l50rjh3c2s57vw0000gn/T/block-volume-peak.4JCs1v`
with `fs.mkdtemp`. Unlinked only the six task-owned binaries, removed the empty
directory with `fs.rmdir`, and verified `fs.lstat` returned `ENOENT`.
`/usr/bin/caffeinate -i -t 900` (PID `72588`) held
`PreventUserIdleSystemSleep`. Stopped only the owned terminal session;
`/bin/ps -p 72588 -o pid=,command=` returned 1 with no output and
`/usr/bin/pmset -g assertions` returned 0 with no assertion for that PID.
