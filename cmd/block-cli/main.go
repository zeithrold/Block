package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/spf13/cobra"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := newRootCommand().ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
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
	root.AddCommand(newAuthCommand(), newCurseForgeCommand())
	return root
}
