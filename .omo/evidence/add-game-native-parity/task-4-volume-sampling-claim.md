# Row 4 filesystem sampling — ESCALATE before implementation

**November 28, 2026 · macOS 27.0.1 (26A434), arm64.** No adapter or importer change. The locked APIs can observe available blocks; I could not establish from them both the shared APFS container and the limiting capacity that applies to the destination. Returning a successful sample on that basis would let the caller admit a batch without the required evidence.

## Counterexample on this workstation

These are observations of existing mounts, not injected `VolumeId`s. No mounts or quotas were changed. Commands: `stat -f '%N %d'` and `df -k` on the named mountpoints; `diskutil info -plist` on each mountpoint, decoded with `plutil -p -`.

| Mountpoint | `st_dev` | DeviceIdentifier | APFSContainerReference | `df -k` available (KiB) |
|---|---:|---|---|---:|
| `/System/Volumes/Data` | 16777231 | disk3s1 | disk3 | 529281676 |
| `/System/Volumes/Preboot` | 16777232 | disk3s4 | disk3 | 529281676 |

Both info records reported `WritableVolume = true` and `APFSContainerFree = 541984419840` bytes at the time of those queries. The **container reference**, not numerical equality, establishes sharing. A device-ID key would give the peak calculator two independent budgets. Conversely, using container free bytes alone would not enforce a quota on one member. The local `diskutil(8)` manual describes both limits and the effect of reserves (APFS Objects); `diskutil apfs list -plist` actually reported `CapacityQuota` and `CapacityReserve` of zero for these members. That is not a test with nonzero quotas, nor proof that an arbitrary destination is unrestricted.

The temporary fixture was `/private/tmp/block-pool-observation.sb0e2e6C`. `stat -L -f 'path=%N dev=%d ino=%i'` found device 16777231 on `a` and `b`, with distinct inodes 58592322 and 58592323. `/tmp/block-pool-observation.sb0e2e6C/a` reached inode 58592322. `df -k` returned 529281684 KiB available on all three. `stat -L` on `a/prospective/game` exited 1, “No such file or directory”; on `/dev/null/child` it exited 1, “Not a directory”. The prospective suffix was never created, and the temporary directories were removed. These are OS observations, **not tests of a Rust ancestor resolver**.

## Where the proof stops

- Read `task-4-recovery-contract.md`, `task-4-source-capacity-contract.md`, `task-4-volume-peak-gate.md`, `batch/capacity.rs`, the relocation `storage.rs::apply`/`check_capacity` path, root `AGENTS.md`, workspace and launcher Cargo manifests, and checked the lockfile. `capacity.rs` trusts its caller's pool assignments. Relocation charges canonical ancestor **paths** and calls `fs2::available_space`; it does not establish an equivalence relation on free-space pools.
- Locked `fs2 0.4.3`, `src/unix.rs::statvfs`, returns `f_frsize * f_bavail` for available bytes; its result does not expose a backing container or quota policy. Locked Unix `rustix 1.1.5` offers handle-based `fstatfs`/`fstatvfs`. Darwin `statfs(2)` documents a filesystem ID and blocks available to a non-superuser, not a container reference or a proof that all applicable quotas are absent. `getattrlist(2)` describes separate volume quota/reserved-size attributes. No safe binding providing the full identity and headroom proof was established in the launcher's dependencies; workspace lints forbid unsafe code.
- The native read-only `diskutil` plist interface provides useful **additional** evidence. `diskutil info -plist /private/tmp`, however, returned an error plist (“Could not find disk”), whereas querying the Data mountpoint succeeded. A production probe would need to bind the opened ancestor to a mounted volume, obtain consistent container/member and backing information, bound its subprocesses and output, and reject missing/ambiguous evidence. Reading a zero quota on this host does not settle that support contract.
- A single fabricated pool with the minimum of path samples avoids splitting a pool but cannot repair a sample that omits an applicable quota. Rejecting mixed device IDs alone also does not establish quota headroom. On Windows `fs2` resolves a volume root and computes free/available bytes from `GetDiskFreeSpaceW`; neither that root nor `same-file` proves independent backing pools. No Windows or Linux run or positive support claim.

**Decision requested:** permit a macOS-native probe for an intentionally narrow first case: one verified local, physically backed APFS container, with unknown backing, limits, quotas or reserves rejected rather than estimated. Require evidence that applicable limits are absent or accounted for; fail closed otherwise. If supporting quota-limited members is required instead, specify how to enforce both the container-wide peak and each member's remaining quota. A single container value is not both checks. Do not wire either approach before independent review.

## Scope and cleanup

No sampler, binary, source copy, arithmetic test, Cargo invocation, stage, commit, extra checkout or remote access. The prior peak gate tested injected arithmetic; nothing here reserves bytes, demonstrates future write success, or accepts importer integration. `shasum -a 256 -c` passed all 22 reviewed paths before and after the host probes; the manifest hash remained `2255ed2831dd452729e6223c9d0d5e497f766cb76a28077f45768d287f03d82a`. Peak and budget owner hashes matched the preceding gate. `GIT_MASTER=1 git diff --staged --stat` emitted nothing. This receipt is the only checkout write by this task.

Task-owned `/usr/bin/caffeinate -i -t 1200`, PID 73430, held `PreventUserIdleSystemSleep`. After release, `/bin/ps -p 73430 -o pid=,command=` exited 1 with no row; `/usr/bin/pmset -g assertions` exited 0 with no `pid 73430(` entry.
