package edgealert

import (
	"context"
	"fmt"
	"image"
	_ "image/gif" //blank indentifier
	_ "image/jpeg"
	_ "image/png"
	"os"
	"time"
)

// Alert represents a detected condition worth reporting
type Alert struct {
	Path      string    `json:"path"`
	Reason    string    `json:"reason"`
	Timestamp time.Time `json:"timestamp"`
}

// Processor processes files and returns an Alert when a rule matches.

type Processor struct {
	cfg Config
}

func NewProcessor(cfg Config) *Processor {
	return &Processor{cfg: cfg}
}

// Process opens the file and applies simple rules. Retuns ErrUnsupportedFormat when
// the image format is unknown

func (p *Processor) Process(ctx context.Context, fe FileEvent) (Alert, error) {
	time.Sleep(100 * time.Millisecond)
	f, err := os.Open(fe.Path)
	if err != nil {
		return Alert{}, fmt.Errorf("open %s: %w", fe.Path, err)
	}
	defer f.Close()

	cfg, _, err := image.DecodeConfig(f)

	if err != nil {
		return Alert{}, fmt.Errorf("decode config %s: %w", fe.Path, err)
	}

	// example rules:
	// - very large image (width * height > threshold)
	// - very small image (width * height < threshold)
	// - (placeholder) darkness check
	area := cfg.Width * cfg.Height

	if area > 10_000_000 {
		//arbitrary large
		return Alert{Path: fe.Path, Reason: "large image", Timestamp: time.Now()}, nil
	}

	if cfg.Width < 50 || cfg.Height < 50 {
		return Alert{Path: fe.Path, Reason: "thumbnail", Timestamp: time.Now()}, nil
	}
	// If none matched, return zero alert and nil error to indicate "no alert".
	return Alert{}, nil
}
