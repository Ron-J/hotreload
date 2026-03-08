package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"hotreload/internal/builder"
	"hotreload/internal/config"
	"hotreload/internal/debounce"
	"hotreload/internal/runner"
	"hotreload/internal/watcher"
)

func main() {

	root := flag.String("root", "", "Root project directory")
	buildCmd := flag.String("build", "", "Build command")
	execCmd := flag.String("exec", "", "Run command")

	flag.Parse()

	if *root == "" || *buildCmd == "" || *execCmd == "" {
		flag.Usage()
		os.Exit(1)
	}

	absRoot, err := filepath.Abs(*root)
	if err != nil {
		panic(err)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	cfg := config.Config{
		RootDir:  absRoot,
		BuildCmd: *buildCmd,
		ExecCmd:  *execCmd,
	}

	ctx := context.Background()

	// components
	w, err := watcher.New(cfg.RootDir, logger)
	if err != nil {
		panic(err)
	}

	d := debounce.New(400 * time.Millisecond)

	b := builder.New(cfg.RootDir, cfg.BuildCmd, logger)

	r := runner.New(cfg.RootDir, cfg.ExecCmd, logger)

	// start watcher
	w.Start()

	// watcher -> debounce
	go func() {
		for range w.Events() {
			logger.Info("file change detected")
			d.Trigger()
		}
	}()

	// initial build
	err = b.Build()
	if err == nil {
		r.Start(ctx)
	}

	// debounce -> rebuild
	for range d.Events() {

		logger.Info("rebuilding project")

		err := b.Build()
		if err != nil {
			continue
		}

		err = r.Restart(ctx)
		if err != nil {
			logger.Error("restart failed", "error", err)
		}
	}
}