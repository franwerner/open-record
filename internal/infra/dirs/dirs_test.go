package dirs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLocalCreatesEveryMissingParent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "a", "b")
	if err := (Local{}).MkdirAll(dir); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		t.Fatalf("stat %s: %v, %v", dir, info, err)
	}
}
