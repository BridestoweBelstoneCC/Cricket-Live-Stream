package safefile

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWriteReplacesAndLeavesNothingBehind(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "config.ini")
	for _, s := range []string{"a long first version", "short"} {
		if err := Write(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(p); string(b) != s {
			t.Errorf("%q", b)
		}
	}
	if e, _ := os.ReadDir(dir); len(e) != 1 {
		t.Errorf("left behind: %v", e)
	}
	// Nowhere to write it: an error, and the old file as it was.
	if err := Write(filepath.Join(dir, "gone", "x"), []byte("x"), 0o600); err == nil {
		t.Error("no error")
	}
}

// Open in another program for a moment, as a virus scanner does.
func TestWriteWaitsForAFileInUse(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x")
	os.WriteFile(p, []byte("old"), 0o600)
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	go func() { time.Sleep(100 * time.Millisecond); f.Close() }()
	if err := Write(p, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "new" {
		t.Errorf("%q", b)
	}
}
