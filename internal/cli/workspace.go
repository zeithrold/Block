package cli

import (
	"fmt"
	"os"

	"github.com/zeithrold/block/internal/launcher"
)

func currentDirectory() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("find current working directory: %w", err)
	}
	return cwd, nil
}

func currentWorkspace() (launcher.Workspace, error) {
	cwd, err := currentDirectory()
	if err != nil {
		return launcher.Workspace{}, err
	}
	return launcher.NewWorkspace(cwd), nil
}
