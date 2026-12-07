package store

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestGrantsAccumulatePerSession(t *testing.T) {
	repo := t.TempDir()
	if err := AddGrant(repo, "s1", Grant{
		ID: "20261207T090000Z-aaaaaa", Source: "search",
		Records: []string{"decisions/api/x.md", "specs/flow/y.md"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := AddGrant(repo, "s1", Grant{
		ID: "20261207T090100Z-bbbbbb", Source: "impact",
		Records: []string{"specs/flow/y.md", "decisions/api/z.md"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := AddGrant(repo, "s2", Grant{
		ID: "20261207T090200Z-cccccc", Source: "search",
		Records: []string{"decisions/other/w.md"},
	}); err != nil {
		t.Fatal(err)
	}

	got, err := GrantedRecords(repo, "s1")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"decisions/api/x.md": true, "specs/flow/y.md": true, "decisions/api/z.md": true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("s1 grants: got %v, want %v", got, want)
	}
	if got, _ := GrantedRecords(repo, "s2"); !reflect.DeepEqual(got, map[string]bool{"decisions/other/w.md": true}) {
		t.Errorf("another session's grants leaked or were lost: %v", got)
	}
	if got, err := GrantedRecords(repo, "never-seen"); err != nil || len(got) != 0 {
		t.Errorf("a session with no grants: got %v, %v", got, err)
	}

	ignore, err := os.ReadFile(filepath.Join(repo, Root, GrantsDir, ".gitignore"))
	if err != nil || string(ignore) != "*\n" {
		t.Errorf("grants must carry their own .gitignore: %q, %v", ignore, err)
	}
}

func TestGrantRefusesAnUnsafeSessionOrID(t *testing.T) {
	repo := t.TempDir()
	for _, bad := range []struct{ session, id string }{{"../x", "a"}, {"", "a"}, {"s", "../a"}, {"s", ""}} {
		if err := AddGrant(repo, bad.session, Grant{ID: bad.id, Source: "search", Records: []string{"decisions/a.md"}}); err == nil {
			t.Errorf("session %q id %q: want an error", bad.session, bad.id)
		}
	}
	if err := AddGrant(repo, "s", Grant{ID: "a", Source: "../x", Records: []string{"decisions/a.md"}}); err == nil {
		t.Error("an unsafe source: want an error")
	}
	if _, err := GrantedRecords(repo, "../x"); err == nil {
		t.Error("reading an unsafe session must fail")
	}
}

func TestMirrorNeverCarriesGrants(t *testing.T) {
	if !ignoredStoreEntries[GrantsDir] {
		t.Errorf("%s lives in the main checkout only and must never be mirrored into a worktree", GrantsDir)
	}
}
