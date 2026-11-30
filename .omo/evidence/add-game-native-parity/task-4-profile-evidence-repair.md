# Task 4 — unwired profile evidence repair

November 28, 2026 · **Repair verified locally; independent re-gate pending.** Only source changed: `crates/block-launcher/src/modpack/batch/profile_evidence.rs`. It remains unwired.

## Decision

`task-4-profile-evidence-gate.md` observed one `Record` for `lastVersionId:1.0` and `lastVersionId:1.00000000000000001`, both with `gameDir:"."`. The locked decoder rounds the decimals before `Record`'s old derived equality sees them. A later matcher cannot recover the discarded second fact.

SC-3 in `task-4-source-capacity-contract.md` requires agreeing **associations** to coalesce; SC-4 explicitly forbids turning an unusable location into shared-root success. Neither requires equality for arbitrary non-string JSON. The earlier implementation claim describes `Value` equality, but was rejected, not a binding acceptance of that behavior. Live `game_import/profiles.rs` is a different reader; `batch/operation.rs::GameSource` represents a decision already made. No production consumer of this decoder was found.

`Record::agrees_with` compares each named field before converting it to a fact. Both fields must agree. Two absences agree; two strings agree only on exact decoded spelling. Thus equal blank strings still have provably equal spellings, but their returned fact is **Unusable**, never text or a fallback. Every pair involving a present non-string is unresolved, including identical nulls, numbers or containers. `ReusedKeyConflict` keeps both fact pairs in slot order; it need not prove that two malformed inputs were different. No number arithmetic, feature change, new parser, dependency or change to fact conversion.

## Reproduction and checks

On macOS 27.0.1 (26A434), arm64, `rustc 1.99.0 (b940084d7 2026-09-28)`, built from stdin with `#[path="<absolute checkout owner>"] mod profile_evidence;`. No copied owner, Cargo resolution or workspace build. Checked each cached `.crate` SHA-256 against `Cargo.lock`, its dep-info source path/version, the rlib's presence, and its little-endian Cargo fingerprint against `block-launcher-c9b76f06690073ff/test-lib-block_launcher.json`. `serde_json` had only `default,std` enabled.

```sh
# D = checkout target/debug/deps; T = owned private directory; stdin as above
export CARGO_NET_OFFLINE=true TMPDIR="$T"
rustc --edition=2024 --test -D warnings -C debuginfo=0 -L "dependency=$D" \
  --extern "serde=$D/libserde-bdc79566bc6b032d.rlib" \
  --extern "serde_json=$D/libserde_json-f57aceee1db70d0e.rlib" \
  --extern "sha2=$D/libsha2-6c68fb2e2b4260f3.rlib" -o "$T/green" -
"$T/green" --test-threads=1
rustfmt --edition 2024 --check crates/block-launcher/src/modpack/batch/profile_evidence.rs
```

| Actual source under test (serde 1.0.229, serde_json 1.0.154, sha2 0.10.9) | Result |
|---|---|
| Original `2fd70bb2ce8ae15f79b57bfbb303f68ca425fa3f52e6dbb9c465189d36357e81` | Original four tests passed. |
| Test-only edit `85c8f5b19aa23e823e4b7ec70bf5937a7a4d35c4ba90caf6b03b7781e022543c` | **3 passed, 1 failed** (exit 101). Only `reused_key_compares_only_relevant_facts_and_keeps_both_sides` failed, at its new decimal-pair assertion, after the escape-equivalent agreement and ordinary conflict controls passed. |
| Repaired `f8d7be53fa57d175ca11407c27967f5b4125f969a5355cd6b6fe6e134de4c79f` | **4 passed, 0 failed**, exit 0. The decimals yielded one conflict with two unusable versions and two exact `.` directory facts. The escape-equivalent `A` / `\u0041` still yielded one record. Final scoped rustfmt check passed. |
| Additional disposable parent-scope test on repaired owner | **1 passed**, 4 filtered. Identical null, number, boolean, object or array directories each preserved both unusable directories and both `" A"` version facts. Absent vs non-string stayed distinct; two absent directories agreed; `" A"` differed from `"A"`. |

Red/green executable SHA-256: `aa4114b7d277de09bae915671539d1e72b7909bde9351602615dca4e8d4e6d3a` / `e1407589f2c3b8aa4fab59b7673f6756021cadf0328bbdea33b102ef6206c062`. Editor diagnostics timed out; the actual compiler denied warnings. The retained regression extends a real decoder test, with no new seam. Size exception: 262 nonblank/noncomment lines including adjacent tests; a sibling test module would violate this repair's one-source-file scope. Split the tests before further growth when authorized.

## Preservation and teardown

Before editing the owner and after testing, all **22 distinct protected paths** matched `task-3-target-evidence-reviewed-manifest.sha256`; final `shasum -a 256 -c` printed 22 `OK` results. The manifest SHA-256 was `2255ed2831dd452729e6223c9d0d5e497f766cb76a28077f45768d287f03d82a`. Live `game_import/profiles.rs`, the lock, and the launcher fingerprint JSON also matched the prior gate both times. The four other batch owners matched before and after:

| Owner | SHA-256 |
|---|---|
| `operation.rs` | `0c25f56e3621ea90e11e167ffe50bbf8dddaf44ab116f37ab7cbf19f59abba39` |
| `budget.rs` | `8543ac9bb226c0220a4488b55663f47c30d01eac6141f8a263adafa5d78b3b23` |
| `capacity.rs` | `ff5e46015e1d468e247353e84b35b72eaa00e822fa6a92935c44d9f9631204e4` |
| `copy.rs` | `45d5cb298554881874dc0c755a8685e595ffee0b4b177e34e4c60a223a0c512a` |

Removed only `base`, `red`, `green`, `controls` and their empty directory `/private/tmp/row4-profile-repair-fsftwggq`; verified directory absent. Released the owned `caffeinate -i -t 900`, PID 82444, after observing `PreventUserIdleSystemSleep`. Final `ps -p 82444 -o pid=,command=` returned 1/no row; `pmset -g assertions` returned 0/no assertion for that PID. No Git, remote, separate checkout, user game files or exploit work. No claim about archive admission, row selection, import, GUI or other hosts.
