package cli

import (
	"github.com/spf13/cobra"
	"github.com/zeithrold/block/internal/engine"
)

func newGameCommand() *cobra.Command {
	game := &cobra.Command{Use: "game", Short: "Create, import, and inspect Minecraft games"}
	game.AddCommand(
		newGameCreateCommand(), newGameImportCommand(),
		newGameContentCommand(engine.Mods, "mods"),
		newGameContentCommand(engine.ResourcePacks, "resource packs"),
		newGameContentCommand(engine.ShaderPacks, "shader packs"),
	)
	return game
}
