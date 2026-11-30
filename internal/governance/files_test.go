package governance

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/franwerner/open-record/internal/infra/git"
)

func TestFilesGovernanceFollowsFileToComponentToRecords(t *testing.T) {
	repo := governedStore(t)
	owners, decisions, specs, err := FilesGovernance(git.Runner{}, repo, []string{"src/api/upload.go", "docs/readme.md"})
	if err != nil {
		t.Fatal(err)
	}

	wantOwners := map[string][]string{"src/api/upload.go": {"api"}, "docs/readme.md": {}}
	if !reflect.DeepEqual(owners, wantOwners) {
		t.Errorf("owners = %v, want %v", owners, wantOwners)
	}

	wantDecisions := map[string][]FileDecisionRef{"api": {
		{
			Path: childDecision, Status: "accepted", Description: "cache in front",
			VerifiedBy: []CheckRef{{ID: enforcingID, Command: "true"}}, AnnotatedIn: []string{},
		},
		{
			Path: baseDecision, Status: "accepted", Description: "where files live",
			VerifiedBy: []CheckRef{}, AnnotatedIn: []string{},
		},
	}}
	if !reflect.DeepEqual(decisions, wantDecisions) {
		t.Errorf("decisions = %#v, want %#v", decisions, wantDecisions)
	}

	// The quality spec names only `web`, which owns none of the files: it is
	// here one hop further, because it qualifies a spec that is.
	wantSpecs := []FileSpecRef{
		{
			Path: flowSpec, Status: "accepted", Description: "upload a file", Components: []string{"api"},
			VerifiedBy: []CheckRef{}, AnnotatedIn: []string{}, Scenarios: map[string][]string{"upload-succeeds": {}},
		},
		{
			Path: qualitySpec, Status: "accepted", Description: "uploads are fast", Components: []string{"web"},
			Qualifies: []string{flowSpec}, VerifiedBy: []CheckRef{}, AnnotatedIn: []string{},
			Scenarios: map[string][]string{"large-file-upload": {}},
			Verification: map[string]VerificationEntry{"large-file-upload": {
				Checks: []CheckRef{}, Sandboxes: []string{}, VerifiedIn: "pre-release",
			}},
		},
	}
	if !reflect.DeepEqual(specs, wantSpecs) {
		t.Errorf("specs = %#v, want %#v", specs, wantSpecs)
	}
}

func TestFilesGovernanceNeverFollowsAQualifiesLinkBackwards(t *testing.T) {
	repo := governedStore(t)
	_, _, specs, err := FilesGovernance(git.Runner{}, repo, []string{"src/web/page.ts"})
	if err != nil {
		t.Fatal(err)
	}
	if len(specs) != 1 || specs[0].Path != qualitySpec {
		t.Errorf("specs = %#v, want only %s: the flow it qualifies names no component of these files", specs, qualitySpec)
	}
}

func TestImpactFilesKeepsItsSectionOrder(t *testing.T) {
	repo := governedStore(t)
	output, rejected, err := ImpactFiles(git.Runner{}, repo, []string{"docs/readme.md"}, []string{"specs"})
	if err != nil || rejected != nil {
		t.Fatalf("impact --files failed: err=%v rejected=%v", err, rejected)
	}
	raw, err := json.Marshal(output)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"files":{"docs/readme.md":[]},"specs":[]}`; string(raw) != want {
		t.Errorf("impact --files --only specs:\n got %s\nwant %s", raw, want)
	}
}
