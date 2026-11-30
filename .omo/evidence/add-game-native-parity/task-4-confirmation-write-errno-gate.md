# Row 4 — independent confirmation write errno gate

**PASS for the focused source and runtime claim. Row 4 remains open.**
November 28, 2026 · macOS arm64 · existing checkout, cached offline `rustc`.

## Source and authority

Reversing exactly one occurrence of `temp.as_file_mut().write_all(&self.encoded)?;`
to `temp.write_all(&self.encoded)?;` in memory reproduces the pinned preimage
SHA-256 for the whole of `crates/block-launcher/src/modpack/batch/operation.rs`.
At line 147 the receiver alone changes. The same `NamedTempFile` owns the
temporary path, the same frozen bytes are written, and `sync_all` still
precedes `persist_noclobber`. No header schema, canonical encoding, validation,
reopen behavior, fixture wiring or insertion authority changes in this delta.

The locked `tempfile` 3.27.0 source (`src/file/mod.rs:1030–1034`,
`src/error.rs`) confirms that `NamedTempFile::write_all` decorates the
underlying failure with a new `io::Error` of the same kind but with no raw OS
code. `PathError::source` delegates to the original error's `source()` instead
of exposing the original error. `as_file_mut()` returns the owned `File` by
mutable reference without changing `TempPath` drop cleanup.

`modpack/batch.rs` and `catalog/storage.rs` gate the operation and fence under
`cfg(test)`. The fence's `confirm` holds the storage lease and issues separate
owner bindings and first-insert permissions before publication; membership
checks them separately after `Header::reopen`. Reopen returns a record, not a
confirmation or a grant to insert or reissue permissions. The observer called
`Confirmation::publish` directly to isolate the header write from these
earlier fixture writes.

## Independent runtime witness

Used the established bounded-copy stdin lane. Fresh stdin Rust prologues embed
the current checkout's `lib.rs`, `modpack/mod.rs`, `batch.rs`, and operation
owner; only stdin module declarations needed to host the observer were
expanded, while other modules resolved to the existing checkout. The actual
owner bytes were used verbatim, plus the disposable observer. The red
executable differed in the one receiver restored to the hash-verified
preimage. Both compiles exited **0** with `rustc --test --edition=2024 -D
warnings -C debuginfo=0`, launcher `src` as working directory, package metadata
for `env!`, and 27 cached `--extern` rlibs uniquely matched by the launcher test
fingerprint. Compiler: `rustc 1.99.0 (b940084d7 2026-09-28)`,
`aarch64-apple-darwin`. No Cargo resolution or dependency rebuild.

The parent prepared the private namespace and its `prior` sentinel before
launching the exact failure test. Only that child had soft and hard
`RLIMIT_FSIZE=(0,0)` and `SIGXFSZ=SIG_IGN`, checked before exec. In the same
child and namespace, direct `File::write_all` tried exactly the nonempty frozen
bytes and returned `(FileTooLarge, Some(27))` with the control file at zero
bytes. The test removed the control file and called the actual publish
function with that confirmation. With the returned error still alive, it
asserted `NotFound` for the requested header, enumerated the namespace to
confirm `prior` was the only entry (no temp), and checked its original bytes.
It then compared the downcast `io::Error` links in `anyhow::Error::chain()`
against the direct control, without parsing error text.

Each invocation used `--exact --nocapture --test-threads=1`. All four had
0 ignored, 0 measured, and 353 filtered out.

| Exact test (under `modpack::batch::operation::`) | Evidence | Passed / failed | Exit |
|---|---|---:|---:|
| `independent_errno_gate::preserves_direct_errno_without_publishing` (pinned preimage) | No header or temp; sentinel intact; chain `[(FileTooLarge, None)]`. Failed on raw errno equality. | 0 / 1 | 101 |
| `independent_errno_gate::preserves_direct_errno_without_publishing` (actual) | No header or temp; sentinel intact; chain `[(FileTooLarge, Some(27))]` equals direct control. | 1 / 0 | 0 |
| `independent_errno_gate::publishes_frozen_bytes_and_reopens` (actual, ordinary child) | Published all 530 frozen bytes exactly; reopened the requested ID with matching header contents; no temp. | 1 / 0 | 0 |
| `tests::foreign_header_survives_confirmation_publication` (actual, ordinary child) | Unmodified owner test: conflict rejected and original foreign bytes preserved. | 1 / 0 | 0 |

## Identity and teardown

| Artifact | SHA-256 |
|---|---|
| Owner preimage (one receiver reversal, in memory) | `143ac88005a1050380eee55c9fcc2dc97377ffa2b8075eaece142a473f047970` |
| Actual owner | `d9e747075a81a005766131a6ccb83fdbfdede628287c93a95deec82150c25b15` |
| `Cargo.lock` | `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1` |
| Cached launcher `test-lib-block_launcher.json` fingerprint | `8cb7a2259d1cc8cc44ab2c8df22029a5557c9c43f58b69989090751e7ff4a28d` |
| Cached `libtempfile-c7fac4cb4654cb8b.rlib` | `d21cec3b43f9a4746a12fad11274acc34a45518f5fb580b28ff8fb438f3a5972` |
| Preimage stdin / executable | `d87f981ecad3e155347e0445f53b22de10f11f4e10ff2fdbaf0c56f8ccd956f0` / `4c2eff3161524aa8c3b970e6f285ab3fdf1f4a8f6f8c8165d35a0ff831a35ff7` |
| Actual stdin / executable | `f8c44a33f33e78da33d53d66c6459667811ad2f3e3b053fb8c6877cf4a8b235f` / `bd37c3f28194fb4e799ac17d0bfb0aa50e4c0ed3bf044308448f53188ecf4a2c` |

Both launches used the actual JS `tool.monitor` binding. The first harness
compile exited 1 on nested module lookup (`E0583`), before any tests; only
stdin path glue was corrected, in the same lane. The completed monitor
(`mon_NQ8TS3TCTMP3CV73`) exited 0, verified its disposable root absent and
rechecked that the owner, lock and fingerprint hashes had not changed. Both
attempts held an owned bounded `caffeinate -i -t 190` inhibitor (PIDs 94707
and 94730). `ps` and `pmset -g assertions` showed each before use; after
termination each `ps` returned 1 with no row, and `pmset` returned no
assertion for either owned PID in its respective teardown.

This is **`EFBIG`, not `ENOSPC`**. No disk fill, production writer, staging or
admission flow, catalog permission writes, forced sync or persist failure,
crash or power-loss durability, full suite or platform matrix was tested.
No code or retained test edits, network, remote host, Git, alternate source
tree or real data were used. This receipt is the only checkout write.
