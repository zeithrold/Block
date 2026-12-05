package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"

	"github.com/zeithrold/block/internal/cli"
	"github.com/zeithrold/block/internal/engine"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := cli.NewRootCommand().ExecuteContext(ctx); err != nil {
		if errors.Is(err, cli.ErrCheckFailed) {
			os.Exit(1)
		}
		fmt.Fprintln(os.Stderr, err)
		var gameExit engine.GameExit
		if errors.As(err, &gameExit) && gameExit.Code > 0 {
			os.Exit(gameExit.Code)
		}
		os.Exit(1)
	}
}
