package governance

import (
	"reflect"
	"testing"

	"github.com/franwerner/open-record/internal/store"
)

// Task 27: an impact query made in a session grants that session the records
// it returned — never the record it was asked about, which the agent named
// itself.
func TestGrantImpactGrantsWhatItReturnedButNotTheSubject(t *testing.T) {
	repo := t.TempDir()
	out := Output{
		"record":      RecordRef{Path: "decisions/api/asked.md"},
		"depends_on":  []any{map[string]any{"path": "decisions/api/base.md", "children": []any{map[string]any{"path": "specs/flow/deep.md"}}}},
		"served_by":   []RecordRef{{Path: "specs/flow/served.md"}},
		"verified_by": []map[string]any{{"path": "scripts/check.sh"}},
	}
	if err := GrantImpact(repo, "s1", "20261207T100000Z-abcdef", []string{"decisions/api/asked.md"}, out); err != nil {
		t.Fatal(err)
	}
	got, err := store.GrantedRecords(repo, "s1")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"decisions/api/base.md": true, "specs/flow/deep.md": true, "specs/flow/served.md": true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("granted %v, want %v (records only, never the subject or a script)", got, want)
	}
}
