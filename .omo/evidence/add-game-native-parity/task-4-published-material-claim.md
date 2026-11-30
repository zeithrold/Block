# Row 4 — projected material integrity checkpoint

November 28, 2026. Implementation claim for a later independent gate, not Row 4 acceptance.

## Trust boundary

The offered tree and any sidecar can provide evidence, not authority. The test supplies exact operation UUID, item UUID and candidate key (whole ZIP SHA-256, exact root and document) from outside the tree. A fresh in-memory confirmation supplies the identity mapping, and the expected sizes and SHA-256 values come from synthetic fixture payloads, not from the stage's returned digests or the observed files. The offered binding is compared against that trusted input; a match does not authenticate a sidecar or authorize publication, first insertion, recovery, or adoption. No header is published and no new record or serialization is introduced.

The private verifier reads only the disposable projected root, not the archive or a game directory. It requires the exact expected relative spelling and kind for every observed entry, including implicit ancestors and explicit empty directories; a missing entry or any extra entry fails. The expected map uses the existing portable-path validator and single-item budget (100,000 entries including directories, 2 GiB of regular payload). It walks only expected directories, stops on an unexpected entry, checks actual file length and SHA-256, and reads at most the trusted per-file length plus one sentinel byte using the existing cancellable streaming helper. No sidecar is read or exempted from the exact-set check. The only prior source edit is a test-only child declaration in the existing staging module.

This is not a shared closed-set API. A production caller would first need an approved owner for the private expected manifest and immutable operation/item/key binding, a storage-generation/location lease derived from trusted storage, and exclusive item ownership spanning verification and its subsequent use. The projected root and its ancestors must stay stable, privately owned and not writable or replaceable by other actors; path-based inspection is not a race-proof lease or a hardlink ownership proof. Keep mutable played data outside this boundary. Catalog insertion still requires separate live, one-use authority checked under the catalog transaction and revocable by deletion. No storage ownership, locking, relocation, persistence or durability contract was selected here.

## Observable checks

| Test | Witness |
|---|---|
| `real_stage_matches_independent_fixture_material` | Actual session admission and private staging from a synthetic two-candidate Plain ZIP; the source temp file is dropped before verification. The real stage matches independent fixture lengths, digests and the closed set including `resourcepacks/`. |
| `identical_bytes_do_not_substitute_for_the_exact_item_candidate_or_operation` | The same intact stage is rejected when the expected sibling item UUID, sibling candidate key or operation UUID changes independently. |
| `immutable_trees_with_added_missing_or_changed_material_are_rejected` | Fresh stages are edited before the read-only check: missing ordinary file, missing empty directory, extra ordinary file, shorter save, and equal-length `spring` → `autumn` edit. Each returns its specific rejection. |

The tests exercise distinct verifier behavior not covered by the previous stage-writer tests, using real files and no production seam. Inverting the digest result made the valid-stage test fail; a second mutation bypassing identity and the save digest guard made both rejection tests fail because they accepted the changed fixtures. Restored the verifier byte-for-byte and reran green. Scoped rustfmt, Rust no-excuse and test-junk checks passed. No oversized new file or carried code smell; the editor LSP timed out, but fresh Cargo runs compiled both configurations.

On macOS 27.0.1 (26A434), arm64, rustc/Cargo 1.99.0, with a fresh task-owned `CARGO_TARGET_DIR`, `TMPDIR`, `CARGO_NET_OFFLINE=true` and `CARGO_PROFILE_TEST_DEBUG=0`:

```sh
cargo check --locked --offline -p block-launcher --lib
cargo clippy --locked --offline -p block-launcher --lib -- -D warnings
t() { cargo test --locked --offline -p block-launcher --lib "$@"; }
t modpack::archive::session::staging:: -- --nocapture
t modpack::batch::
t modpack::archive::tests::versions::
t library::pack_tests::legacy_plain_retry_uses_original_staged_bytes_only -- --exact
```

All passed: **42 tests** (6 staging, 24 batch, 11 archive-version, 1 legacy; the staging size-limit child ran one test, not counted twice). Normal check and Clippy dep-info did not include either new file; test dep-info included both. Final test executable SHA-256: `3f79e5f12748bc76fed3c9d73bb1083c18bd063ecf5d401002f2b921be21ccf4`. No full workspace, cross-platform, malformed archive, external race, actual player data, or recovery acceptance claim.

## Exact scope and reverse lineage

Paths relative to `crates/block-launcher/src/modpack/archive/session/`; LOC excludes blank and comment lines and leading hash attributes per the skill's checker.

| Path | Before SHA-256 | After SHA-256 | LOC |
|---|---|---|---:|
| `staging.rs` | `19ec551d12f7df4e008111903811e90501835a990fbbeacfd97b7dbe3e23982f` | `e726ce60c01f0785f04399f19d97e06a4974a9b255b8b7e222dd4ca844ee4db8` | 83 |
| `staging/published_material.rs` | new | `c658e836454672c88f4fa6adaf1a54c62386527f7b1e9b51ae1f090bba50f146` | 151 |
| `staging/published_material/tests.rs` | new | `19803c562ff46aeb28e98a3bc046dc3c9f7e293946401b149a31c14f28b02f09` | 177 |

Omit the two added paths from a predecessor view and reverse the one changed path with the exact delta below (LF, final newline, SHA-256 `96846c1dadc070b8d5444db3ea147ef9806b1aae4b2f230d1b367a171dc46982`).

```diff
--- a/crates/block-launcher/src/modpack/archive/session/staging.rs
+++ b/crates/block-launcher/src/modpack/archive/session/staging.rs
@@ -89,6 +89,4 @@
     }
 }
 
-#[cfg(test)]
-mod published_material;
 mod tests;
```

Replayed in memory only: current reverse (1 file/1 hunk), then `task-4-catalog-fence-reverse.patch` (3/4, `8f1836a2fdd314898c26abb0414e2aef0cc31025e4e0299d3a8ba23ab99dedea`), `task-4-private-staging-reverse.patch` (3/4, `23919637d532447941c08db1f590acd63305a33ed3bf83ba9d5f6f071033833f`), `task-4-production-review-reverse.patch` (12/34, `67719da6bb7c7cf51b7ff35f4c68b953d868070d85c7a670125ac7acb2da650a`), and `task-4-projection-integration-reverse.patch` (4/4, `f24fb0aaf0253e7cda6c0ecc8dbffde9101e0b24ca98df7953e3fd06d09efea2`). The catalog-fence reverse restores the operation module visibility expected by the private-staging delta. Checked exact hunk bytes/offsets/counts and all 22 Row 3 manifest hashes (`2255ed2831dd452729e6223c9d0d5e497f766cb76a28077f45768d287f03d82a`). No predecessor source was written to disk.

Read the full recovery contract (`f82353de68fa627b66e7957faa2173a53f987bc02545fc4cc5f5dcc961719342`) and private-staging gate (`4977331c18218c0e7017e7b595e9da9efcbb58a55c21be1c4d03ade6db381843`), and traced real session staging, projection inventory, item budget, portable paths and operation header. `Cargo.lock` remains `bc8a4f8829837f849cb66700436d45a916df9816a9b7a21459d13bbbfaf926e1`. The existing dirty `main` checkout remained at `4b3b845fc7da39ed162ef666538d3b10784df395`; staged diff was empty before and after. No Git writes, remotes, or extra checkout.

**Teardown:** owned `/usr/bin/caffeinate -i -t 1800` PID 37514 held `PreventUserIdleSystemSleep`; after TERM, `ps` exited 1 with no row and `pmset -g assertions` had no matching assertion. The private fixture directory was empty after tests; removed `/private/tmp/block-published-material-nb3mab0j` and verified it absent.
