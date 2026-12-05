package launcher

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/gofrs/flock"
)

type GameExit struct {
	Code int
}

func (e GameExit) Error() string {
	return fmt.Sprintf("Minecraft exited with status %d", e.Code)
}

func (p Plan) Run(ctx context.Context, onlineAuthlib bool, sessionFor func(context.Context) (Session, error), stdout, stderr io.Writer) error {
	if err := p.Validate(); err != nil {
		return err
	}
	lock := flock.New(filepath.Join(p.GameDir, ".block-launch.lock"))
	defer func() { _ = lock.Close() }()
	locked, err := lock.TryLock()
	if err != nil {
		return fmt.Errorf("lock game directory %s: %w", p.GameDir, err)
	}
	if !locked {
		return fmt.Errorf("another Minecraft launch is using %s", p.GameDir)
	}
	var injector string
	if onlineAuthlib {
		injector, err = p.injector()
		if err != nil {
			return err
		}
	}
	natives, err := os.MkdirTemp("", "block-natives-*")
	if err != nil {
		return fmt.Errorf("create native library directory: %w", err)
	}
	defer func() { _ = os.RemoveAll(natives) }()
	if err := p.prepareFiles(ctx, natives); err != nil {
		return err
	}
	session, err := sessionFor(ctx)
	if err != nil {
		return err
	}
	args, err := p.args(session, natives, injector)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, p.Java.Executable, args...) // #nosec G204 -- Executable is a registered Java runtime and argument boundaries are preserved.
	cmd.Dir = p.GameDir
	cmd.WaitDelay = 10 * time.Second
	if runtime.GOOS == "windows" {
		// Ctrl+C reaches attached console processes. WaitDelay handles a JVM that stays alive.
		cmd.Cancel = nil
	} else {
		cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	}
	var outputLock sync.Mutex
	token := []byte(session.AccessToken)
	if session.Type == "legacy" {
		token = nil
	}
	stdoutRedacted := &redactingWriter{out: stdout, token: token, lock: &outputLock}
	stderrRedacted := &redactingWriter{out: stderr, token: token, lock: &outputLock}
	cmd.Stdout, cmd.Stderr = stdoutRedacted, stderrRedacted
	err = cmd.Run()
	flushErr := errors.Join(stdoutRedacted.flush(), stderrRedacted.flush())
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return errors.Join(GameExit{Code: exit.ExitCode()}, flushErr)
	}
	if err != nil {
		return errors.Join(fmt.Errorf("run Minecraft with Java %q: %w", p.Java.Name, err), flushErr)
	}
	return flushErr
}

func (p Plan) injector() (string, error) {
	path := p.settings.Authlib.Injector
	if path == "" {
		return "", errors.New("this Authlib account requires authlib-injector\nSet authlib.injector in block.toml to the path of the injector JAR")
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(filepath.Dir(p.workspace.Root), path)
	}
	if strings.ContainsRune(path, '=') {
		return "", errors.New("the resolved authlib.injector path cannot contain '='")
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("check authlib.injector: %w", err)
	}
	if !info.Mode().IsRegular() || !strings.EqualFold(filepath.Ext(path), ".jar") {
		return "", fmt.Errorf("authlib.injector must be a JAR file: %s", path)
	}
	return path, nil
}

type redactingWriter struct {
	lock    *sync.Mutex
	out     io.Writer
	token   []byte
	pending []byte
}

func (w *redactingWriter) Write(data []byte) (int, error) {
	w.lock.Lock()
	defer w.lock.Unlock()
	if len(w.token) == 0 {
		return w.out.Write(data)
	}
	size := len(data)
	data = append(w.pending, data...)
	w.pending = w.pending[:0]
	for {
		i := bytes.Index(data, w.token)
		if i < 0 {
			break
		}
		if _, err := w.out.Write(data[:i]); err != nil {
			return 0, err
		}
		if _, err := io.WriteString(w.out, "[redacted]"); err != nil {
			return 0, err
		}
		data = data[i+len(w.token):]
	}
	tail := min(len(data), len(w.token)-1)
	for tail > 0 && !bytes.HasSuffix(data, w.token[:tail]) {
		tail--
	}
	if _, err := w.out.Write(data[:len(data)-tail]); err != nil {
		return 0, err
	}
	w.pending = append(w.pending, data[len(data)-tail:]...)
	return size, nil
}

func (w *redactingWriter) flush() error {
	_, err := w.out.Write(w.pending)
	return err
}
