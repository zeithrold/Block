package gameinstall

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/zeithrold/block/internal/javaruntime"
	"github.com/zeithrold/block/internal/launcher"
)

func (c Catalog) installLoader(ctx context.Context, root *os.Root, stage string, loader Loader, base launcher.Manifest, raw []byte, baseJar string, java javaruntime.Runtime) (launcher.Manifest, error) {
	switch loader.Kind {
	case "none":
		return launcher.Manifest{}, nil
	case "fabric":
		address := fmt.Sprintf("%s/v2/versions/loader/%s/%s/profile/json", fabricMeta, base.ID, loader.Version)
		var profile launcher.Manifest
		if err := c.json(ctx, address, &profile); err != nil {
			return launcher.Manifest{}, fmt.Errorf("read Fabric profile: %w", err)
		}
		if profile.InheritsFrom != base.ID || profile.MainClass == "" {
			return launcher.Manifest{}, fmt.Errorf("received a Fabric profile for a different version than Minecraft %s", base.ID)
		}
		files, err := libraryDownloads(profile.Libraries, mojangMaven)
		if err != nil {
			return launcher.Manifest{}, err
		}
		return profile, c.downloadAll(ctx, root, files)
	default:
		return c.installForgeFamily(ctx, root, stage, loader, base, raw, baseJar, java)
	}
}

func (c Catalog) installForgeFamily(ctx context.Context, root *os.Root, stage string, loader Loader, base launcher.Manifest, raw []byte, baseJar string, java javaruntime.Runtime) (launcher.Manifest, error) {
	coordinate := "net.minecraftforge:forge:" + base.ID + "-" + loader.Version + ":installer"
	repo := forgeMaven
	if loader.Kind == "neoforge" {
		coordinate = "net.neoforged:neoforge:" + loader.Version + ":installer"
		repo = neoMaven
	}
	maven, err := launcher.MavenPath(coordinate, "")
	if err != nil {
		return launcher.Manifest{}, err
	}
	address := repo + "/" + maven
	digest, err := c.read(ctx, address+".sha1", 1024)
	if err != nil {
		return launcher.Manifest{}, fmt.Errorf("fetch %s installer checksum: %w", loader.Kind, err)
	}
	fields := strings.Fields(string(digest))
	if len(fields) == 0 || !sha1Text.MatchString(fields[0]) {
		return launcher.Manifest{}, fmt.Errorf("invalid %s installer checksum", loader.Kind)
	}
	installer := filepath.Join(".block", "installers", filepath.FromSlash(maven))
	if err := c.fetch(ctx, root, download{local: installer, Artifact: launcher.Artifact{URL: address, SHA1: fields[0]}}); err != nil {
		return launcher.Manifest{}, fmt.Errorf("fetch %s installer: %w", loader.Kind, err)
	}
	var profile struct {
		Minecraft string
		Version   string
	}
	if err := readJarJSON(root, installer, "install_profile.json", &profile); err != nil {
		return launcher.Manifest{}, err
	}
	if profile.Minecraft != base.ID || !launcher.ValidVersionID(profile.Version) {
		return launcher.Manifest{}, fmt.Errorf("%s does not provide a client installer for Minecraft %s", loader, base.ID)
	}

	client := filepath.Join(stage, "loader")
	original := filepath.Join(client, "versions", base.ID, base.ID)
	if err := copyInto(root, baseJar, original+".jar"); err != nil {
		return launcher.Manifest{}, err
	}
	if err := writeData(root, original+".json", raw); err != nil {
		return launcher.Manifest{}, err
	}
	if err := writeData(root, filepath.Join(client, "launcher_profiles.json"), []byte(`{"profiles":{}}`)); err != nil {
		return launcher.Manifest{}, err
	}
	clientPath := filepath.Join(root.Name(), client)
	if err := runJava(ctx, root, stage, java.Executable,
		"-Djava.awt.headless=true", "-Duser.home="+clientPath, "-jar", filepath.Join(root.Name(), installer), "--installClient", clientPath); err != nil {
		return launcher.Manifest{}, fmt.Errorf("install %s: %w", loader, err)
	}
	if err := verifyLoaderProfile(root, client, profile.Version); err != nil {
		return launcher.Manifest{}, fmt.Errorf("install %s: %w", loader, err)
	}
	data, err := readFile(root, filepath.Join(client, "versions", profile.Version, profile.Version+".json"), maxMetadata)
	if err != nil {
		return launcher.Manifest{}, fmt.Errorf("read generated %s version: %w", loader, err)
	}
	var generated launcher.Manifest
	if err := json.Unmarshal(data, &generated); err != nil {
		return launcher.Manifest{}, fmt.Errorf("decode generated %s version: %w", loader, err)
	}
	if generated.ID != profile.Version || generated.MainClass == "" || generated.InheritsFrom != base.ID {
		return launcher.Manifest{}, fmt.Errorf("unexpected version descriptor from %s", loader)
	}
	if err := importLibraries(root, client); err != nil {
		return launcher.Manifest{}, err
	}
	return generated, nil
}

func verifyLoaderProfile(root *os.Root, client, version string) error {
	data, err := readFile(root, filepath.Join(client, "launcher_profiles.json"), maxMetadata)
	if err != nil {
		return err
	}
	var result struct {
		Profiles map[string]struct {
			LastVersionID string `json:"lastVersionId"`
		}
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return fmt.Errorf("read installer result: %w", err)
	}
	for _, profile := range result.Profiles {
		if profile.LastVersionID == version {
			return nil
		}
	}
	return fmt.Errorf("installer did not finish creating %s", version)
}

func readJarJSON(root *os.Root, path, entry string, target any) error {
	file, err := root.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	jar, err := zip.NewReader(file, info.Size())
	if err != nil {
		return fmt.Errorf("open installer JAR: %w", err)
	}
	data, err := readZip(jar, entry)
	if err != nil {
		return fmt.Errorf("read installer %s: %w", entry, err)
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("decode installer %s: %w", entry, err)
	}
	return nil
}

func readZip(jar *zip.Reader, entry string) ([]byte, error) {
	file, err := jar.Open(entry)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, maxMetadata+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxMetadata {
		return nil, fmt.Errorf("archive entry %q exceeds the expected size", entry)
	}
	return data, nil
}

func importLibraries(root *os.Root, client string) error {
	dir := filepath.ToSlash(filepath.Join(client, "libraries"))
	return fs.WalkDir(root.FS(), dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("unexpected file type in installer output %q", path)
		}
		rel := filepath.FromSlash(strings.TrimPrefix(path, dir+"/"))
		return copyGenerated(root, filepath.FromSlash(path), filepath.Join("libraries", rel))
	})
}

func runJava(ctx context.Context, root *os.Root, stage, executable string, args ...string) error {
	log, err := root.OpenFile(filepath.Join(stage, "installer.log"), os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = log.Close() }()
	cmd := exec.CommandContext(ctx, executable, args...) // #nosec G204 -- Uses registered Java with a verified upstream installer or the user's OptiFine JAR.
	cmd.Dir = filepath.Join(root.Name(), stage)
	cmd.WaitDelay = 5 * time.Second
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		info, statErr := log.Stat()
		if statErr == nil {
			_, _ = log.Seek(max(0, info.Size()-4096), io.SeekStart)
		}
		tail, _ := io.ReadAll(io.LimitReader(log, 4096))
		if len(tail) != 0 {
			return fmt.Errorf("run Java installer: %w\n%s", err, strings.TrimSpace(string(tail)))
		}
		return fmt.Errorf("run Java installer: %w", err)
	}
	return nil
}
