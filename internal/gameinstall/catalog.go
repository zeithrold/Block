package gameinstall

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/zeithrold/block/internal/launcher"
)

const (
	mojangCatalog = "https://piston-meta.mojang.com/mc/game/version_manifest_v2.json"
	fabricMeta    = "https://meta.fabricmc.net"
	forgeMaven    = "https://maven.minecraftforge.net"
	neoMaven      = "https://maven.neoforged.net/releases"
	mojangMaven   = "https://libraries.minecraft.net"
)

type Release struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	launcher.Artifact
}

type Catalog struct {
	client *http.Client
}

func NewCatalog() Catalog {
	return Catalog{client: &http.Client{
		Timeout: 60 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 6 || req.URL.Scheme != "https" || req.URL.User != nil {
				return errors.New("refused download redirect")
			}
			return nil
		},
	}}
}

func (c Catalog) Versions(ctx context.Context) ([]Release, error) {
	var index struct {
		Versions []Release
	}
	if err := c.json(ctx, mojangCatalog, &index); err != nil {
		return nil, fmt.Errorf("read Minecraft versions: %w", err)
	}
	return index.Versions, nil
}

func (c Catalog) manifest(ctx context.Context, id string) (launcher.Manifest, []byte, error) {
	releases, err := c.Versions(ctx)
	if err != nil {
		return launcher.Manifest{}, nil, err
	}
	for _, release := range releases {
		if release.ID != id {
			continue
		}
		data, err := c.read(ctx, release.URL, maxMetadata)
		if err != nil {
			return launcher.Manifest{}, nil, err
		}
		if err := checkBytes(data, release.Artifact); err != nil {
			return launcher.Manifest{}, nil, fmt.Errorf("verify Minecraft %s metadata: %w", id, err)
		}
		var manifest launcher.Manifest
		if err := json.Unmarshal(data, &manifest); err != nil {
			return launcher.Manifest{}, nil, fmt.Errorf("decode Minecraft metadata: %w", err)
		}
		if manifest.ID != id || manifest.Downloads.Client == nil || manifest.MainClass == "" {
			return launcher.Manifest{}, nil, fmt.Errorf("incomplete client metadata for Minecraft %q", id)
		}
		return manifest, data, nil
	}
	return launcher.Manifest{}, nil, fmt.Errorf("could not find Minecraft version %q", id)
}

type Loader struct {
	Kind    string
	Version string
}

var safeComponent = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.+-]*$`)

func ParseLoader(value string) (Loader, error) {
	if value == "none" || value == "" {
		return Loader{Kind: "none"}, nil
	}
	kind, version, ok := strings.Cut(value, "-")
	switch kind {
	case "fabric", "forge", "neoforge":
		if ok && safeComponent.MatchString(version) {
			return Loader{Kind: kind, Version: version}, nil
		}
	}
	return Loader{}, fmt.Errorf("invalid mod loader %q. Use none, fabric-<version>, forge-<version>, or neoforge-<version>", value)
}

func (l Loader) String() string {
	if l.Kind == "none" {
		return l.Kind
	}
	return l.Kind + "-" + l.Version
}

func (l Loader) SupportsOptiFine() bool { return l.Kind == "none" || l.Kind == "forge" }

func (c Catalog) LoaderVersions(ctx context.Context, kind, minecraft string) ([]string, error) {
	switch kind {
	case "fabric":
		var choices []struct {
			Loader struct{ Version string }
		}
		if err := c.json(ctx, fabricMeta+"/v2/versions/loader/"+url.PathEscape(minecraft), &choices); err != nil {
			return nil, err
		}
		versions := make([]string, 0, len(choices))
		for _, choice := range choices {
			versions = append(versions, choice.Loader.Version)
		}
		return versions, nil
	case "forge":
		return c.mavenVersions(ctx, forgeMaven+"/net/minecraftforge/forge", minecraft+"-")
	case "neoforge":
		prefix := neoVersionPrefix(minecraft)
		if prefix == "" {
			return nil, nil
		}
		return c.mavenVersions(ctx, neoMaven+"/net/neoforged/neoforge", prefix)
	default:
		return nil, fmt.Errorf("unknown mod loader %q", kind)
	}
}

func neoVersionPrefix(minecraft string) string {
	parts := strings.Split(minecraft, ".")
	if len(parts) != 2 && len(parts) != 3 {
		return ""
	}
	for _, part := range parts {
		if _, err := strconv.ParseUint(part, 10, 16); err != nil {
			return ""
		}
	}
	if parts[0] != "1" {
		return minecraft + "."
	}
	if len(parts) == 2 {
		parts = append(parts, "0")
	}
	return strings.Join(parts[1:], ".") + "."
}

func (c Catalog) mavenVersions(ctx context.Context, repo, prefix string) ([]string, error) {
	data, err := c.read(ctx, repo+"/maven-metadata.xml", maxMetadata)
	if err != nil {
		return nil, err
	}
	var metadata struct {
		Versions []string `xml:"versioning>versions>version"`
	}
	if err := xml.Unmarshal(data, &metadata); err != nil {
		return nil, fmt.Errorf("decode loader catalog: %w", err)
	}
	var versions []string
	for i := len(metadata.Versions) - 1; i >= 0; i-- {
		v := metadata.Versions[i]
		if strings.HasPrefix(v, prefix) {
			if strings.HasPrefix(repo, forgeMaven) {
				v = strings.TrimPrefix(v, prefix)
			}
			versions = append(versions, v)
		}
	}
	return versions, nil
}

const maxMetadata = 32 << 20

func (c Catalog) json(ctx context.Context, address string, out any) error {
	data, err := c.read(ctx, address, maxMetadata)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("decode %s: %w", address, err)
	}
	return nil
}

func (c Catalog) read(ctx context.Context, address string, limit int64) ([]byte, error) {
	resp, err := c.get(ctx, address)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("response from %s exceeds the expected size", address)
	}
	return data, nil
}

func (c Catalog) get(ctx context.Context, address string) (*http.Response, error) {
	target, err := url.Parse(address)
	if err != nil || target.Scheme != "https" || target.Hostname() == "" || target.User != nil {
		return nil, fmt.Errorf("invalid HTTPS download URL %q", address)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Block Minecraft Launcher")
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("%s returned HTTP %d", address, resp.StatusCode)
	}
	return resp, nil
}
