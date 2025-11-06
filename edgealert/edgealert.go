package edgealert

import "time"

// Config contains the configuration for the edgealert library
// Zero value is valid and usable

type Config struct {
	WatchDir      string
	PollInterval  time.Duration
	MaxWorkers    int
	DarknessTresh float64 //0..1
}

// NewConfig returns a Config with sensible defaults
func NewConfig() Config {
	return Config{
		WatchDir:      "./",
		PollInterval:  2 * time.Second,
		MaxWorkers:    4,
		DarknessTresh: 0.5,
	}
}

// WithWatchDir returns a copy with WatchDir set.
func (c Config) WithWatchDir(d string) Config {
	c.WatchDir = d

	return c
}

// WithPollInterval
func (c Config) WithPollInterval(d time.Duration) Config {
	c.PollInterval = d

	return c
}

// WithMaxWorkers
func (c Config) WithMaxWorkers(n int) Config {
	c.MaxWorkers = n

	return c
}
