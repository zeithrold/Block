# Row 4: bounded regular-file copy — implementation claim

November 28, 2026 · macOS arm64 · **unwired; independent gate pending**. Only product addition: `crates/block-launcher/src/modpack/batch/copy.rs`, SHA-256 `9eb7117953cf1c6f726a20034d722a0d00a1c7bd640ebc0375b423cbb0b6824c`. No change to either import route.

## Caller contract

The future batch writer supplies one accepted **regular-file** projection: its validated host destination under a stable launcher-private stage, already-created parent, exact length charged to that item and selection, optional established uncompressed `Sha256Digest`, cancellation token, and the full member reader from the immutable admitted snapshot. The path is not an archive name or source locator. Source selection, allowed categories, private-name exclusions (including `.block-copy-*`), collisions, quota, space rechecks, and scheduling each charged destination only once remain caller obligations. The write neither proves those preconditions nor opens a source path. A wrapper that hides terminal read errors or supplies its own EOF at the expected length is **not** an admissible reader.

This boundary follows `task-4-recovery-contract.md`, `task-4-source-capacity-contract.md`, `task-4-output-budget-gate.md`, `task-4-operation-header-gate.md`, and root `AGENTS.md` (no nested crate instructions found). `library::create_pack → descriptor::stage → Admitted::extract` is the ordinary route: its overlay extractor can replace a file. Concrete review keys come from `archive/session.rs`; a header is not admission or write authority. `library::prepare_launch → initialize::initialize` seeds guarded game directories from a baseline, not from an archive member. Neither route should call this primitive in this slice. `archive::intake::hash_copy` writes all input and is private to the archive owner; it cannot impose a pre-write bound by checking its returned count. No second projector, normalizer or import entry point was added.

## What is verified

`Read::take(n)` limits **all bytes eligible for writing**, even if the input is much longer. Every successful write feeds the SHA-256 calculation. Premature EOF rejects; exhaustion of `take` is *not* accepted as EOF. A one-byte read on the original reader must report clean EOF, including for `n = 0`; a sentinel byte is never written. If a preview digest exists it must match. Thus successful return means exactly the projected length and supplies the actual digest, even with no preview. It is not an independent reference hash for an unreviewed payload. No receipt is persisted here.

The file is created with `tempfile_in(destination.parent())`. `sync_all` on the checked file precedes the final cancellation poll, then `persist_noclobber` attempts publication. A cancellation racing **after** that poll need not win. There is no success-to-cancellation conversion after publication. Read/write/sync and persist I/O errors retain their underlying errors; an unsuccessful persist drops the temp owned by its error instead of keeping it alive or unlinking the destination. No directory sweep, rollback, or existence-check-then-rename.

| Retained test (real file operations in disposable directories) | Observation |
|---|---|
| Exact content, with and without preview | Both outputs contained `abc`; each returned the known SHA-256 `ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad`. |
| Bad length or digest | For length 3, `ab` yielded `UnexpectedEof`, `abcd` yielded `InvalidData`, and `xyz` with the `abc` digest yielded `InvalidData`. Directory empty after each. |
| Error at the real end | Standard `repeat/take/chain` reader with a terminal `InvalidData("reader trailer")` at 0 and 90,000 bytes: the original message was returned, including after multiple buffers; no landing or temporary file remained. |
| Cancel before publication | At the terminal read, the validated name did not exist, the private sibling held exactly `abc`, and the reader cancelled. Returned cancellation; only the independent prior file remained and its bytes were `retained`. No timers. |
| Existing destination | Real `AlreadyExists`; original bytes `retained`; one directory entry, not a replacement, deletion, or lingering temp. |

## Offline replay

`rustc 1.99.0 (b940084d7 2026-09-28)`; `Cargo.lock` SHA-256 `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1`. Used all 27 unique cached rlib matches from `target/debug/.fingerprint/block-launcher-c9b76f06690073ff/test-lib-block_launcher.json` (SHA-256 `8cb7a2259d1cc8cc44ab2c8df22029a5557c9c43f58b69989090751e7ff4a28d`). No Cargo resolution/build. Run from the existing checkout root; the equivalent recipe below creates only a disposable binary. Both module roots are composed in memory; Rust loads `copy.rs`, `budget.rs`, and other owners directly from their actual locations.

```sh
python3 - <<'PY'
from pathlib import Path
import json, os, subprocess, tempfile
r = Path.cwd()
s = r / 'crates/block-launcher/src'
t = r / 'target/debug'
f = t / '.fingerprint/block-launcher-c9b76f06690073ff/test-lib-block_launcher.json'
args = ['rustc', '--test', '--edition=2024', '-D', 'warnings', '-C', 'debuginfo=0',
        '-L', f'dependency={t}/deps']
for _, name, _, n in json.loads(f.read_text())['deps']:
    matches = [t/'deps'/f'lib{name}-{p.parent.name.rsplit("-",1)[1]}.rlib'
               for p in f.parent.parent.glob(f'*/lib-{name}')
               if p.read_text().strip() == n.to_bytes(8,'little').hex()]
    lib, = [p for p in matches if p.is_file()]
    args += ['--extern', f'{name}={lib}']
module = ('#[path="modpack"] pub mod modpack {\n' + (s/'modpack/mod.rs').read_text()
          + '\nmod batch { mod budget; mod copy; }\n}')
glue = (s/'lib.rs').read_text().replace('pub mod modpack;', module)
with tempfile.TemporaryDirectory(prefix='block-row4-copy-') as d:
    env = dict(os.environ, TMPDIR=d, CARGO_MANIFEST_DIR=str(s.parent), CARGO_PKG_VERSION='0.1.0')
    exe = str(Path(d)/'tests')
    subprocess.run(args + ['-o', exe, '-'], cwd=s, env=env, input=glue.encode(), check=True)
    out = subprocess.check_output([exe,'modpack::batch::copy::tests::','--test-threads=1'], env=env, text=True)
    print(out)
    assert '5 passed; 0 failed' in out
PY
rustfmt --edition 2024 --check crates/block-launcher/src/modpack/batch/copy.rs
```

Run result: **5 passed, 0 failed, 309 filtered**; compiler warnings denied. Stdin SHA-256 `a3e71181693a034797173a3ccdea2ff574c30d9881ba3c13d385903800a4f817`; observed binary SHA-256 `65bfb4dc2066c526d67f340abb4677deb00684192d0f8accecce68c6f61e1c23`. Scoped rustfmt and programming skill `scripts/rust/check-no-excuse-rules.sh` and `scripts/typescript/check-test-junk.ts` passed; 167 source lines by the supplied counting rule. Editor diagnostics timed out; the compiler succeeded. No workspace suite or mutation run. The five tests guard separate failure modes of this owner, with no test-only production hook. Its absence from ordinary Cargo test discovery is intentional.

Verified all 22 `task-3-target-evidence-reviewed-manifest.sha256` paths before editing and after testing (manifest SHA-256 `2255ed2831dd452729e6223c9d0d5e497f766cb76a28077f45768d287f03d82a`); `budget.rs`, `capacity.rs`, `operation.rs` hashes also unchanged. Task root `block-row4-copy-leorqhf8` held only `tests` after fixture teardown; binary unlinked, empty root removed and absence verified. Bounded `/usr/bin/caffeinate -i -t 1200` observed at PID 77547; released only its own session. `/bin/ps -p 77547 -o pid=,command=` then returned 1/no row. No network, Git operation, extra checkout, archive, app, user data or filesystem-capacity probe.

**Visibility limits:** `tempfile` 3.27.0 documents no overwrite, not universally atomic removal of the private name. Its local Unix source has a no-replace rename and a hard-link/unlink fallback; a crash or unlink failure can leave a private link. No syscall tracing, hostile namespace changes, ENOSPC injection, parent-directory sync or power-loss testing. No full archive verification, directory publication, sibling installation, capacity reservation, catalog insertion or restart claim. Row 4 remains open.
