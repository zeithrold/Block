package launcher

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

type library struct {
	Name      string
	Rules     []rule
	Downloads struct {
		Artifact    *download
		Classifiers map[string]download
	}
	Natives map[string]string
	Extract struct {
		Exclude []string
	}
}

type nativeArchive struct {
	Path    string
	Exclude []string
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
				paths = append(paths, filepath.Join(p.workspace.root, relative))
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
	paths = append(paths, filepath.Join(p.workspace.root, client))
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

func libraryKey(name string) string {
	coordinates, extension, _ := strings.Cut(name, "@")
	parts := strings.Split(coordinates, ":")
	if len(parts) < 3 {
		return name
	}
	if extension == "" {
		extension = "jar"
	}
	return strings.Join(append(parts[:2:2], parts[3:]...), ":") + "@" + extension
}

func mavenPath(name, classifier string) (string, error) {
	coordinates, extension, _ := strings.Cut(name, "@")
	if extension == "" {
		extension = "jar"
	}
	parts := strings.Split(coordinates, ":")
	if len(parts) < 3 || len(parts) > 4 {
		return "", fmt.Errorf("invalid library coordinates %q", name)
	}
	if len(parts) == 4 && classifier == "" {
		classifier = parts[3]
	}
	for _, part := range append(append([]string{}, parts...), extension) {
		if !mavenPart.MatchString(part) || part == "." || part == ".." {
			return "", fmt.Errorf("invalid library coordinates %q", name)
		}
	}
	group := strings.Split(parts[0], ".")
	for _, part := range group {
		if part == "" {
			return "", fmt.Errorf("invalid library coordinates %q", name)
		}
	}
	filename := parts[1] + "-" + parts[2]
	if classifier != "" {
		if !mavenPart.MatchString(classifier) {
			return "", fmt.Errorf("invalid library classifier %q", classifier)
		}
		filename += "-" + classifier
	}
	return path.Join(strings.Join(group, "/"), parts[1], parts[2], filename+"."+extension), nil
}

var mavenPart = regexp.MustCompile(`^[A-Za-z0-9_.+-]+$`)
