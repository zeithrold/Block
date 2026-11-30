# Row 4 profile member intake — unwired, ready for independent review

November 28, 2026, macOS ARM64. This slice adds only `crates/block-launcher/src/modpack/batch/profile_members.rs` and this receipt. It reads profile documents and returns the approved decoder's evidence; it does not select sources, classify candidate game files, or publish output.

## Boundary

The future caller supplies a single borrow containing the already-open concrete Plain ZIP snapshot, its complete validated `archive::Entry` index, and its checked root from one admission. This is a caller precondition, not a new admission or a type-level proof that independently supplied fields share provenance. The owner accepts no offer path and never reopens one. It uses `archive::relative_path` and exact case-sensitive direct names for the two approved slots. An exact explicit directory, or a directory proved by indexed descendants at that exact name, is not absence; unrelated nested or outside-root namesakes do not fill a slot.

Each file is bounded to the indexed length and the inclusive 4 MiB per-member contract before allocation. Chunked exact reads, an extra read requiring clean EOF, and cancellation checks prevent a short read, trailing bytes, or a read error from becoming an absent slot or usable prefix. The decoder receives only the two complete inputs (or proven absence), in launcher/store order. Neither read nor decode failure returns partial evidence. The transport and decoder both enforce the 4 MiB contract because the approved decoder is unchanged and also accepts independent byte slices.

## Verification

- `rustc 1.99.0 (b940084d7 2026-09-28)`, `aarch64-apple-darwin`, `--edition 2024 --test -D warnings -C debuginfo=0`, offline, using cached Cargo test externs and a private `TMPDIR`. All 27 direct extern rlibs matched their recorded launcher test fingerprints; the 26 registry packages' versions and cached `.crate` checksums matched `Cargo.lock`. ZIP was `5.1.1` (`libzip-1c31edc4ab8646c5.rlib`), with no resolver or shared target writes.
- The independent test crate used the actual intake and decoder files by `#[path]`, the actual archive and session bodies with inline module declarations in stdin only, and the remaining launcher modules from the existing source directory. The concurrently incomplete whole-projection fixture was not part of this test crate: the projection-only batch declarations and the session's projection-only test adapter were omitted from stdin, not edited on disk. The first probes failed on stdin module resolution and then on the missing concurrent `batch/projection_tests.rs`; neither is counted. The independent compile passed and relevant checkout hashes were identical before and after compilation. Stdin SHA-256 `32d36dd48eeb55c9ba88f3c186161579219c558f6dc161be4dfca2b15cba66ee`; test binary `19a134169f89392e22fd3f3f793632927edf54540f764c08934be9922337b74c`.
- `modpack::batch::profile_members::tests:: --test-threads=1`: **4 passed, 0 failed**. Ordinary disposable ZIP fixtures exercise exact matches and slot order, case/suffix/nested/outside-root lookalikes, missing vs. explicit/implicit directory, 4 MiB vs. 4 MiB + 1 byte, and a pre-cancelled token. ZIP writer and reader are real; fixture records use the real `Entry` type with data obtained from that same ZIP. `modpack::batch::profile_evidence::tests:: --test-threads=1`: **4 passed, 0 failed**.
- Each retained intake test went red for its targeted regression in a separate stdin-only mutation: reversing decoder slots, skipping an exact directory, allowing the extra byte through intake, and ignoring cancellation. No source mutations were put on disk. `rustfmt --edition 2024 --check` on the new owner passed; the programming skill's `check-test-junk.ts` reported no findings.
- Review: the intake owns the ZIP reads, not JSON or association policy; the snapshot borrow preserves the caller's boundary and there is no test-only production entry. At **216** nonblank/noncomment lines including adjacent tests, the owner is below the limit; move its tests to a sibling before future growth if authorized. No live-route or workspace-wide pass is claimed. A lower-level read failure, a size/EOF mismatch, and mid-read cancellation were checked by code inspection, not by constructing abnormal ZIP payloads.

## Preservation and teardown

All 22 distinct row-3 paths matched their reviewed manifest before this work. After verification **18/22** matched; these are the four observed concurrent differences under `crates/block-launcher/src/modpack/`. Their observed hashes also identify the stable source inputs to the independent probe. No existing owner was edited or reverted by this slice; reverse-delta verification for the concurrent route changes belongs to the integration worker.

| Path | Reviewed SHA-256 | Observed SHA-256 |
|---|---|---|
| `archive.rs` | `1f2b29230eb2a5d90e225e0f117bff011f4ab048e5a5002606f2e0bf4e20b105` | `0516fa1790072f6a995b75f605fe77f770060377197a6ab890e13e9c486a8b71` |
| `archive/session.rs` | `ae5b31371972c8a7c1a2de31aa3403997d42af8e722051eb563c9e2ff4ff741c` | `2e4fe524daa48646039eb6df9ef0682f45c8c840b64bfc73deb7820250d5966c` |
| `mod.rs` | `03f0f40c61a64f86fa141e0750aac4474dd8627a5237d9d384e7f365f7c31ca3` | `8c33ce534a0ea66d3eeccfa4f8d891f3d9b4944d60e64b2af978b9408f18b25c` |
| `plain.rs` | `3e890a6b5f3c3a253cf51231fb4749a064092fda66f9ffb7788a8082a67c33d1` | `2a9ab2f77ae42936035bbc42533739817f6d3794ef90609943016845e3c4d826` |

The pre-existing seven `batch/` files were byte-identical to the captured starting bytes: `budget.rs`, `capacity.rs`, `copy.rs`, `operation.rs`, `profile_evidence.rs`, `source_association.rs`, and `source_association_tests.rs`. Separate concurrent additions observed: `batch.rs`, `batch/projection.rs`, and `batch/projection_tests.rs`; these were not used by the independent probe.

- `profile_members.rs`: `2efb59843f497a83dc84d95b6abdb01cf0f380922ea2834087a49e70611f3e02`; approved `profile_evidence.rs`: `f8d7be53fa57d175ca11407c27967f5b4125f969a5355cd6b6fe6e134de4c79f`.
- Reviewed manifest: `2255ed2831dd452729e6223c9d0d5e497f766cb76a28077f45768d287f03d82a`; unchanged `Cargo.lock`: `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1`; launcher test fingerprint JSON: `8cb7a2259d1cc8cc44ab2c8df22029a5557c9c43f58b69989090751e7ff4a28d`.
- Removed all five task-owned binaries and verified `/private/tmp/row4-profile-members.j2P1wD` absent. The bounded `/usr/bin/caffeinate -i -t 900` PID 86199 held `PreventUserIdleSystemSleep`; sent TERM to that PID only. Final `ps` returned no row and `pmset -g assertions` listed no assertion for that PID.
- Existing checkout only. No network, Git operations, extra checkout, source copies on disk, production wiring, or malformed archive construction.
