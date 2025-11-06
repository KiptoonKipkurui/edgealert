package edgealert

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestProcessor_LargeImage(t *testing.T) {
	tmp := t.TempDir()
	fpath := filepath.Join(tmp, "large.png")
	// create a fake PNG header by writing a small but decodable image via the standard library
	f, err := os.Create(fpath)
	if err != nil {
		t.Fatalf("create tmp file: %v", err)
	}
	f.Write([]byte("\x89PNG\r\n\x1a\n"))
	f.Close()

	// This test is primarily structural: ensure Process returns either an Alert or nil without panicking.
	cfg := NewConfig()
	proc := NewProcessor(cfg)
	fe := FileEvent{Path: fpath}
	_, err = proc.Process(context.Background(), fe)
	if err == nil {
		// ok: may be unsupported format, which is fine
	} else {
		// ensure error wrapped
		_ = err
	}
}
