# Row 4 — confirmation write errno preservation

November 28, 2026 · macOS ARM64 · Local preparation only. Row 4 remains open.

## Cause and fix

`Confirmation::freeze` encodes the canonical header once. The test-only catalog
fence issues separate insertion permissions before consuming the confirmation in
`publish`; `Header::reopen` reads a published record, not a publishing capability.
The observer calls `publish` directly on a private namespace to isolate the header
write from the fence's earlier owner and permission writes.

The locally locked `tempfile` 3.27.0 implements `NamedTempFile::write` by
wrapping the open file's failure with `with_err_path`. That constructs a new
`io::Error` with the original kind but no raw OS code; `PathError::source`
delegates to the inner error's *source* rather than returning the original
error. The original raw error is therefore not recoverable through the exposed
error chain. This is the same mechanism as the bounded-copy repair.

`crates/block-launcher/src/modpack/batch/operation.rs:147` now calls
`temp.as_file_mut().write_all(&self.encoded)`. The same `NamedTempFile` still
owns cleanup. The same frozen bytes, file sync, and `persist_noclobber`
publication order are unchanged. No change to any other write step or caller.

## Bounded observer

Used the bounded-copy receipt's cached offline `rustc --test` lane: the 27
unique cached rlibs matched the existing launcher test fingerprint, including
`libtempfile-c7fac4cb4654cb8b.rlib`. No Cargo resolution or rebuild of
dependencies. Rust `1.99.0 (b940084d7 2026-09-28)`, edition 2024,
`-D warnings -C debuginfo=0`, launcher source as the compile working directory,
actual Cargo package directory and version (`0.1.0`) supplied for `env!` uses.
The actual `lib.rs`, `modpack/mod.rs`, `batch.rs`, and owner were composed as
stdin modules to add only the disposable observer. The green variant changed
only the receiver in memory before the patch; a second green compile used
the patched source directly.

The catalog fence's existing shell pattern (`SIGXFSZ` ignored, `ulimit -f 0`)
applied only to the named observer child. A direct `File::write_all` control
attempted the same nonempty encoded bytes in the same private scratch tree
and stayed at zero bytes. Before the errno comparison, the observer verified
the requested header did not exist, the publication namespace was empty (no
leaked temp), and the pre-existing scratch sibling still held its original
bytes. The error was inspected by downcasting links in `anyhow::Error::chain`,
not by matching the rendered OS message.

| Source | Direct control | Publication error chain | Result |
|---|---|---|---|
| Baseline | `FileTooLarge, Some(27)` | `[(FileTooLarge, None)]` | 1 failed: `publication lost the raw OS error` |
| One-line variant and patched on-disk source | `FileTooLarge, Some(27)` | `[(FileTooLarge, Some(27))]` | 1 passed in each run |

The unrestricted `modpack::batch::operation::tests::` filter passed **2/2**:
the existing foreign-header conflict test kept the original bytes, and the
observer verified successful publication was byte-for-byte equal to the frozen
encoding and reopened as the requested operation. Scoped `rustfmt --check`
and the Rust no-excuse checker passed. The editor diagnostic request timed out;
no LSP result or full workspace run is claimed.

No permanent test was added: the owner already has 245 counted lines and the
isolated process/control fixture would exceed the local 250-line ceiling.
Splitting the module or adding a helper outside the owner would exceed the
requested scope. The existing conflict test alone does not catch errno loss.

| Artifact | SHA-256 |
|---|---|
| Owner before | `143ac88005a1050380eee55c9fcc2dc97377ffa2b8075eaece142a473f047970` |
| Owner after | `d9e747075a81a005766131a6ccb83fdbfdede628287c93a95deec82150c25b15` |
| Cargo.lock | `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1` |
| Cached launcher test fingerprint | `8cb7a2259d1cc8cc44ab2c8df22029a5557c9c43f58b69989090751e7ff4a28d` |

All compiler/test commands used actual `tool.monitor`. An initial observer
command stopped at Python quoting before compilation; the next stopped at
missing Cargo compile-time metadata and released its inhibitor. Both were
corrected in the same lane after exit. Both completed witness runs verified
their scratch directories were absent. Owned inhibitors were terminated and
checked absent via `ps` and `pmset -g assertions` (final run PID 93817).

This establishes `EFBIG`, **not** `ENOSPC`, with no disk fill. It proves neither
sync/rename failure handling nor crash or power-loss durability. No production
writer, staging or admission wiring, or catalog/permission writes were
exercised or added; no real data, network, or Git operations were used.
