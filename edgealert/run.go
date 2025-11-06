package edgealert

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"golang.org/x/sync/errgroup"
)

// Run starts the watcher and processors and only returns when context is done
// or error occurs.
func Run(ctx context.Context, cfg Config, logger *slog.Logger) error {
	// validate / default
	if cfg.PollInterval == 0 {
		cfg.PollInterval = 2 * time.Second
	}
	if cfg.MaxWorkers <= 0 {
		cfg.MaxWorkers = 4
	}
	w := NewWatcher(cfg.WatchDir)
	events, err := w.Watch(ctx, cfg.PollInterval)
	if err != nil {
		return fmt.Errorf("start watcher: %w", err)
	}
	proc := NewProcessor(cfg)
	g, gctx := errgroup.WithContext(ctx)
	jobs := make(chan FileEvent)

	// start workers
	for i := 0; i < cfg.MaxWorkers; i++ {
		g.Go(func() error {

			for {
				select {
				case <-gctx.Done():
					return gctx.Err()
				case fe, ok := <-jobs:
					if !ok {
						return nil // channel closed
					}
					alert, err := proc.Process(gctx, fe)
					if err != nil {
						logger.Warn("processing error", "path", fe.Path, "err", err)
						continue

					}
					if alert.Path != "" {
						b, _ := json.Marshal(alert)
						logger.Info("alert", "data", string(b))
					}
				}
			}
		})
	}
	// feeder
	g.Go(func() error {
		for {
			select {
			case <-gctx.Done():
				close(jobs)
				return gctx.Err()
			case fe, ok := <-events:
				if !ok {
					close(jobs)
					return nil // events channel closed
				}
				// enqueue with non-blocking to avoid producer hang
				select {
				case jobs <- fe:
				default:
					logger.Warn("job queue full, dropping event", "path", fe.Path)
				}
			}
		}
	})

	// wait for errgroup
	if err := g.Wait(); err != nil && err != context.Canceled && err != context.DeadlineExceeded {
		return fmt.Errorf("run failed: %w", err)
	}

	return nil
}
