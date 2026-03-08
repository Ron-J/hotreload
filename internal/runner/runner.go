package runner

import (
	"context"
	"log/slog"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

type Runner struct {
	execCmd string
	logger  *slog.Logger
	rootDir string
	cmd *exec.Cmd
	mu  sync.Mutex
}

func New(rootDir string, execCmd string, logger *slog.Logger) *Runner {
	return &Runner{
		execCmd: execCmd,
		logger:  logger,
		rootDir: rootDir,
	}
}

func (r *Runner) Start(ctx context.Context) error {

	r.mu.Lock()
	defer r.mu.Unlock()

	cmd := exec.CommandContext(ctx, "sh", "-c", r.execCmd)
	cmd.Dir = r.rootDir
	// Create new process group so we can kill children
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Start()
	if err != nil {
		return err
	}

	r.cmd = cmd

	r.logger.Info("server started", "pid", cmd.Process.Pid)

	go func() {
		err := cmd.Wait()
		if err != nil {
			r.logger.Warn("server exited", "error", err)
		} else {
			r.logger.Info("server exited")
		}
	}()

	return nil
}

func (r *Runner) Stop() {

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.cmd == nil || r.cmd.Process == nil {
		return
	}

	pgid, err := syscall.Getpgid(r.cmd.Process.Pid)
	if err != nil {
		r.logger.Warn("failed to get process group", "error", err)
		return
	}

	r.logger.Info("stopping server", "pgid", pgid)

	// Send SIGTERM first
	syscall.Kill(-pgid, syscall.SIGTERM)

	done := make(chan struct{})

	go func() {
		r.cmd.Wait()
		close(done)
	}()

	select {
	case <-done:
		r.logger.Info("server terminated gracefully")

	case <-time.After(3 * time.Second):
		r.logger.Warn("server did not terminate, killing")

		syscall.Kill(-pgid, syscall.SIGKILL)
	}

	r.cmd = nil
}

func (r *Runner) Restart(ctx context.Context) error {

	r.Stop()

	time.Sleep(200 * time.Millisecond)

	return r.Start(ctx)
}