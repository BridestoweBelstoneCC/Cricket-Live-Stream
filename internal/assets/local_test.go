package assets

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadStaysInTheAppFolder(t *testing.T) {
	saved := Dir()
	t.Cleanup(func() { SetDir(saved) })
	top := t.TempDir()
	os.WriteFile(filepath.Join(top, "secret.png"), []byte("x"), 0o600)
	os.Mkdir(filepath.Join(top, "app"), 0o755)
	SetDir(filepath.Join(top, "app"))
	for _, n := range []string{"../secret.png", "brand/../../secret.png", filepath.Join(top, "secret.png")} {
		if _, err := Read(n); err == nil {
			t.Errorf("read %s", n)
		}
	}
	if _, err := Read("overlay.html"); err != nil {
		t.Error(err)
	}
}
