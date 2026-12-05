package cli

import (
	"github.com/spf13/cobra"
	"github.com/zeithrold/block/internal/launcher"
)

func newGameCommand() *cobra.Command {
	game := &cobra.Command{Use: "game", Short: "Create, import, and inspect Minecraft games"}
	game.AddCommand(
		newGameCreateCommand(), newGameImportCommand(),
		newGameContentCommand(launcher.Mods, "mods"),
		newGameContentCommand(launcher.ResourcePacks, "resource packs"),
		newGameContentCommand(launcher.ShaderPacks, "shader packs"),
	)
	return game
}
