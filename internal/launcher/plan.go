package launcher

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/zeithrold/block/internal/javaruntime"
)

type Plan struct {
	Version string
	GameDir string
	Java    javaruntime.Runtime
	Missing []string

	workspace Workspace
	settings  Settings
	mainClass string
	vars      map[string]string
	jvm       []string
	game      []string
	natives   []nativeArchive
	assets    []assetCopy
}

type nativeArchive struct {
	Path    string
	Exclude []string
}

type assetCopy struct {
	Name, Source string
	Dest         string
}

type assetIndex struct {
	Virtual        bool
	MapToResources bool `json:"map_to_resources"`
	Objects        map[string]struct{ Hash string }
}

func (w Workspace) Plan(v Version, settings Settings, java javaruntime.Runtime) (Plan, error) {
	root, err := os.OpenRoot(w.Root)
	if err != nil {
		return Plan{}, err
	}
	defer func() { _ = root.Close() }()
	p := Plan{
		Version: v.ID, GameDir: w.gameDir(v.ID, settings.Launch.DataMode),
		Java: java, workspace: w, settings: settings, mainClass: v.m.MainClass,
	}
	client := versionFile(v.jar, ".jar")
	if err := p.needFile(root, client); err != nil {
		return Plan{}, err
	}
	platform := host(java)
	classpath, err := p.libraries(root, v.m.Libraries, platform, client)
	if err != nil {
		return Plan{}, err
	}
	assetsRoot := filepath.Join(w.Root, "assets")
	gameAssets, err := p.assetPaths(root, v.m.AssetIndex.ID, assetsRoot)
	if err != nil {
		return Plan{}, err
	}
	p.vars = map[string]string{
		"version_name": v.ID, "version_type": v.m.Type,
		"game_directory": p.GameDir, "assets_root": assetsRoot, "game_assets": gameAssets,
		"assets_index_name": v.m.AssetIndex.ID, "library_directory": filepath.Join(w.Root, "libraries"),
		"launcher_name": "Block", "launcher_version": "0", "classpath": classpath,
		"classpath_separator": string(os.PathListSeparator), "resolution_width": "854", "resolution_height": "480",
	}
	if err := p.arguments(root, v.m, platform); err != nil {
		return Plan{}, err
	}
	if _, err := p.args(Session{}, "", ""); err != nil {
		return Plan{}, err
	}
	slices.Sort(p.Missing)
	p.Missing = slices.Compact(p.Missing)
	return p, nil
}

func (p Plan) Validate() error {
	if len(p.Missing) == 0 {
		return nil
	}
	const limit = 10
	shown := p.Missing[:min(len(p.Missing), limit)]
	extra := ""
	if len(p.Missing) > limit {
		extra = fmt.Sprintf("\n  … and %d more", len(p.Missing)-limit)
	}
	return fmt.Errorf("version %q is missing %d file(s) under %s\n  %s%s", p.Version, len(p.Missing), p.workspace.Root, strings.Join(shown, "\n  "), extra)
}

func (p *Plan) needFile(root *os.Root, relative string) error {
	if !filepath.IsLocal(relative) {
		return fmt.Errorf("invalid Minecraft file path %q", relative)
	}
	info, err := root.Stat(relative)
	if errors.Is(err, fs.ErrNotExist) {
		p.Missing = append(p.Missing, relative)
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

func (p *Plan) libraries(root *os.Root, libraries []library, platform platform, client string) (string, error) {
	var paths []string
	seen := make(map[string]bool)
	selected := make(map[string]bool)
	for _, lib := range libraries {
		ok, err := allowed(lib.Rules, platform)
		if err != nil {
			return "", fmt.Errorf("library %s: %w", lib.Name, err)
		}
		key := libraryKey(lib.Name)
		if !ok || selected[key] {
			continue
		}
		selected[key] = true
		if lib.Downloads.Artifact != nil || len(lib.Natives) == 0 || lib.Downloads.Classifiers == nil {
			entry := download{}
			if lib.Downloads.Artifact != nil {
				entry = *lib.Downloads.Artifact
			}
			relative, err := p.libraryPath(root, lib.Name, "", entry)
			if err != nil {
				return "", err
			}
			if !seen[relative] {
				paths = append(paths, filepath.Join(p.workspace.Root, relative))
				seen[relative] = true
			}
		}
		if native := lib.Natives[platform.name]; native != "" {
			native = strings.ReplaceAll(native, "${arch}", platform.bits)
			entry := lib.Downloads.Classifiers[native]
			relative, err := p.libraryPath(root, lib.Name, native, entry)
			if err != nil {
				return "", err
			}
			p.natives = append(p.natives, nativeArchive{Path: relative, Exclude: lib.Extract.Exclude})
		}
	}
	paths = append(paths, filepath.Join(p.workspace.Root, client))
	return strings.Join(paths, string(os.PathListSeparator)), nil
}

func (p *Plan) libraryPath(root *os.Root, name, classifier string, entry download) (string, error) {
	relative := entry.Path
	if relative == "" {
		var err error
		relative, err = mavenPath(name, classifier)
		if err != nil {
			return "", err
		}
	}
	if !fs.ValidPath(relative) || relative == "." || strings.ContainsAny(relative, "\\:") {
		return "", fmt.Errorf("invalid path %q for library %s", relative, name)
	}
	relative = filepath.Join("libraries", filepath.FromSlash(relative))
	return relative, p.needFile(root, relative)
}

var assetHash = regexp.MustCompile(`^[0-9a-f]{40}$`)

func (p *Plan) assetPaths(root *os.Root, indexID, assetsRoot string) (string, error) {
	if indexID == "" {
		return assetsRoot, nil
	}
	if !validID(indexID) {
		return "", fmt.Errorf("invalid asset index ID %q", indexID)
	}
	relative := filepath.Join("assets", "indexes", indexID+".json")
	var index assetIndex
	if err := readJSON(root, relative, &index); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			p.Missing = append(p.Missing, relative)
			return assetsRoot, nil
		}
		return "", err
	}
	if index.Objects == nil {
		return "", fmt.Errorf("%s: missing asset objects", relative)
	}
	virtual := filepath.Join(assetsRoot, "virtual", indexID)
	checked := make(map[string]bool)
	for name, object := range index.Objects {
		if !assetHash.MatchString(object.Hash) {
			return "", fmt.Errorf("%s: invalid hash for asset %q", relative, name)
		}
		source := filepath.Join("assets", "objects", object.Hash[:2], object.Hash)
		if !checked[source] {
			if err := p.needFile(root, source); err != nil {
				return "", err
			}
			checked[source] = true
		}
		if index.Virtual || index.MapToResources {
			if !fs.ValidPath(name) || !filepath.IsLocal(filepath.FromSlash(name)) || name == "." || strings.ContainsAny(name, "\\:") {
				return "", fmt.Errorf("%s: invalid legacy asset path %q", relative, name)
			}
		}
		if index.Virtual {
			p.assets = append(p.assets, assetCopy{Name: name, Source: source, Dest: virtual})
		}
		if index.MapToResources {
			p.assets = append(p.assets, assetCopy{Name: name, Source: source, Dest: filepath.Join(p.GameDir, "resources")})
		}
	}
	if index.Virtual {
		return virtual, nil
	}
	return assetsRoot, nil
}

func (p *Plan) arguments(root *os.Root, m manifest, platform platform) error {
	manifestJVM, err := expandRules(m.Arguments.JVM, platform)
	if err != nil {
		return err
	}
	if !slices.Contains(manifestJVM, "-cp") && !slices.Contains(manifestJVM, "-classpath") &&
		!slices.Contains(manifestJVM, "--class-path") {
		p.jvm = append(p.jvm, "-cp", "${classpath}")
	}
	if len(p.natives) > 0 && !slices.ContainsFunc(manifestJVM, func(arg string) bool { return strings.HasPrefix(arg, "-Djava.library.path=") }) {
		p.jvm = append(p.jvm, "-Djava.library.path=${natives_directory}")
	}
	p.jvm = append(p.jvm, manifestJVM...)
	logging := m.Logging.Client
	if logging.Argument != "" {
		if !validID(logging.File.ID) {
			return fmt.Errorf("invalid logging file ID %q", logging.File.ID)
		}
		relative := filepath.Join("assets", "log_configs", logging.File.ID)
		if err := p.needFile(root, relative); err != nil {
			return err
		}
		p.vars["path"] = filepath.Join(p.workspace.Root, relative)
		p.jvm = append(p.jvm, logging.Argument)
	}
	p.game = strings.Fields(m.LegacyArgs)
	game, err := expandRules(m.Arguments.Game, platform)
	p.game = append(p.game, game...)
	return err
}

func expandRules(args []argument, platform platform) ([]string, error) {
	var result []string
	for _, arg := range args {
		ok, err := allowed(arg.Rules, platform)
		if err != nil {
			return nil, err
		}
		if ok {
			result = append(result, arg.Values...)
		}
	}
	return result, nil
}

type Session struct {
	Player, UUID, AccessToken, Type, XUID, ClientID, AuthlibServer string
}

var placeholder = regexp.MustCompile(`\$\{([^{}]+)\}`)

func (p Plan) args(session Session, natives, injector string) ([]string, error) {
	vars := map[string]string{
		"auth_player_name": session.Player, "auth_uuid": session.UUID, "auth_access_token": session.AccessToken,
		"auth_session": session.AccessToken, "user_type": session.Type, "auth_xuid": session.XUID,
		"clientid": session.ClientID, "user_properties": "{}", "profile_properties": "{}",
		"natives_directory": natives, "auth_client_id": session.ClientID,
	}
	var unknown string
	expand := func(value string) string {
		return placeholder.ReplaceAllStringFunc(value, func(match string) string {
			key := match[2 : len(match)-1]
			if value, ok := vars[key]; ok {
				return value
			}
			if value, ok := p.vars[key]; ok {
				return value
			}
			unknown = key
			return match
		})
	}
	var args []string
	for _, arg := range p.jvm {
		args = append(args, expand(arg))
	}
	if heap := p.settings.Java.MaxHeapMiB; heap != nil {
		args = append(args, fmt.Sprintf("-Xmx%dm", *heap))
	}
	args = append(args, p.settings.Java.JVMArgs...)
	if injector != "" {
		args = append(args, "-javaagent:"+injector+"="+session.AuthlibServer)
	}
	args = append(args, p.mainClass)
	for _, arg := range p.game {
		args = append(args, expand(arg))
	}
	if unknown != "" {
		return nil, fmt.Errorf("version %q uses unsupported launch variable %q", p.Version, unknown)
	}
	return args, nil
}
