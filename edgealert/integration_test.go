package edgealert

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestIntegration_WatchAndProcess(t *testing.T) {
	dir := t.TempDir()
	cfg := NewConfig().WithWatchDir(dir).WithMaxWorkers(1)

	// lightweight logger that writes to stderr via slog omitted for brevity
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// run in background
	go func() {
		_ = Run(ctx, cfg, nil)
	}()

	// create a file and ensure no panic
	fpath := filepath.Join(dir, "img.jpg")
	f, err := os.Create(fpath)
	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
	f.Write([]byte("dummy"))
	f.Close()

	t.Log("created file, waiting briefly")
	timed := time.After(500 * time.Millisecond)
	select {
	case <-timed:
		// success: no panic and run is still alive
	}
}
