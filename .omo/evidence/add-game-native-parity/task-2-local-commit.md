# Row 2 local commit receipt

Date: 2026-11-27

Committed only the reviewed row-2 implementation from the existing Block checkout.

- Branch: `main`
- Commit: `4b3b845fc7da39ed162ef666538d3b10784df395`
- Subject: `Define import review data and source identity`
- Parent: `97f62126e1513c2399c0ab9224a63db456d20f25`
- Attribution: exactly one `Co-authored-by: sisyphus-dev-ai <sisyphus-dev-ai@users.noreply.github.com>`
- Scope: the exact 21 checkout-relative paths listed in `task-2-reviewed-manifest.sha256`
- Index after commit: empty

## Content and scope checks

The reviewer supplement documents that the manifest is an ordered listing reconstruction, not the recovered original `source.sha`. Its listing SHA-256 was verified against the gate's recorded aggregate:

`3f7036b93bc385d77c4e55cc51c9a3cce0741d8323b2f40f297b3cfe21648261`

The documented `shasum -a 256 -c` check passed for all 21 working-tree files. Before commit, every staged blob was independently read from the index with `git show :<path>` and its SHA-256 matched the corresponding manifest entry. The sorted staged path set equaled the 21 manifest paths. The staged binary diff SHA-256 was `728a3435a9c1265219bdb6f067fffd2627b7b3d470f0d326aacfcd044102674a`. `GIT_MASTER=1 git diff --cached --check` passed.

After commit, the parent, subject, complete name-status path list, and sole attribution trailer were verified. The committed path set exactly equals the manifest path set; the index is empty. The unrelated dirty tracked and untracked work remains in the checkout, including `add-game-prototype.html`; none was staged or changed by this commit.

## Limits and cleanup

The manifest reconstruction matches the gate's recorded aggregate, but is not the removed original `source.sha`; no independent comparison to that deleted temporary file was possible. Its per-file checksums and all staged blob checks passed. The focused launcher tests, build, Clippy, formatting and independent behavior matrix are the results recorded in `task-2-reentry-gate.md`; they were not rerun for this commit-only operation. No remote access, push, PR, release, history rewrite, extra checkout, product edit or cleanup of unrelated work was performed.
