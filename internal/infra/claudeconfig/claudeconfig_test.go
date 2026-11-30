package claudeconfig

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestFilesRoundTripsAndReportsAMissingFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "a", "b")
	path := filepath.Join(dir, "settings.json")
	var files Files
	if _, err := files.ReadFile(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing file: err = %v, want fs.ErrNotExist", err)
	}
	if err := files.MkdirAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := files.WriteFile(path, []byte("{}\n")); err != nil {
		t.Fatal(err)
	}
	got, err := files.ReadFile(path)
	if err != nil || string(got) != "{}\n" {
		t.Fatalf("ReadFile = %q, %v", got, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o644 {
		t.Errorf("mode = %v, %v; want 0644", info.Mode().Perm(), err)
	}
}
