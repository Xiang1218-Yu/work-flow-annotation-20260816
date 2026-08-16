package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadReportsMalformedJSON(t *testing.T) {
	p := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(p, []byte("{bad"), 0600); err != nil {
		t.Fatal(err)
	}
	fs := FileStore{}
	if _, err := fs.Load(p); err == nil {
		t.Fatal("expected malformed JSON error")
	}
}
