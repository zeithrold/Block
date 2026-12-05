package gameinstall

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/zeithrold/block/internal/javaruntime"
	"github.com/zeithrold/block/internal/launcher"
)

const optiFineDownloads = "https://optifine.net/downloads?lang=en"

type OptiFineRelease struct {
	Build string
	Forge string
}

var (
	rowPattern     = regexp.MustCompile(`(?is)<tr\b[^>]*>.*?</tr>`)
	optiJarPattern = regexp.MustCompile(`(?i)OptiFine_[a-z0-9_.+-]+\.jar`)
	forgePattern   = regexp.MustCompile(`(?i)\bForge\s+#?([0-9]+(?:\.[0-9]+)+)`)
	htmlTagPattern = regexp.MustCompile(`(?s)<[^>]*>`)
)

func (c Catalog) OptiFineVersions(ctx context.Context, minecraft string, loader Loader) ([]OptiFineRelease, error) {
	if loader.Kind != "none" && loader.Kind != "forge" {
		return nil, nil
	}
	data, err := c.read(ctx, optiFineDownloads, maxMetadata)
	if err != nil {
		return nil, fmt.Errorf("read OptiFine releases: %w", err)
	}
	return parseOptiFineVersions(data, minecraft, loader), nil
}

func parseOptiFineVersions(data []byte, minecraft string, loader Loader) []OptiFineRelease {
	prefix := "OptiFine_" + minecraft + "_"
	seen := make(map[string]bool)
	var releases []OptiFineRelease
	for _, markup := range rowPattern.FindAllString(string(data), -1) {
		row := html.UnescapeString(markup)
		file := optiJarPattern.FindString(row)
		if !strings.HasPrefix(file, prefix) {
			continue
		}
		build := strings.TrimSuffix(strings.TrimPrefix(file, prefix), ".jar")
		if seen[build] {
			continue
		}
		release := OptiFineRelease{Build: build}
		label := htmlTagPattern.ReplaceAllString(row, " ")
		label = strings.ReplaceAll(label, "\u00a0", " ")
		if match := forgePattern.FindStringSubmatch(label); len(match) > 0 {
			release.Forge = match[1]
		}
		if loader.Kind == "forge" && release.Forge != loader.Version {
			continue
		}
		seen[build] = true
		releases = append(releases, release)
	}
	return releases
}

type optiFine struct {
	minecraft string
	build     string
	data      []byte
}

func (c Catalog) prepareOptiFine(ctx context.Context, workspace launcher.Workspace, request Request, loader Loader) (*optiFine, error) {
	switch {
	case request.OptiFine == "off" && request.OptiFineJar != "":
		return nil, errors.New("choose an OptiFine build or omit --optifine-jar when OptiFine is off")
	case request.OptiFineJar == "" && (request.OptiFine == "" || request.OptiFine == "off"):
		return nil, nil
	case request.OptiFineJar == "":
		return nil, errors.New("provide the official OptiFine JAR with --optifine-jar")
	}
	if loader.Kind != "none" && loader.Kind != "forge" {
		return nil, fmt.Errorf("OptiFine support for %s is unavailable. Choose Forge, standalone OptiFine, or turn it off", loader.Kind)
	}
	if loader.Kind == "forge" {
		if err := workspace.CheckModIsolation(); err != nil {
			return nil, err
		}
	}
	artifact, err := inspectOptiFine(request.OptiFineJar)
	if err != nil {
		return nil, err
	}
	if artifact.minecraft != request.Version {
		return nil, fmt.Errorf("this OptiFine JAR targets Minecraft %s. Select a build for %s", artifact.minecraft, request.Version)
	}
	if request.OptiFine != "" && !strings.EqualFold(artifact.build, request.OptiFine) &&
		!strings.EqualFold(strings.TrimPrefix(artifact.build, "HD_U_"), request.OptiFine) {
		return nil, fmt.Errorf("OptiFine JAR contains %s. Expected %s", artifact.build, request.OptiFine)
	}
	if loader.Kind == "forge" {
		releases, err := c.OptiFineVersions(ctx, request.Version, loader)
		if err != nil {
			return nil, err
		}
		for _, release := range releases {
			if release.Build == artifact.build {
				return artifact, nil
			}
		}
		return nil, fmt.Errorf("OptiFine %s has no published pairing with Forge %s for Minecraft %s", artifact.build, loader.Version, request.Version)
	}
	return artifact, nil
}

func inspectOptiFine(path string) (*optiFine, error) {
	file, err := os.Open(path) // #nosec G304 -- Read the OptiFine JAR explicitly selected by the user.
	if err != nil {
		return nil, fmt.Errorf("open OptiFine JAR: %w", err)
	}
	defer func() { _ = file.Close() }()
	const limit = 64 << 20
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil || len(data) > limit {
		return nil, errors.New("could not read the OptiFine JAR")
	}
	jar, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("read OptiFine JAR: %w", err)
	}
	for _, name := range []string{"net/optifine/Config.class", "Config.class", "notch/net/optifine/Config.class"} {
		class, err := readZip(jar, name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		values, err := classConstants(class)
		if err != nil {
			return nil, fmt.Errorf("read OptiFine build metadata: %w", err)
		}
		version, edition, release := values["MC_VERSION"], values["OF_EDITION"], values["OF_RELEASE"]
		if !safeComponent.MatchString(version) || !safeComponent.MatchString(edition) || !safeComponent.MatchString(release) {
			return nil, errors.New("OptiFine JAR did not identify its Minecraft version and build")
		}
		return &optiFine{minecraft: version, build: edition + "_" + release, data: data}, nil
	}
	return nil, errors.New("the selected JAR does not contain OptiFine build metadata")
}

func (o optiFine) filename() string {
	return "OptiFine_" + o.minecraft + "_" + o.build + ".jar"
}

func (o optiFine) installMod(root *os.Root, game string) error {
	return writeData(root, filepath.Join(game, "mods", o.filename()), o.data)
}

func (c Catalog) installStandaloneOptiFine(ctx context.Context, root *os.Root, stage string, o *optiFine, baseJar string, java javaruntime.Runtime) (launcher.Manifest, error) {
	jar, err := zip.NewReader(bytes.NewReader(o.data), int64(len(o.data)))
	if err != nil {
		return launcher.Manifest{}, err
	}
	if _, err := fs.Stat(jar, "optifine/Patcher.class"); err != nil {
		return launcher.Manifest{}, errors.New("standalone installation requires the original OptiFine installer JAR")
	}
	digest := sha256.Sum256(o.data)
	coordinate := fmt.Sprintf("optifine:OptiFine:%s_%s-%x", o.minecraft, o.build, digest[:8])
	rel, err := launcher.LibraryPath(coordinate, "", launcher.Artifact{})
	if err != nil {
		return launcher.Manifest{}, err
	}
	if _, err := root.Stat(rel); errors.Is(err, fs.ErrNotExist) {
		input := filepath.Join(stage, o.filename())
		output := filepath.Join(stage, "optifine-patched.jar")
		if err := writeData(root, input, o.data); err != nil {
			return launcher.Manifest{}, err
		}
		if err := runJava(ctx, root, stage, java.Executable, "-cp", filepath.Join(root.Name(), input),
			"optifine.Patcher", filepath.Join(root.Name(), baseJar), filepath.Join(root.Name(), input), filepath.Join(root.Name(), output)); err != nil {
			return launcher.Manifest{}, err
		}
		if err := copyGenerated(root, output, rel); err != nil {
			return launcher.Manifest{}, err
		}
	} else if err != nil {
		return launcher.Manifest{}, err
	}

	wrapper := "net.minecraft:launchwrapper:1.12"
	wrapperVersion, err := readZip(jar, "launchwrapper-of.txt")
	if err == nil {
		v := strings.TrimSpace(string(wrapperVersion))
		if !safeComponent.MatchString(v) {
			return launcher.Manifest{}, errors.New("invalid OptiFine LaunchWrapper version")
		}
		wrapper = "optifine:launchwrapper-of:" + v
		rel, err := launcher.LibraryPath(wrapper, "", launcher.Artifact{})
		if err != nil {
			return launcher.Manifest{}, err
		}
		data, err := readZip(jar, "launchwrapper-of-"+v+".jar")
		if err != nil {
			return launcher.Manifest{}, err
		}
		temp := filepath.Join(stage, "launchwrapper.jar")
		if err := writeData(root, temp, data); err != nil {
			return launcher.Manifest{}, err
		}
		if err := copyGenerated(root, temp, rel); err != nil {
			return launcher.Manifest{}, err
		}
	} else if errors.Is(err, fs.ErrNotExist) {
		libraries, err := libraryDownloads([]launcher.Library{{Name: wrapper}}, mojangMaven)
		if err != nil {
			return launcher.Manifest{}, err
		}
		if err := c.downloadAll(ctx, root, libraries); err != nil {
			return launcher.Manifest{}, err
		}
	} else {
		return launcher.Manifest{}, err
	}
	var overlay launcher.Manifest
	if err := json.Unmarshal([]byte(`{"arguments":{"game":["--tweakClass","optifine.OptiFineTweaker"]}}`), &overlay); err != nil {
		return launcher.Manifest{}, err
	}
	overlay.MainClass = "net.minecraft.launchwrapper.Launch"
	overlay.Libraries = []launcher.Library{{Name: wrapper}, {Name: coordinate}}
	return overlay, nil
}
