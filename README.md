# Block

Block is a Minecraft launcher CLI.

## Build

Go 1.26 or later is required. Run `go build ./cmd/block-cli` for a local build.
With the project tools installed via `mise install`, `mise exec -- just build`
runs the same build with `-trimpath`. The local build recipe leaves app
credentials empty. `mise exec -- just test` runs tests and vet, and
`mise exec -- just lint` checks Go and GitHub Actions.

GitHub Actions lints the project and tests and builds on Windows, macOS, and
Linux. Those jobs upload binaries without app credentials. A pushed `v*` tag
cross-compiles amd64 and arm64 archives for each OS and publishes them with
`SHA256SUMS`. The release job links `MICROSOFT_CLIENT_ID` and `CURSEFORGE_API_KEY`
from GitHub Actions Secrets. Embedded values can be extracted from release
binaries. Distribute builds with the CurseForge key within the terms of
Block's key grant.

## Accounts

```text
block-cli auth add offline <name>
block-cli auth add microsoft [--device-code]
block-cli auth add authlib <server>
block-cli auth list [--json]
block-cli auth use [<account>]
block-cli auth status [--json]
block-cli auth remove <account> [--yes]
```

An account selector can be the ID from `auth list` or an unambiguous name.
The first added account becomes the default. Removing the default clears the
selection. Without an argument, `auth use` opens a picker on an interactive
terminal. `auth status` reports local credential state.

The Microsoft app registration needs the desktop redirect
`http://localhost/block/callback` and public-client support for device-code
login. On Linux, persistent sign-in requires an available desktop Secret
Service in the user's session. A changed Microsoft Client ID requires signing
in again. Signing in again replaces the saved credentials for that player.

Authlib sign-in discovers the HTTPS API root and displays it before accepting
credentials. Pick a Minecraft profile if the server offers multiple profiles.
Accounts from different API roots have distinct IDs. The system credential
store uses the service `block.credential` for Microsoft and Authlib. Authlib
passwords are used for sign-in and the saved credentials contain the two
Yggdrasil session tokens.

## CurseForge

```text
block-cli curseforge search <query> [--limit 20] [--json]
block-cli curseforge download <project-id> <file-id> --output <path>
```

Downloads use the URL returned by CurseForge. The destination directory must
already exist. Existing files are preserved.
