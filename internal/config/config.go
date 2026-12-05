package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

func UserDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find Block configuration directory: %w", err)
	}
	return filepath.Join(dir, "block"), nil
}

func ReadTOML(path string, dst any) error {
	file, err := os.Open(path) // #nosec G304 -- Path is a Block configuration file in the selected workspace or user config directory.
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	defer func() { _ = file.Close() }()
	if err := toml.NewDecoder(file).DisallowUnknownFields().Decode(dst); err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	return nil
}
