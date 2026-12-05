package launcher

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type assetCopy struct {
	Name, Source string
	Dest         string
}

type assetIndex struct {
	Virtual        bool
	MapToResources bool `json:"map_to_resources"`
	Objects        map[string]struct{ Hash string }
}

var assetHash = regexp.MustCompile(`^[0-9a-f]{40}$`)

func (p *Plan) assetPaths(root *os.Root, indexID, assetsRoot string) (string, error) {
	if indexID == "" {
		return assetsRoot, nil
	}
	if !ValidVersionID(indexID) {
		return "", fmt.Errorf("invalid asset index ID %q", indexID)
	}
	relative := filepath.Join("assets", "indexes", indexID+".json")
	var index assetIndex
	if err := readJSON(root, relative, &index); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			p.missing = append(p.missing, relative)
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

func copyAsset(root *os.Root, source, target string) error {
	info, err := root.Stat(target)
	if err == nil {
		if !info.Mode().IsRegular() {
			return errors.New("asset destination must be a regular file")
		}
		return nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	dir := filepath.Dir(target)
	if err := root.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	input, err := root.Open(source)
	if err != nil {
		return err
	}
	defer func() { _ = input.Close() }()
	temp := filepath.Join(dir, ".block-"+rand.Text())
	output, err := root.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = root.Remove(temp) }()
	_, err = io.Copy(output, input)
	if err := errors.Join(err, output.Close()); err != nil {
		return err
	}
	// Link publishes the file atomically without replacing another launcher's copy.
	if err := root.Link(temp, target); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	return nil
}
