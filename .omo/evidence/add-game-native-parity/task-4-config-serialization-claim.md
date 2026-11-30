# Ordinary settings and catalog writes — blocked before implementation

November 28, 2026. No product or test edits. The retained-shared-lease reopen invariant is unresolved, not a Row 4 acceptance. This receipt is the only file added by this task.

## Why lock plumbing alone is insufficient

`crates/block-ui/src/setup/setup_storage.rs:109` returns the validated path *after* persistence. Its two production callers run on the GPUI thread, and both consume the result immediately:

- `lib.rs:788` calls `begin_first_run` during view construction. If no explicit library exists, `setup/first_run.rs:168` saves the automatic choice, records a notice on failure, then sets the parent and starts discovery. The constructor can subsequently give a language-initialization notice precedence. A late save completion is not interchangeable with this ordering.
- `setup/library_location.rs:221–271` checks the current draft and scope. Success updates the generated directory, clears the draft and marks the scope saved; failure retains the draft and returns `false`. `games/game_wizard.rs:1790` uses that boolean **before** rereading the directory and dispatching creation. `games/modpack_import.rs:1376` uses it **before** allocating the install request, setting `Installing`, or dispatching the worker. The asynchronous directory picker chooses a draft; it does not own confirmation.

The needed mutex is `catalog.lock`. `catalog/storage.rs::transaction` uses `game_directory::open_lock` (path check, nontruncating open, current-file check against the descriptor) and blocking `lock_exclusive` before reading the table. It holds the lock across the operation, validation, section replacement and synced publication. This is not a bounded wait: for example, `register_existing` calls `candidate.verify_review` inside the transaction. Name-only `save_instance` goes through `save_configuration` and needs no game-directory lock. Managed creation, registration, deletion, target updates, pack completion and verification also use the transaction. `snapshot` takes the catalog lock without a storage lease; `published_snapshot` only reads.

Adding the same blocking lock at `Locations::save` or `save_game_parent` would put that wait on the UI thread. A try-lock or deadline would instead turn legitimate contention into a first-run notice or a rejected confirmation. Starting a worker inside the synchronous helper cannot fix this: joining still waits on the UI thread, and returning success early lets dependent work run before persistence. Preserving availability requires an off-thread save **and** UI-owned completion for startup, game confirmation and pack confirmation. That completion must distinguish the pending draft from a later choice and must not dispatch a submission twice. It exceeds the authorized lock-plumbing scope.

## Storage ownership that must remain unchanged

`persistence/storage.rs::acquire` takes shared `storage.lock`, checks journal phase, then loads and validates locations. A `Library` retains `StorageUse`; session startup also takes shared storage. Upgrading ordinary saves to exclusive mode would make a retained reader a blocker. Today the setup saver holds shared storage while `Locations::save` calls `config::update`, which loads the table and replaces it without the catalog mutex. The synced temp-file replacement prevents partial documents, not lost section edits.

`apply` already owns exclusive storage before its brief catalog snapshot. Its no-tree save, document rebase and backup, final storage switch, and failure rollback run under that outer ownership. `recover` takes exclusive storage only for an unfinished switch; rollback restores backed-up bytes then saves the prior locations. `finish_cleanup` takes exclusive storage for cleanup; first namespace creation takes exclusive storage before its snapshot. None needs to reacquire shared storage or hold the document mutex throughout migration. No change was made to these paths.

## Evidence and limits

Source trace only. No Cargo command, test selector, build, app or contention fixture was run. No successful concurrent reopen is claimed. No Git operation, other checkout, network access, remote host, child task, plan or ledger change.

The JS `tool.monitor` started bounded `/usr/bin/caffeinate -i -t 600` as PID 99508 (`bash_1`). `pmset -g assertions` showed `PreventUserIdleSystemSleep` for that PID. After terminating that session, `/bin/ps -p 99508 -o pid=` exited 1 with no row; `/usr/bin/pmset -g assertions` exited 0 with no assertion for PID 99508.
