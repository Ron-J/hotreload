package builder

import (
	"context"
	"log/slog"
	"os"
	"os/exec"
)

type Builder struct {
	buildCmd string
	logger   *slog.Logger
}

func New(buildCmd string, logger *slog.Logger) *Builder {
	return &Builder{
		buildCmd: buildCmd,
		logger:   logger,
	}
}

func (b *Builder) Build(ctx context.Context) error {

	b.logger.Info("starting build")

	cmd := exec.CommandContext(ctx, "sh", "-c", b.buildCmd)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		b.logger.Error("build failed", "error", err)
		return err
	}

	b.logger.Info("build successful")

	return nil
}