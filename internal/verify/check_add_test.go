package verify

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/store"
)

// A check with nothing to run verifies nothing, and one with no
// justification floats with no origin: both are refused before checks.json
// is read, and the store is left as it was.
func TestAddCheckRefusesAMissingCommandOrJustification(t *testing.T) {
	cases := []struct {
		item store.Check
		want string
	}{
		{store.Check{ID: "lint", Command: "  ", JustifiedBy: "decisions/api/x.md"}, "check add needs --command"},
		{store.Check{ID: "lint", Command: "make lint", JustifiedBy: " "}, "check add needs --justified-by"},
	}
	for _, c := range cases {
		repo := verifyStore(t)
		before, _ := os.ReadFile(filepath.Join(repo, store.ChecksFile))
		_, err := AddCheck(repo, c.item)
		if got := usageMessage(t, err); !strings.Contains(got, c.want) {
			t.Errorf("AddCheck(%+v) = %q, want %q", c.item, got, c.want)
		}
		if after, _ := os.ReadFile(filepath.Join(repo, store.ChecksFile)); string(after) != string(before) {
			t.Errorf("checks.json changed for %+v", c.item)
		}
	}
}
