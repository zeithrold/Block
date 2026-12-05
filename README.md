# Block

Block is a Minecraft launcher CLI.

## Build

Go 1.26 or later is required. Run `go build .` for a build without app credentials.
Run `just build` to link `MICROSOFT_CLIENT_ID` and `CURSEFORGE_API_KEY` from the
environment or an ignored `.env` file in the repository root. Use simple
`NAME=value` assignments. Values can be quoted, and dollar signs are literal.
Environment variables take precedence. `just test` runs tests and vet.

GitHub Actions tests and builds on Windows, macOS, and Linux. Those jobs upload
binaries without app credentials. A pushed `v*` tag publishes archives for
amd64 and arm64 on each OS plus a `SHA256SUMS` file. The release job reads the two
names above from GitHub Actions Secrets. Embedded values can be extracted from
release binaries. Distribute builds with the CurseForge key within the terms
of Block's key grant.

## Accounts

```text
block auth add offline <name>
block auth add microsoft [--device-code]
block auth list [--json]
block auth use [<account>]
block auth status [--json]
block auth remove <account> [--yes]
```

An account selector can be the ID from `auth list` or an unambiguous name.
The first added account becomes the default. Removing the default clears the
selection. Without an argument, `auth use` opens a picker on an interactive
terminal. `auth status` reports local credential state.

The Microsoft app registration needs the desktop redirect
`http://localhost/block/callback` and public-client support for device-code
login. On Linux, persistent sign-in requires an available desktop Secret
Service in the user's session. A changed Microsoft Client ID requires signing
in again. The refreshed account replaces the saved credentials for that player.

## CurseForge

```text
block curseforge search <query> [--limit 20] [--json]
block curseforge download <project-id> <file-id> --output <path>
```

Downloads use the URL returned by CurseForge. The destination directory must
already exist. Existing files are preserved.
