package launcher

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zeithrold/block/internal/gamesession"
	"github.com/zeithrold/block/internal/javaruntime"
)

type Plan struct {
	Version string
	GameDir string
	Java    javaruntime.Runtime
	missing []string

	workspace Workspace
	settings  settings
	mainClass string
	vars      map[string]string
	jvm       []string
	game      []string
	natives   []nativeArchive
	assets    []assetCopy
}

func (w Workspace) Plan(ctx context.Context, id, javaName string) (Plan, error) {
	settings, err := w.readSettings()
	if err != nil {
		return Plan{}, err
	}
	version, err := w.resolveVersion(id)
	if err != nil {
		return Plan{}, err
	}
	registry, err := javaruntime.Open()
	if err != nil {
		return Plan{}, err
	}
	if javaName == "" {
		javaName = settings.Java.Runtime
	}
	java, err := registry.Select(ctx, javaName, version.javaMajor())
	if err != nil {
		return Plan{}, err
	}
	return w.buildPlan(version, settings, java)
}

func (w Workspace) buildPlan(v version, settings settings, java javaruntime.Runtime) (Plan, error) {
	root, err := os.OpenRoot(w.root)
	if err != nil {
		return Plan{}, err
	}
	defer func() { _ = root.Close() }()
	p := Plan{
		Version: v.id, GameDir: w.gameDir(v.id, settings.Launch.DataMode),
		Java: java, workspace: w, settings: settings, mainClass: v.manifest.MainClass,
	}
	client := versionFile(v.clientJarID, ".jar")
	if err := p.needFile(root, client); err != nil {
		return Plan{}, err
	}
	platform := host(java)
	classpath, err := p.libraries(root, v.manifest.Libraries, platform, client)
	if err != nil {
		return Plan{}, err
	}
	assetsRoot := filepath.Join(w.root, "assets")
	gameAssets, err := p.assetPaths(root, v.manifest.AssetIndex.ID, assetsRoot)
	if err != nil {
		return Plan{}, err
	}
	p.vars = map[string]string{
		"version_name": v.id, "version_type": v.manifest.Type,
		"game_directory": p.GameDir, "assets_root": assetsRoot, "game_assets": gameAssets,
		"assets_index_name": v.manifest.AssetIndex.ID, "library_directory": filepath.Join(w.root, "libraries"),
		"launcher_name": "Block", "launcher_version": "0", "classpath": classpath,
		"classpath_separator": string(os.PathListSeparator), "resolution_width": "854", "resolution_height": "480",
	}
	if err := p.arguments(root, v.manifest, platform); err != nil {
		return Plan{}, err
	}
	if _, err := p.args(gamesession.Session{}, "", ""); err != nil {
		return Plan{}, err
	}
	slices.Sort(p.missing)
	p.missing = slices.Compact(p.missing)
	return p, nil
}

func (p Plan) DataMode() string {
	return p.settings.Launch.DataMode
}

func (p Plan) Validate() error {
	if len(p.missing) == 0 {
		return nil
	}
	const limit = 10
	shown := p.missing[:min(len(p.missing), limit)]
	extra := ""
	if len(p.missing) > limit {
		extra = fmt.Sprintf("\n  … and %d more", len(p.missing)-limit)
	}
	return fmt.Errorf("version %q is missing %d file(s) under %s\n  %s%s", p.Version, len(p.missing), p.workspace.root, strings.Join(shown, "\n  "), extra)
}

func (p *Plan) needFile(root *os.Root, relative string) error {
	if !filepath.IsLocal(relative) {
		return fmt.Errorf("invalid Minecraft file path %q", relative)
	}
	info, err := root.Stat(relative)
	if errors.Is(err, fs.ErrNotExist) {
		p.missing = append(p.missing, relative)
		return nil
	}
	if err != nil {
		return fmt.Errorf("check %s: %w", relative, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s must be a regular file", relative)
	}
	return nil
}
