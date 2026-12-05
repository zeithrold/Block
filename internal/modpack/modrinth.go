package modpack

import (
	"archive/zip"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

func (p *Pack) readModrinth(entry *zip.File) error {
	var index struct {
		FormatVersion int
		Game          string
		Name          string
		VersionID     string
		Dependencies  map[string]string
		Files         []struct {
			Path      string
			FileSize  int64
			Hashes    struct{ SHA1, SHA512 string }
			Env       *struct{ Client string }
			Downloads []string
		}
	}
	if err := descriptor(entry, &index); err != nil {
		return err
	}
	if index.FormatVersion != 1 || index.Game != "minecraft" {
		return fmt.Errorf("unsupported Modrinth pack format %d for game %q", index.FormatVersion, index.Game)
	}
	if len(index.Files) > maxEntries {
		return errors.New("too many files in the Modrinth pack")
	}
	p.Source, p.Name, p.Version = "modrinth", index.Name, index.VersionID
	p.Minecraft = index.Dependencies["minecraft"]
	if p.Name == "" || p.Version == "" || p.Minecraft == "" {
		return errors.New("missing a name, pack version, or Minecraft dependency in the Modrinth pack")
	}
	for kind, version := range index.Dependencies {
		if kind == "minecraft" {
			continue
		}
		switch kind {
		case "fabric-loader":
			kind = "fabric"
		case "forge", "neoforge":
		default:
			return fmt.Errorf("unsupported Modrinth dependency %s %s", kind, version)
		}
		if p.ModLoader != "" || version == "" {
			return errors.New("specify at most one exact mod loader version in the Modrinth pack")
		}
		p.ModLoader = kind + "-" + version
	}
	for _, item := range index.Files {
		if item.Env != nil {
			switch item.Env.Client {
			case "unsupported":
				continue
			case "optional":
				p.Optional++
				continue
			case "", "required":
			default:
				return fmt.Errorf("invalid client environment for %q", item.Path)
			}
		}
		sums := checksums{sha512: strings.ToLower(item.Hashes.SHA512), sha1: strings.ToLower(item.Hashes.SHA1)}
		if !validDigest(sums.sha512, 128) || !validDigest(sums.sha1, 40) || item.FileSize < 0 || item.FileSize > maxFile {
			return fmt.Errorf("invalid file hashes or size for Modrinth entry %q", item.Path)
		}
		f := file{path: item.Path, name: item.Path, size: item.FileSize, hashes: sums}
		if !safePath(f.path) {
			return fmt.Errorf("invalid Modrinth file path %q", f.path)
		}
		for _, address := range item.Downloads {
			if allowedModrinthURL(address, false) {
				f.urls = append(f.urls, address)
			}
		}
		if len(f.urls) == 0 {
			f.reason = "no supported HTTPS download URL in the Modrinth index"
		} else {
			f.page = f.urls[0]
		}
		p.files = append(p.files, f)
	}
	if err := p.addOverrides("overrides", 1); err != nil {
		return err
	}
	return p.addOverrides("client-overrides", 2)
}

func allowedModrinthURL(address string, redirect bool) bool {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "https" || u.User != nil || (u.Port() != "" && u.Port() != "443") {
		return false
	}
	switch strings.ToLower(u.Hostname()) {
	case "cdn.modrinth.com", "github.com", "raw.githubusercontent.com", "gitlab.com":
		return true
	case "release-assets.githubusercontent.com", "objects.githubusercontent.com":
		return redirect
	default:
		return false
	}
}
