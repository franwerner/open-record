package runs

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/franwerner/open-record/internal/store"
)

func TestPrunePendingSessionsRemovesOnlyPhotosOlderThanMaxAge(t *testing.T) {
	repo := t.TempDir()
	dir := filepath.Join(repo, filepath.FromSlash(store.PendingSessionsDir))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	stale := filepath.Join(dir, "stale.json")
	fresh := filepath.Join(dir, "fresh.json")
	for path, age := range map[string]time.Duration{stale: PendingSessionMaxAge + time.Minute, fresh: PendingSessionMaxAge - time.Minute} {
		if err := os.WriteFile(path, []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, now.Add(-age), now.Add(-age)); err != nil {
			t.Fatal(err)
		}
	}

	prunePendingSessions(repo, PendingSessionMaxAge, now)

	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("stale photo still there (err = %v)", err)
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Errorf("fresh photo removed: %v", err)
	}
}

func TestPrunePendingSessionsWithoutAPendingDirDoesNothing(t *testing.T) {
	prunePendingSessions(t.TempDir(), PendingSessionMaxAge, time.Now())
}
