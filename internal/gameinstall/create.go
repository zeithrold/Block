package gameinstall

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/gofrs/flock"
	"github.com/zeithrold/block/internal/javaruntime"
	"github.com/zeithrold/block/internal/launcher"
)

type Request struct {
	Name        string
	Version     string
	ModLoader   string
	OptiFine    string
	OptiFineJar string
}

// CreatePlan contains the validated selection and the verified Mojang metadata.
type CreatePlan struct {
	workspace launcher.Workspace
	request   Request
	loader    Loader
	optifine  *optiFine
	manifest  launcher.Manifest
	raw       []byte
	java      javaruntime.Runtime
}

func (p CreatePlan) BaseKey() string {
	return fmt.Sprintf("%x", sha256.Sum256(p.raw))
}

func (p CreatePlan) HasLoader() bool { return p.loader.Kind != "none" }

func (c Catalog) PlanCreate(ctx context.Context, workspace launcher.Workspace, request Request) (CreatePlan, error) {
	if !launcher.ValidVersionID(request.Name) || request.Version == "" {
		return CreatePlan{}, errors.New("provide a Minecraft version and a valid local game name")
	}
	loader, err := ParseLoader(request.ModLoader)
	if err != nil {
		return CreatePlan{}, err
	}
	if err := CheckDestination(workspace, request.Name); err != nil {
		return CreatePlan{}, err
	}
	optifine, err := c.prepareOptiFine(ctx, workspace, request, loader)
	if err != nil {
		return CreatePlan{}, err
	}

	manifest, raw, err := c.manifest(ctx, request.Version)
	if err != nil {
		return CreatePlan{}, err
	}
	var java javaruntime.Runtime
	if loader.Kind == "forge" || loader.Kind == "neoforge" || (optifine != nil && loader.Kind == "none") {
		registry, err := javaruntime.Open()
		if err != nil {
			return CreatePlan{}, err
		}
		java, err = registry.Select(ctx, "", manifest.JavaMajor())
		if err != nil {
			return CreatePlan{}, fmt.Errorf("install this game with a registered Java runtime: %w", err)
		}
	}
	return CreatePlan{workspace, request, loader, optifine, manifest, raw, java}, nil
}

// CheckDestination checks the local name without creating a workspace.
func CheckDestination(workspace launcher.Workspace, name string) error {
	if !launcher.ValidVersionID(name) {
		return fmt.Errorf("invalid local version name %q", name)
	}
	if root, err := os.OpenRoot(workspace.Root()); err == nil {
		defer func() { _ = root.Close() }()
		return checkCreateDestination(root, name)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

func (c Catalog) PrepareBase(ctx context.Context, plan CreatePlan) (string, error) {
	var base string
	err := withInstallRoot(ctx, plan.workspace, func(root *os.Root) error {
		var err error
		base, err = c.installBase(ctx, root, plan.manifest)
		return err
	})
	return base, err
}

func (c Catalog) PrepareLoader(ctx context.Context, plan CreatePlan, base string) (launcher.Manifest, error) {
	if !plan.HasLoader() {
		return launcher.Manifest{}, nil
	}
	var loader launcher.Manifest
	err := withInstallRoot(ctx, plan.workspace, func(root *os.Root) error {
		staging := filepath.Join(".block", "loader-"+rand.Text())
		if err := root.Mkdir(staging, 0o700); err != nil {
			return err
		}
		defer func() { _ = root.RemoveAll(staging) }()
		var err error
		loader, err = c.installLoader(ctx, root, staging, plan.loader, plan.manifest, plan.raw, base, plan.java)
		return err
	})
	return loader, err
}

func (c Catalog) PublishCreate(ctx context.Context, plan CreatePlan, base string, loader launcher.Manifest, commit func(func() error) error) error {
	return withInstallRoot(ctx, plan.workspace, func(root *os.Root) error {
		return c.publish(ctx, root, plan, base, loader, nil, nil, commit)
	})
}

func (c Catalog) PublishImport(ctx context.Context, plan CreatePlan, base string, loader launcher.Manifest, pack launcher.Modpack, install func(context.Context, *os.Root) error, commit func(func() error) error) error {
	if err := plan.workspace.CheckPackIsolation(); err != nil {
		return err
	}
	return withInstallRoot(ctx, plan.workspace, func(root *os.Root) error {
		return c.publish(ctx, root, plan, base, loader, &pack, install, commit)
	})
}

func withInstallRoot(ctx context.Context, workspace launcher.Workspace, run func(*os.Root) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	root, err := openRoot(workspace.Root())
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	lock := flock.New(filepath.Join(workspace.Root(), ".block", "create.lock"))
	defer func() { _ = lock.Close() }()
	ok, err := lock.TryLockContext(ctx, 100*time.Millisecond)
	if err != nil {
		return fmt.Errorf("lock game installation: %w", err)
	}
	if !ok {
		return errors.New("could not lock the game installation")
	}
	return run(root)
}

func checkCreateDestination(root *os.Root, name string) error {
	if _, err := root.Lstat(filepath.Join("versions", name)); err == nil {
		return fmt.Errorf("version %q already exists. Choose a different name", name)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

func (c Catalog) publish(ctx context.Context, root *os.Root, plan CreatePlan, baseJar string, loaderManifest launcher.Manifest, pack *launcher.Modpack, install func(context.Context, *os.Root) error, commit func(func() error) error) error {
	request, loader, optifine := plan.request, plan.loader, plan.optifine
	destination := filepath.Join("versions", request.Name)
	if err := checkCreateDestination(root, request.Name); err != nil {
		return err
	}
	staging := filepath.Join(".block", "create-"+rand.Text())
	if err := root.Mkdir(staging, 0o700); err != nil {
		return err
	}
	defer func() { _ = root.RemoveAll(staging) }()
	game := filepath.Join(staging, "game")
	if err := root.Mkdir(game, 0o700); err != nil {
		return err
	}

	if err := copyInto(root, baseJar, filepath.Join(game, request.Name+".jar")); err != nil {
		return fmt.Errorf("prepare Minecraft client: %w", err)
	}
	layers := []launcher.Manifest{plan.manifest, loaderManifest}
	selection := launcher.CreatedGame{Minecraft: request.Version, ModLoader: loader.String(), Modpack: pack}
	if optifine != nil {
		selection.OptiFine = optifine.build
		switch loader.Kind {
		case "forge":
			selection.OptiFineMod = optifine.filename()
			if err := optifine.installMod(root, game); err != nil {
				return err
			}
		case "none":
			layer, err := c.installStandaloneOptiFine(ctx, root, staging, optifine, baseJar, plan.java)
			if err != nil {
				return err
			}
			layers = append(layers, layer)
		}
	}
	if install != nil {
		gameRoot, err := root.OpenRoot(game)
		if err != nil {
			return err
		}
		err = install(ctx, gameRoot)
		if err := errors.Join(err, gameRoot.Close()); err != nil {
			return fmt.Errorf("stage modpack: %w", err)
		}
	}
	result, err := launcher.ComposeVersion(request.Name, selection, layers...)
	if err != nil {
		return err
	}
	if err := plan.workspace.CheckCreated(result, game, plan.java); err != nil {
		return fmt.Errorf("check prepared game: %w", err)
	}
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	if err := writeData(root, filepath.Join(game, request.Name+".json"), append(data, '\n')); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := root.MkdirAll("versions", 0o700); err != nil {
		return err
	}
	return commit(func() error {
		if err := root.Rename(game, destination); err != nil {
			return fmt.Errorf("publish game %q: %w", request.Name, err)
		}
		return nil
	})
}

func openRoot(path string) (*os.Root, error) {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}
	if err := root.MkdirAll(".block", 0o700); err != nil {
		_ = root.Close()
		return nil, err
	}
	return root, nil
}

var sha1Text = regexp.MustCompile(`^[0-9a-fA-F]{40}$`)

func (c Catalog) installBase(ctx context.Context, root *os.Root, m launcher.Manifest) (string, error) {
	client := *m.Downloads.Client
	if !sha1Text.MatchString(client.SHA1) {
		return "", errors.New("missing a valid checksum in the Mojang client metadata")
	}
	baseJar := filepath.Join("libraries", "dev", "block", "minecraft-client", client.SHA1, m.ID+".jar")
	files := []download{{local: baseJar, Artifact: client}}
	if log := m.Logging.Client.File; log.ID != "" {
		if !launcher.ValidVersionID(log.ID) {
			return "", fmt.Errorf("invalid log configuration name %q", log.ID)
		}
		files = append(files, download{local: filepath.Join("assets", "log_configs", log.ID), Artifact: log})
	}
	libraries, err := libraryDownloads(m.Libraries, mojangMaven)
	if err != nil {
		return "", err
	}
	files = append(files, libraries...)
	if m.AssetIndex.ID != "" {
		assets, err := c.assets(ctx, root, m.AssetIndex)
		if err != nil {
			return "", err
		}
		files = append(files, assets...)
	}
	return baseJar, c.downloadAll(ctx, root, files)
}

func libraryDownloads(libraries []launcher.Library, repository string) ([]download, error) {
	var files []download
	for _, lib := range libraries {
		artifacts, err := lib.InstallArtifacts(repository)
		if err != nil {
			return nil, err
		}
		for _, a := range artifacts {
			files = append(files, download{local: a.Path, Artifact: a})
		}
	}
	return files, nil
}

func (c Catalog) assets(ctx context.Context, root *os.Root, metadata launcher.Artifact) ([]download, error) {
	if !launcher.ValidVersionID(metadata.ID) {
		return nil, fmt.Errorf("invalid asset index %q", metadata.ID)
	}
	index := filepath.Join("assets", "indexes", metadata.ID+".json")
	if err := c.fetch(ctx, root, download{local: index, Artifact: metadata}); err != nil {
		return nil, fmt.Errorf("download asset index: %w", err)
	}
	data, err := readFile(root, index, maxMetadata)
	if err != nil {
		return nil, err
	}
	var assets struct {
		Objects map[string]struct {
			Hash string
			Size int64
		}
	}
	if err := json.Unmarshal(data, &assets); err != nil || assets.Objects == nil {
		return nil, fmt.Errorf("invalid asset index %q", metadata.ID)
	}
	files := make([]download, 0, len(assets.Objects))
	for _, object := range assets.Objects {
		if !sha1Text.MatchString(object.Hash) {
			return nil, fmt.Errorf("invalid asset hash %q", object.Hash)
		}
		files = append(files, download{
			local: filepath.Join("assets", "objects", object.Hash[:2], object.Hash),
			Artifact: launcher.Artifact{
				URL:  "https://resources.download.minecraft.net/" + object.Hash[:2] + "/" + object.Hash,
				SHA1: object.Hash, Size: object.Size,
			},
		})
	}
	return files, nil
}
