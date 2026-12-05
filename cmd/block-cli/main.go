package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"

	"github.com/spf13/cobra"
	"github.com/zeithrold/block/internal/launcher"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := newRootCommand().ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		var gameExit launcher.GameExit
		if errors.As(err, &gameExit) && gameExit.Code > 0 {
			os.Exit(gameExit.Code)
		}
		os.Exit(1)
	}
}

func newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "block-cli",
		Short:         "Minecraft launcher CLI",
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.AddCommand(newAuthCommand(), newCurseForgeCommand(), newJavaCommand(), newVersionsCommand(), newLaunchCommand())
	return root
}
