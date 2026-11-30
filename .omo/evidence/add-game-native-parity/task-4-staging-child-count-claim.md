# Row 4 — private staging child-count guard

The Unix file-size regression previously accepted the exit status alone. An exact libtest filter can match no tests and still exit successfully, leaving the staging assertions unexecuted. The parent now passes its current libtest thread name under `--exact` instead of reconstructing the name, captures child output, and requires all three signals: successful exit, `running 1 test`, and a final non-empty stdout line reporting one pass and zero failures, ignored tests, or measured tests. A mismatch reports status and both output streams. The existing confirmation-write regression supplied the harness convention; it was not changed.

The shell still applies `ulimit -f 8` and ignores `SIGXFSZ` only in the child. The compressed fixture and the assertions for `FileTooLarge`, partial-tree disposal, the prior stage, and unchanged source bytes are unchanged. No production code or shared helper changed.

## Verification

- **Bounded preflight, passed (in memory only).** Six representative output/status cases: accepted the complete one-test pass; rejected zero matches with exit 0, one match with no summary and exit 0, a nonterminal pass summary, a pass summary without a match-count line, and nonzero exit despite passing-looking stdout. The old exit-only rule accepted the zero-match and missing-summary cases. No simulation test was retained.
- **Source audit:** the delta is confined to the parent wrapper of the existing staging regression; the child fixture and assertions are byte-for-byte unchanged.
- **Exact Rust runtime test: not run.** The exact authorized masked-offline command was not supplied or identifiable in the scoped receipts. No substitute command or denial retry, monitor run, inhibitor, or scratch allocation was started. The patch tool's LSP diagnostics timed out; no compiler or formatter verdict is claimed.

This is test-only maintenance, not fresh `EFBIG` runtime evidence, `ENOSPC` evidence, production acceptance, or Row 4 closure.
