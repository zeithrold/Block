package launcher

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/zeithrold/block/internal/config"
)

type Workspace struct {
	Root string
}

type Settings struct {
	SchemaVersion int `toml:"schema_version"`
	Launch        struct {
		DataMode string `toml:"data_mode"`
	} `toml:"launch"`
	Java struct {
		Runtime    string   `toml:"runtime"`
		MaxHeapMiB *int     `toml:"max_heap_mib"`
		JVMArgs    []string `toml:"jvm_args"`
	} `toml:"java"`
	Authlib struct {
		Injector string `toml:"injector"`
	} `toml:"authlib"`
}

func NewWorkspace(cwd string) Workspace {
	return Workspace{Root: filepath.Join(cwd, ".minecraft")}
}

func (w Workspace) Settings() (Settings, error) {
	path := filepath.Join(filepath.Dir(w.Root), "block.toml")
	settings := Settings{SchemaVersion: 1}
	settings.Launch.DataMode = "shared"
	if err := config.ReadTOML(path, &settings); err != nil {
		return Settings{}, err
	}
	if settings.SchemaVersion != 1 {
		return Settings{}, fmt.Errorf("%s: unsupported schema_version %d", path, settings.SchemaVersion)
	}
	if mode := settings.Launch.DataMode; mode != "shared" && mode != "isolated" {
		return Settings{}, fmt.Errorf("%s: launch.data_mode must be shared or isolated", path)
	}
	if settings.Java.MaxHeapMiB != nil && *settings.Java.MaxHeapMiB <= 0 {
		return Settings{}, fmt.Errorf("%s: java.max_heap_mib must be positive", path)
	}
	if strings.ContainsRune(settings.Authlib.Injector, '=') {
		return Settings{}, fmt.Errorf("%s: authlib.injector cannot contain '='", path)
	}
	return settings, nil
}

func (w Workspace) gameDir(id, mode string) string {
	if mode == "isolated" {
		return filepath.Join(w.Root, "versions", id)
	}
	return w.Root
}
