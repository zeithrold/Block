package launcher

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/zeithrold/block/internal/config"
)

type Workspace struct {
	root string
}

type settings struct {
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
	return Workspace{root: filepath.Join(cwd, ".minecraft")}
}

func (w Workspace) readSettings() (settings, error) {
	path := filepath.Join(filepath.Dir(w.root), "block.toml")
	data := settings{SchemaVersion: 1}
	data.Launch.DataMode = "shared"
	if err := config.ReadTOML(path, &data); err != nil {
		return settings{}, err
	}
	if data.SchemaVersion != 1 {
		return settings{}, fmt.Errorf("%s: unsupported schema_version %d", path, data.SchemaVersion)
	}
	if mode := data.Launch.DataMode; mode != "shared" && mode != "isolated" {
		return settings{}, fmt.Errorf("%s: launch.data_mode must be shared or isolated", path)
	}
	if data.Java.MaxHeapMiB != nil && *data.Java.MaxHeapMiB <= 0 {
		return settings{}, fmt.Errorf("%s: java.max_heap_mib must be positive", path)
	}
	if strings.ContainsRune(data.Authlib.Injector, '=') {
		return settings{}, fmt.Errorf("%s: authlib.injector cannot contain '='", path)
	}
	return data, nil
}

func (w Workspace) gameDir(id, mode string) string {
	if mode == "isolated" {
		return filepath.Join(w.root, "versions", id)
	}
	return w.root
}

func (w Workspace) Root() string {
	return w.root
}

func (w Workspace) CheckModIsolation() error {
	settings, err := w.readSettings()
	if err != nil {
		return err
	}
	return w.checkManagedMod(settings, "OptiFine.jar")
}

func (w Workspace) CheckPackIsolation() error {
	data, err := w.readSettings()
	if err != nil {
		return err
	}
	return checkPackIsolation(data)
}

func checkPackIsolation(data settings) error {
	if data.Launch.DataMode != "isolated" {
		return errors.New("modpacks require isolated game data. Set launch.data_mode to isolated in block.toml")
	}
	return nil
}

func (w Workspace) checkManagedMod(settings settings, mod string) error {
	if !ValidVersionID(mod) {
		return fmt.Errorf("invalid OptiFine file name %q", mod)
	}
	if settings.Launch.DataMode != "isolated" {
		return errors.New("OptiFine as a Mod requires isolated game data. Set launch.data_mode to isolated in block.toml")
	}
	return nil
}
