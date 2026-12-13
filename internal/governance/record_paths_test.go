package governance

import (
	"reflect"
	"testing"
)

// recordPaths is the scope of a ranked impact: every record its output
// names, at any depth, sorted — never a script a scenario is verified by.
func TestRecordPathsNamesEveryRecordAndNothingElse(t *testing.T) {
	out := Output{
		"record":      RecordRef{Path: "decisions/api/asked.md"},
		"depends_on":  []any{map[string]any{"path": "decisions/api/base.md", "children": []any{map[string]any{"path": "specs/flow/deep.md"}}}},
		"served_by":   []RecordRef{{Path: "specs/flow/served.md"}},
		"verified_by": []map[string]any{{"path": "scripts/check.sh"}},
	}
	got, err := recordPaths(out)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"decisions/api/asked.md", "decisions/api/base.md", "specs/flow/deep.md", "specs/flow/served.md"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("record paths %v, want %v (records only, never a script)", got, want)
	}
}
