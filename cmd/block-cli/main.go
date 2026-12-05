package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"

	"github.com/zeithrold/block/internal/cli"
	"github.com/zeithrold/block/internal/launcher"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := cli.NewRootCommand().ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		var gameExit launcher.GameExit
		if errors.As(err, &gameExit) && gameExit.Code > 0 {
			os.Exit(gameExit.Code)
		}
		os.Exit(1)
	}
}
