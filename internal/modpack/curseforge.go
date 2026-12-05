package modpack

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"net/url"
	"path"
	"slices"
	"strings"

	"github.com/zeithrold/block/internal/curseforge"
)

type reference struct {
	ProjectID int64
	FileID    int64
	Required  *bool
}

func (p *Pack) readCurseForge(entry *zip.File) error {
	var manifest struct {
		ManifestType    string
		ManifestVersion int
		Name            string
		Version         string
		Minecraft       struct {
			Version    string
			ModLoaders []struct {
				ID      string
				Primary bool
			}
		}
		Files     []reference
		Overrides string
	}
	if err := descriptor(entry, &manifest); err != nil {
		return err
	}
	if manifest.ManifestType != "minecraftModpack" || manifest.ManifestVersion != 1 {
		return fmt.Errorf("unsupported CurseForge manifest format %q version %d", manifest.ManifestType, manifest.ManifestVersion)
	}
	if len(manifest.Files) > maxEntries {
		return errors.New("CurseForge pack lists too many files")
	}
	p.Source, p.Name, p.Version = "curseforge", manifest.Name, manifest.Version
	p.Minecraft = manifest.Minecraft.Version
	if p.Name == "" || p.Minecraft == "" {
		return errors.New("CurseForge pack is missing a name or Minecraft version")
	}
	for _, loader := range manifest.Minecraft.ModLoaders {
		if loader.Primary || len(manifest.Minecraft.ModLoaders) == 1 {
			if p.ModLoader != "" || loader.ID == "" {
				return errors.New("invalid primary loader in CurseForge manifest")
			}
			p.ModLoader = loader.ID
		}
	}
	if len(manifest.Minecraft.ModLoaders) > 0 && p.ModLoader == "" {
		return errors.New("CurseForge manifest does not specify a primary loader")
	}
	ids := make(map[int64]bool)
	for _, ref := range manifest.Files {
		if ref.Required != nil && !*ref.Required {
			p.Optional++
			continue
		}
		if ref.ProjectID <= 0 || ref.FileID <= 0 || ids[ref.FileID] {
			return fmt.Errorf("invalid or duplicate CurseForge file ID %d", ref.FileID)
		}
		ids[ref.FileID] = true
		p.cf = append(p.cf, ref)
	}
	if manifest.Overrides == "" {
		manifest.Overrides = "overrides"
	}
	return p.addOverrides(manifest.Overrides, 1)
}

func (p *Pack) NeedsCurseForgeKey() bool { return len(p.cf) > 0 }

type curseForgeMetadata interface {
	Files(context.Context, []int64) ([]curseforge.File, error)
	Mods(context.Context, []int64) ([]curseforge.Mod, error)
}

func (p *Pack) resolveCurseForge(ctx context.Context, client curseForgeMetadata) ([]file, error) {
	var ids, projects []int64
	seen := make(map[int64]bool)
	for _, ref := range p.cf {
		ids = append(ids, ref.FileID)
		if !seen[ref.ProjectID] {
			projects = append(projects, ref.ProjectID)
			seen[ref.ProjectID] = true
		}
	}

	files := make(map[int64]curseforge.File)
	for ids := range slices.Chunk(ids, 50) {
		result, err := client.Files(ctx, ids)
		if err != nil {
			return nil, err
		}
		for _, metadata := range result {
			files[metadata.ID] = metadata
		}
	}
	mods := make(map[int64]curseforge.Mod)
	for ids := range slices.Chunk(projects, 50) {
		result, err := client.Mods(ctx, ids)
		if err != nil {
			return nil, err
		}
		for _, mod := range result {
			mods[mod.ID] = mod
		}
	}

	output := make([]file, 0, len(p.cf))
	for _, ref := range p.cf {
		metadata, haveFile := files[ref.FileID]
		mod, haveMod := mods[ref.ProjectID]
		f := file{name: fmt.Sprintf("project %d, file %d", ref.ProjectID, ref.FileID)}
		f.page = curseForgePage(mod, ref.FileID)
		if !haveFile || metadata.ModID != ref.ProjectID || !haveMod {
			f.reason = "the exact CurseForge file or project is unavailable"
			output = append(output, f)
			continue
		}
		if !safePath(metadata.FileName) || strings.Contains(metadata.FileName, "/") || metadata.FileLength <= 0 ||
			metadata.FileLength > maxFile || metadata.IsServerPack {
			return nil, fmt.Errorf("invalid client file metadata for %s", f.name)
		}
		f.name = fmt.Sprintf("%s (project %d, file %d)", metadata.FileName, ref.ProjectID, ref.FileID)
		directory, ok := curseForgeDirectory(mod.ClassID)
		if !ok {
			f.reason = fmt.Sprintf("CurseForge project type %d is unsupported", mod.ClassID)
			output = append(output, f)
			continue
		}
		f.path, f.size = path.Join(directory, metadata.FileName), metadata.FileLength
		for _, hash := range metadata.Hashes {
			switch {
			case hash.Algo == 1 && validDigest(hash.Value, 40):
				f.hashes.sha1 = strings.ToLower(hash.Value)
			case hash.Algo == 2 && validDigest(hash.Value, 32):
				f.hashes.md5 = strings.ToLower(hash.Value)
			}
		}
		switch {
		case f.hashes.sha1 == "" && f.hashes.md5 == "":
			f.reason = "CurseForge did not provide a checksum for this file"
		case metadata.IsAvailable != nil && !*metadata.IsAvailable:
			f.reason = "the exact CurseForge file is unavailable for automatic download"
		case (mod.AllowModDistribution != nil && !*mod.AllowModDistribution) || metadata.DownloadURL == "":
			f.reason = "third-party download is restricted by CurseForge"
		default:
			f.urls = []string{metadata.DownloadURL}
		}
		output = append(output, f)
	}
	return output, nil
}

func curseForgeDirectory(class int) (string, bool) {
	switch class {
	case 6:
		return "mods", true
	case 12:
		return "resourcepacks", true
	case 6552:
		return "shaderpacks", true
	default:
		return "", false
	}
}

func curseForgePage(mod curseforge.Mod, fileID int64) string {
	uri, err := url.Parse(mod.Links.WebsiteURL)
	if err != nil || uri.Scheme != "https" || uri.User != nil || (uri.Port() != "" && uri.Port() != "443") {
		return ""
	}
	switch strings.ToLower(uri.Hostname()) {
	case "www.curseforge.com", "curseforge.com":
		return uri.JoinPath("files", fmt.Sprint(fileID)).String()
	default:
		return ""
	}
}
