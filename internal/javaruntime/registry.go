package javaruntime

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gofrs/flock"
	"github.com/pelletier/go-toml/v2"
	"github.com/zeithrold/block/internal/config"
)

var validName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

type Registry struct {
	path string
}

type registration struct {
	Executable string `toml:"executable"`
}

type javaConfig struct {
	Runtimes map[string]registration `toml:"runtimes,omitempty"`
	Defaults map[string]string       `toml:"defaults,omitempty"`
}

type registryConfig struct {
	SchemaVersion int        `toml:"schema_version"`
	Java          javaConfig `toml:"java"`
}

type Entry struct {
	Runtime
	Problem error
	Default bool
}

func Open() (Registry, error) {
	dir, err := config.UserDir()
	if err != nil {
		return Registry{}, err
	}
	return Registry{path: filepath.Join(dir, "config.toml")}, nil
}

func (r Registry) read() (javaConfig, error) {
	data := registryConfig{SchemaVersion: 1}
	if err := config.ReadTOML(r.path, &data); err != nil {
		return javaConfig{}, err
	}
	if data.SchemaVersion != 1 {
		return javaConfig{}, fmt.Errorf("%s: unsupported schema_version %d", r.path, data.SchemaVersion)
	}
	for name, entry := range data.Java.Runtimes {
		if !validName.MatchString(name) || !filepath.IsAbs(entry.Executable) {
			return javaConfig{}, fmt.Errorf("%s: java.runtimes.%s requires a valid name and an absolute executable path", r.path, name)
		}
	}
	for major, name := range data.Java.Defaults {
		version, err := strconv.Atoi(major)
		if err != nil || version < 1 || strconv.Itoa(version) != major {
			return javaConfig{}, fmt.Errorf("%s: invalid Java major version %q in java.defaults", r.path, major)
		}
		if _, ok := data.Java.Runtimes[name]; !ok {
			return javaConfig{}, fmt.Errorf("%s: default Java %s refers to unregistered runtime %q", r.path, major, name)
		}
	}
	if data.Java.Runtimes == nil {
		data.Java.Runtimes = make(map[string]registration)
	}
	if data.Java.Defaults == nil {
		data.Java.Defaults = make(map[string]string)
	}
	return data.Java, nil
}

func (r Registry) Add(ctx context.Context, name, path string) (Runtime, error) {
	if !validName.MatchString(name) {
		return Runtime{}, errors.New("runtime names must start with a letter or digit and contain only letters, digits, underscores or hyphens")
	}
	path, err := executablePath(path)
	if err != nil {
		return Runtime{}, err
	}
	rt, err := inspect(ctx, name, path)
	if err != nil {
		return Runtime{}, err
	}
	err = r.update(ctx, func(data javaConfig) error {
		if existing, ok := data.Runtimes[name]; ok && existing.Executable != path {
			return fmt.Errorf("runtime %q is already registered at %s. Choose another name or remove it first", name, existing.Executable)
		}
		data.Runtimes[name] = registration{Executable: path}
		return nil
	})
	return rt, err
}

func (r Registry) Use(ctx context.Context, name string) (Runtime, error) {
	var rt Runtime
	err := r.update(ctx, func(data javaConfig) error {
		var err error
		rt, err = data.runtime(ctx, name, 0)
		if err != nil {
			return err
		}
		data.clearDefaults(name)
		data.Defaults[strconv.Itoa(rt.Major)] = name
		return nil
	})
	return rt, err
}

func (r Registry) Remove(ctx context.Context, name string) error {
	return r.update(ctx, func(data javaConfig) error {
		if _, ok := data.Runtimes[name]; !ok {
			return unknownRuntime(name)
		}
		delete(data.Runtimes, name)
		data.clearDefaults(name)
		return nil
	})
}

func (r Registry) List(ctx context.Context) ([]Entry, error) {
	data, err := r.read()
	if err != nil {
		return nil, err
	}
	defaults := slices.Collect(maps.Values(data.Defaults))
	var entries []Entry
	for _, name := range slices.Sorted(maps.Keys(data.Runtimes)) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		path := data.Runtimes[name].Executable
		rt, problem := inspect(ctx, name, path)
		if problem != nil {
			rt = Runtime{Name: name, Executable: path}
		}
		entries = append(entries, Entry{Runtime: rt, Problem: problem, Default: slices.Contains(defaults, name)})
	}
	return entries, ctx.Err()
}

func (r Registry) Select(ctx context.Context, requested string, major int) (Runtime, error) {
	data, err := r.read()
	if err != nil {
		return Runtime{}, err
	}
	if requested != "" {
		return data.runtime(ctx, requested, major)
	}
	if name := data.Defaults[strconv.Itoa(major)]; name != "" {
		return data.runtime(ctx, name, major)
	}
	var matches []Runtime
	var unavailable []error
	for _, name := range slices.Sorted(maps.Keys(data.Runtimes)) {
		rt, err := inspect(ctx, name, data.Runtimes[name].Executable)
		if ctx.Err() != nil {
			return Runtime{}, ctx.Err()
		}
		if err != nil {
			unavailable = append(unavailable, err)
		} else if rt.compatible(major) == nil {
			matches = append(matches, rt)
		}
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	if len(matches) > 1 {
		names := make([]string, 0, len(matches))
		for _, rt := range matches {
			names = append(names, rt.Name)
		}
		return Runtime{}, fmt.Errorf("multiple compatible Java runtimes (%s)\nSelect one with --java <name> or block-cli java use <name>", strings.Join(names, ", "))
	}
	reason := "no compatible Java runtime is registered"
	if major > 0 {
		reason = fmt.Sprintf("no compatible Java %d runtime is registered", major)
	}
	return Runtime{}, errors.Join(fmt.Errorf("%s\nRegister one with block-cli java add <name> <executable>", reason), errors.Join(unavailable...))
}

func (c javaConfig) runtime(ctx context.Context, name string, major int) (Runtime, error) {
	entry, ok := c.Runtimes[name]
	if !ok {
		return Runtime{}, unknownRuntime(name)
	}
	rt, err := inspect(ctx, name, entry.Executable)
	if err != nil {
		return Runtime{}, err
	}
	return rt, rt.compatible(major)
}

func unknownRuntime(name string) error {
	return fmt.Errorf("runtime %q is not registered\nRun block-cli java list or block-cli java add", name)
}

func (c javaConfig) clearDefaults(name string) {
	for major, current := range c.Defaults {
		if current == name {
			delete(c.Defaults, major)
		}
	}
}

func (r Registry) update(ctx context.Context, change func(javaConfig) error) error {
	dir := filepath.Dir(r.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create Java configuration directory: %w", err)
	}
	lock := flock.New(r.path + ".lock")
	locked, err := lock.TryLockContext(ctx, 50*time.Millisecond)
	if err != nil {
		return fmt.Errorf("lock Java registry: %w", err)
	}
	if !locked {
		return errors.New("could not lock the Java registry")
	}
	defer func() { _ = lock.Close() }()
	data, err := r.read()
	if err != nil {
		return err
	}
	if err := change(data); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "config-*.tmp")
	if err != nil {
		return fmt.Errorf("prepare Java configuration: %w", err)
	}
	defer func() { _ = os.Remove(file.Name()) }()
	err = toml.NewEncoder(file).Encode(registryConfig{SchemaVersion: 1, Java: data})
	if err == nil {
		err = file.Sync()
	}
	if err := errors.Join(err, file.Close()); err != nil {
		return fmt.Errorf("write Java configuration: %w", err)
	}
	if err := os.Rename(file.Name(), r.path); err != nil {
		return fmt.Errorf("replace Java configuration: %w", err)
	}
	return nil
}
