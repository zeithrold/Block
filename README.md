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

An account selector can be an unambiguous name or the ID from `auth list --json`.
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

## Create a game

Run `block-cli game create` in a terminal for searchable Minecraft and loader
version selection. You can also supply the selection on the command line.

```console
block-cli game create --version 1.21.1 --name survival
block-cli game create --version 1.21.1 --modloader fabric-0.16.14 --name fabric-survival
block-cli versions list
block-cli launch fabric-survival --dry-run
```

`--modloader` accepts `none`, `fabric-<version>`, `forge-<version>`, or
`neoforge-<version>`. Forge and NeoForge use their upstream client installers
with a registered Java runtime. Use `--interactive` to fill in remaining
options after supplying a version or name.

To include OptiFine, supply the official JAR with `--optifine-jar <path>`.
You can also specify the expected build with `--optifine`. Versions with
standalone OptiFine use a registered Java runtime for patching. OptiFine as
a Forge mod requires an officially paired build and
`launch.data_mode = "isolated"` in `block.toml`.

The name becomes the local version ID in `.minecraft/versions/`. Block
publishes the version after preparing its client files and dependencies.
The Minecraft installation shares verified downloads among named versions.

## Import a modpack

Import a CurseForge export ZIP or a Modrinth MRPack into a named local version.
Set `launch.data_mode = "isolated"` in the workspace's `block.toml` so the
pack's mods and configs go into its own game directory.

```console
block-cli game import ./pack.mrpack --name modded --dry-run
block-cli game import ./pack.mrpack --name modded
block-cli game import ./curseforge-pack.zip --name another-pack --files-dir ~/Downloads
block-cli launch modded
```

The pack selects the Minecraft and mod loader versions. Fabric, Forge and
NeoForge use the existing game creation installer. Block applies bundled
overrides after the downloaded files, with Modrinth client overrides taking
precedence over general overrides. Optional and server-only entries are skipped.

CurseForge packs with referenced files require a Block build with the
CurseForge API key. If a required file is unavailable from its listed source, Block
looks for the exact file on Modrinth using its published hash. Any remaining
files are listed together with official links where available. Choose a
directory of manually downloaded files to recheck in the terminal, or rerun
with `--files-dir`. Block uses the file size and hashes to match downloads,
including renamed browser copies. Verified files are cached
for retries, and the version is published once all required files are ready.

## List game content

In isolated mode, use `--game` with a local name from `block-cli versions list`.

```console
block-cli game mods list --game modded
block-cli game mods list --game modded --details
block-cli game mods show sodium --game modded
block-cli game resourcepacks list --game modded
block-cli game shaderpacks list --game modded
```

The lists follow `launch.data_mode` in `block.toml`. In shared mode,
`block-cli game mods list` and the other list commands read `.minecraft/`
with `--game` omitted. Isolated mode reads `.minecraft/versions/<version-id>/`.
The mod list reads Fabric, Forge, NeoForge and legacy Forge metadata from local
JARs. `--details` adds mod IDs and JAR filenames. Use `show` with an ID or exact
filename to see the description and required dependencies. `.jar.disabled`
files are marked `Disabled`. With `--game`, confirmed loader or version
mismatches appear as `Incompatible (reason)`. `Present` means the file was found.

Resource and shader packs list ZIP files and unpacked packs. Resource pack
descriptions come from `pack.mcmeta`, and `SELECTED` reflects the last saved
`options.txt`.
With `--game`, `COMPATIBILITY` compares the pack metadata against the local
Minecraft client. Without a target game or readable format metadata, it
shows `Unknown`.

The shader pack list shows the global shader switch above the table and marks
the saved pack selection in `SELECTED`. Both come from the last saved Iris,
Oculus, or OptiFine configuration.
When available, `REQUIRES` shows declared Iris features or OptiFine builds,
and `DESCRIPTION` shows the description from an optional `pack.mcmeta`.

## Launch installed Minecraft versions

Run Block from the directory that contains the Minecraft installation.

```text
my-game/
├── block.toml
└── .minecraft/
    ├── assets/
    ├── libraries/
    └── versions/
        └── 1.21.1/
            ├── 1.21.1.jar
            └── 1.21.1.json
```

```console
block-cli java add temurin-21 /absolute/path/to/bin/java
block-cli java list
block-cli java use temurin-21
block-cli auth add offline Alex
block-cli versions list
block-cli launch 1.21.1 --dry-run
block-cli launch 1.21.1
```

Use `--java <name>` or `--account <name>` to choose a registered Java runtime or
saved account for one launch. With no `--account` flag, Block uses the account
selected by `auth use`.
The dry run checks local files and can run without a saved account. If a version
is missing files, complete the installation before starting it.

### Workspace settings

```toml
schema_version = 1

[launch]
data_mode = "shared"

[java]
# runtime = "temurin-21"
# max_heap_mib = 4096
jvm_args = []
```

The default `shared` mode uses `.minecraft/` as the game directory. In
`isolated` mode the game runs in `.minecraft/versions/<version-id>/`. Libraries
and assets are shared within the Minecraft installation. Switching modes changes
which directory the next launch uses. Existing saves stay where they were
created.

To launch with an Authlib account, obtain the authlib-injector JAR and add its
path to the workspace config. Relative paths are resolved from the directory
containing `block.toml`.

```toml
[authlib]
injector = "tools/authlib-injector.jar"
```

### Java registry

Block maintains `config.toml` next to `accounts.json` in the user config
directory. On Windows this is `%APPDATA%/block`, on macOS it is
`~/Library/Application Support/block`, and on Linux it is
`${XDG_CONFIG_HOME:-$HOME/.config}/block`.

```toml
schema_version = 1

[java.runtimes.temurin-21]
executable = "/absolute/path/to/bin/java"

[java.defaults]
"21" = "temurin-21"
```

Block checks the Java major version in the Minecraft metadata. If a legacy
manifest uses `minecraftArguments` and omits the Java version, it assumes Java
8. Selection checks `--java`, then `java.runtime`, then the registered default
for the required major version, then a single compatible entry. The Java
architecture must match the Block binary. Use
`block-cli java remove <name>` to remove a registry entry.

## CurseForge

```text
block-cli curseforge search <query> [--limit 20] [--json]
block-cli curseforge download <project-id> <file-id> --output <path>
```

Downloads use the URL returned by CurseForge. The destination directory must
already exist. Existing files are preserved.
