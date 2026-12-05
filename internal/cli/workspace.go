package cli

import (
	"fmt"
	"os"

	"github.com/zeithrold/block/internal/engine"
)

func currentEngine() (*engine.Engine, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("find current working directory: %w", err)
	}
	return engine.New(cwd), nil
}
