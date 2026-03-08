package builder

import (
	"context"
	"log/slog"
	"os"
	"os/exec"
	"sync"
)

type Builder struct {
	buildCmd string
	logger   *slog.Logger
	rootDir string
	mu     sync.Mutex
	cancel context.CancelFunc
}

func New(rootDir string, buildCmd string, logger *slog.Logger) *Builder {
	return &Builder{
		buildCmd: buildCmd,
		logger:   logger,
		rootDir: rootDir,
	}
}

func (b *Builder) Build() error {

	b.mu.Lock()

	// cancel previous build if running
	if b.cancel != nil {
		b.logger.Info("cancelling previous build")
		b.cancel()
	}

	ctx, cancel := context.WithCancel(context.Background())
	b.cancel = cancel

	b.mu.Unlock()

	b.logger.Info("starting build")

	cmd := exec.CommandContext(ctx, "sh", "-c", b.buildCmd)
	cmd.Dir = b.rootDir
	
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()

	if ctx.Err() == context.Canceled {
		b.logger.Warn("build cancelled")
		return ctx.Err()
	}

	if err != nil {
		b.logger.Error("build failed", "error", err)
		return err
	}

	b.logger.Info("build successful")

	return nil
}