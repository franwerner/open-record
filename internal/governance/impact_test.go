package governance

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/infra/git"
	"github.com/franwerner/open-record/internal/store"
)

func impactJSON(t *testing.T, output Output) string {
	t.Helper()
	raw, err := json.Marshal(output)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestImpactRecordOfADecision(t *testing.T) {
	repo := governedStore(t)
	output, rejected, err := ImpactRecord(git.Runner{}, repo, childDecision, nil)
	if err != nil || rejected != nil {
		t.Fatalf("impact failed: err=%v rejected=%v", err, rejected)
	}
	want := `{"record":{"path":"decisions/api/data/cache.md","status":"accepted","description":"cache in front"},` +
		`"serves":[{"path":"specs/flow/upload.md","status":"accepted","description":"upload a file"}],` +
		`"depends_on":[{"path":"decisions/api/data/storage.md","status":"accepted","description":"where files live","depends_on":[]}],` +
		`"dependents":[],` +
		`"verified_by":[{"id":"cache-lint","command":"true"}],` +
		`"annotated_in":[]}`
	if got := impactJSON(t, output); got != want {
		t.Errorf("decision impact:\n got %s\nwant %s", got, want)
	}
}

func TestImpactRecordOfTheDecisionOthersRestOn(t *testing.T) {
	repo := governedStore(t)
	output, _, err := ImpactRecord(git.Runner{}, repo, baseDecision, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []DependentNode{{Path: childDecision, Status: "accepted", Description: "cache in front", Dependents: []DependentNode{}}}
	if got := output["dependents"]; !reflect.DeepEqual(got, want) {
		t.Errorf("dependents = %#v, want %#v", got, want)
	}
}

func TestImpactRecordOfAFlowSpec(t *testing.T) {
	repo := governedStore(t)
	output, rejected, err := ImpactRecord(git.Runner{}, repo, flowSpec, nil)
	if err != nil || rejected != nil {
		t.Fatalf("impact failed: err=%v rejected=%v", err, rejected)
	}
	want := `{"record":{"path":"specs/flow/upload.md","status":"accepted","description":"upload a file"},` +
		`"initiated_by":[{"id":"visitor","kind":"human","description":"d"}],` +
		`"qualified_by":[{"path":"specs/quality/upload-speed.md","status":"accepted","description":"uploads are fast","qualifies":[],` +
		`"verification":{"large-file-upload":{"checks":[],"sandboxes":[],"verified_in":"pre-release"}}}],` +
		`"served_by":[{"path":"decisions/api/data/cache.md","status":"accepted","description":"cache in front",` +
		`"depends_on":[{"path":"decisions/api/data/storage.md","status":"accepted","description":"where files live","depends_on":[]}],"dependents":[]}],` +
		`"verified_by":[],"annotated_in":[],"scenarios":{"upload-succeeds":[]}}`
	if got := impactJSON(t, output); got != want {
		t.Errorf("flow impact:\n got %s\nwant %s", got, want)
	}
}

func TestImpactRecordOfAQualitySpec(t *testing.T) {
	repo := governedStore(t)
	output, _, err := ImpactRecord(git.Runner{}, repo, qualitySpec, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"record":{"path":"specs/quality/upload-speed.md","status":"accepted","description":"uploads are fast"},` +
		`"qualifies":[{"path":"specs/flow/upload.md","status":"accepted","description":"upload a file"}],` +
		`"served_by":[],"verified_by":[],"annotated_in":[],"scenarios":{"large-file-upload":[]},` +
		`"verification":{"large-file-upload":{"checks":[],"sandboxes":[],"verified_in":"pre-release"}}}`
	if got := impactJSON(t, output); got != want {
		t.Errorf("quality impact:\n got %s\nwant %s", got, want)
	}
}

func TestImpactRecordOnlyKeepsTheIdentityAndTheNamedSections(t *testing.T) {
	repo := governedStore(t)
	output, _, err := ImpactRecord(git.Runner{}, repo, childDecision, []string{"verified_by"})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"record":{"path":"decisions/api/data/cache.md","status":"accepted","description":"cache in front"},` +
		`"verified_by":[{"id":"cache-lint","command":"true"}]}`
	if got := impactJSON(t, output); got != want {
		t.Errorf("--only verified_by:\n got %s\nwant %s", got, want)
	}
}

func TestImpactRecordReportsAMissingRecordAsNotFound(t *testing.T) {
	repo := governedStore(t)
	for _, target := range []string{"decisions/api/data/missing.md", "decisions/nowhere/x/y.md", "loose.md"} {
		_, _, err := ImpactRecord(git.Runner{}, repo, target, nil)
		var reported finding.Finding
		if !errors.As(err, &reported) || reported.Code != finding.CodeRecordNotFound {
			t.Errorf("%s: err = %v, want a %s finding", target, err, finding.CodeRecordNotFound)
		}
	}
}

func TestImpactRefusesAStoreThatDoesNotValidate(t *testing.T) {
	repo := governedStore(t)
	broken := filepath.Join(repo, store.Root, filepath.FromSlash(baseDecision))
	raw, err := os.ReadFile(broken)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(broken, append(raw, []byte("edited by hand\n")...), 0o644); err != nil {
		t.Fatal(err)
	}

	output, rejected, err := ImpactRecord(git.Runner{}, repo, childDecision, nil)
	if err != nil || output != nil || !finding.HasError(rejected) {
		t.Errorf("record mode: output=%v rejected=%v err=%v, want only rejected findings", output, rejected, err)
	}
	output, rejected, err = ImpactFiles(git.Runner{}, repo, []string{"src/api/upload.go"}, nil)
	if err != nil || output != nil || !finding.HasError(rejected) {
		t.Errorf("files mode: output=%v rejected=%v err=%v, want only rejected findings", output, rejected, err)
	}
}

func TestValidateOnly(t *testing.T) {
	cases := []struct {
		mode  string
		only  []string
		valid bool
	}{
		{"record", nil, true},
		{"record", []string{"served_by", "scenarios"}, true},
		{"record", []string{"record"}, false},
		{"record", []string{"decisions"}, false},
		{"files", []string{"decisions", "specs"}, true},
		{"files", []string{"files"}, false},
		{"files", []string{"served_by"}, false},
	}
	for _, tc := range cases {
		err := ValidateOnly(tc.mode, tc.only)
		if (err == nil) != tc.valid {
			t.Errorf("ValidateOnly(%s, %v) = %v, want valid=%v", tc.mode, tc.only, err, tc.valid)
			continue
		}
		var reported finding.Finding
		if err != nil && (!errors.As(err, &reported) || reported.Code != finding.CodeUsage) {
			t.Errorf("ValidateOnly(%s, %v) = %v, want a usage finding", tc.mode, tc.only, err)
		}
	}
}

func TestOutputRefusesASectionOutsideItsModeOrder(t *testing.T) {
	if _, err := json.Marshal(Output{"record": 1, "unknown": 2}); err == nil {
		t.Error("an unordered section was marshalled silently")
	}
}
