package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"hotreload/internal/config"
)

func main() {

	// CLI flags
	root := flag.String("root", "", "Root project directory to watch")
	buildCmd := flag.String("build", "", "Build command to execute")
	execCmd := flag.String("exec", "", "Command to run the server")

	flag.Parse()

	// Validate inputs
	if *root == "" || *buildCmd == "" || *execCmd == "" {
		fmt.Println("Usage:")
		fmt.Println(`hotreload --root <project-folder> --build "<build-command>" --exec "<run-command>"`)
		os.Exit(1)
	}

	// Resolve absolute path
	absRoot, err := filepath.Abs(*root)
	if err != nil {
		fmt.Println("Failed to resolve root directory:", err)
		os.Exit(1)
	}

	// Initialize logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	logger.Info("Starting hotreload",
		"root", absRoot,
		"build", *buildCmd,
		"exec", *execCmd,
	)

	// Build config
	cfg := config.Config{
		RootDir:  absRoot,
		BuildCmd: *buildCmd,
		ExecCmd:  *execCmd,
	}

	// Pass config to application runner
	err = run(cfg, logger)
	if err != nil {
		logger.Error("Hotreload failed", "error", err)
		os.Exit(1)
	}

	// Watcher +Debouncer setup (placeholder)
	w, _ := watcher.New(cfg.RootDir, logger)
	d := debounce.New(300 * time.Millisecond)

	w.Start()

	go func() {
		for range w.Events() {
			d.Trigger()
		}
	}()

	for range d.Events() {
		logger.Info("debounced change detected")
		// run build + restart server
	}
}

func run(cfg config.Config, logger *slog.Logger) error {

	logger.Info("Configuration loaded",
		"root", cfg.RootDir,
	)

	// Later this will start watcher + builder + runner
	logger.Info("Hotreload system ready")

	select {}
}

