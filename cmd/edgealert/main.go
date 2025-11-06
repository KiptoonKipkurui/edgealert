package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"edgealert/edgealert"
)

func main() {
	var dir string
	var verbose bool
	flag.StringVar(&dir, "dir", "./watchdir", "Directory to watch for image files")
	flag.BoolVar(&verbose, "v", false, "Enable verbose logging")
	flag.Parse()
	level := slog.LevelInfo

	if verbose {
		level = slog.LevelDebug
	}
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
	cfg := edgealert.NewConfig().WithWatchDir(dir)
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	start := time.Now()
	logger.Info("edgealert starting", "watch_dir", cfg.WatchDir)
	if err := edgealert.Run(ctx, cfg, logger); err != nil {
		logger.Error("run failed", "err", err)
		os.Exit(1)
	}
	logger.Info("edgealert stopped", "duration", time.Since(start).String())
}
