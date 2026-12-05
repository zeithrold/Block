package launcher

import (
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
	"github.com/zeithrold/block/internal/gamesession"
)

type GameExit struct {
	Code int
}

func (e GameExit) Error() string {
	return fmt.Sprintf("Minecraft exited with status %d", e.Code)
}

func (p Plan) Run(ctx context.Context, accountSelector string, stdout, stderr io.Writer, onStart func(player string) error) error {
	if err := p.Validate(); err != nil {
		return err
	}
	account, err := gamesession.Open(accountSelector)
	if err != nil {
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
	if account.UsesAuthlib() {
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
	session, err := account.Acquire(ctx)
	if err != nil {
		return err
	}
	if err := onStart(session.Player); err != nil {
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
		path = filepath.Join(filepath.Dir(p.workspace.root), path)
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
