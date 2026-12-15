package governance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

// forReview is `impact --files --for-review`'s output.
type forReview struct {
	Files   map[string][]string `json:"files"`
	Records []struct {
		Path        string `json:"path"`
		Title       string `json:"title"`
		Description string `json:"description"`
	} `json:"records"`
	Discarded int    `json:"discarded"`
	Model     string `json:"model"`
	ID        string `json:"id"`
}

const reviewFile = "src/api/handlers/upload.go"

// The worker gets every record impact names for the files, minus what the
// filter model discards, as path, title and description only.
func TestImpactForReviewHandsTheWholeScopeMinusWhatTheFilterDiscards(t *testing.T) {
	repo := impactFilesFixture(t)
	scope := impactRecordSet(t, repo, reviewFile)
	env := harness.StubFilter(t, "", "Go is the implementation language")

	stdout := harness.MustRunWith(t, repo, env, "impact", "--files", reviewFile, "--for-review", "--context", "accept larger uploads")

	var raw map[string]any
	if err := json.Unmarshal([]byte(stdout), &raw); err != nil {
		t.Fatal(err)
	}
	keys := make([]string, 0, len(raw))
	for key := range raw {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	if strings.Join(keys, ",") != "discarded,files,id,model,records" {
		t.Errorf("keys = %v, want only discarded, files, id, model, records", keys)
	}
	out := harness.Decode[forReview](t, stdout)
	var got []string
	for _, record := range out.Records {
		got = append(got, record.Path)
		if record.Title == "" || record.Description == "" {
			t.Errorf("%s has no title or description: %+v", record.Path, record)
		}
		if record.Title == "Go is the implementation language" {
			t.Errorf("the discarded record was handed over: %s", record.Path)
		}
	}
	if len(got) != len(scope)-1 || out.Discarded != 1 {
		t.Errorf("handed %d and discarded %d of a scope of %d; want all but the one discarded", len(got), out.Discarded, len(scope))
	}
	for _, path := range got {
		if !harness.Contains(scope, path) {
			t.Errorf("%s is not in impact's scope", path)
		}
	}
	if out.Model != "anthropic/claude-haiku-5.5" || out.ID == "" || !reflect.DeepEqual(out.Files[reviewFile], []string{"api", "root"}) {
		t.Errorf("model %q, id %q, files %v", out.Model, out.ID, out.Files)
	}
}

// The list is reviewed like a search, and only what the review marks is
// granted.
func TestImpactForReviewGrantsOnlyWhatTheReviewMarks(t *testing.T) {
	repo := impactFilesFixture(t)
	env := harness.MergeEnv(harness.StubFilter(t, ""), []string{"CLAUDE_CODE_SESSION_ID=session-review"})
	out := harness.Decode[forReview](t, harness.MustRunWith(t, repo, env, "impact", "--files", reviewFile, "--for-review", "--context", "c"))
	grants := filepath.Join(repo, ".openrecord", ".grants")
	if _, err := os.Stat(grants); !os.IsNotExist(err) {
		t.Fatalf("impact --for-review granted before any review: %v", err)
	}

	governs := out.Records[0].Path
	harness.MustRunWith(t, repo, env, "review", "mark", out.ID, governs, "--verdict", "governs", "--reason", "the upload limit lives here")

	raw, err := os.ReadFile(filepath.Join(grants, "session-review", "review-"+out.ID+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var grant struct {
		Records []string `json:"records"`
	}
	if err := json.Unmarshal(raw, &grant); err != nil {
		t.Fatal(err)
	}
	if strings.Join(grant.Records, ",") != governs {
		t.Errorf("granted %v, want only %s", grant.Records, governs)
	}
}

// A filter model that does not answer what it is asked fails the command:
// nothing is handed over unfiltered and nothing is stored.
func TestImpactForReviewFailsWithoutAValidAnswer(t *testing.T) {
	for name, env := range map[string][]string{
		"invalid answer": nil,
		"no key":         {"OPENROUTER_API_KEY="},
	} {
		repo := impactFilesFixture(t)
		if env == nil {
			env = harness.StubFilter(t, "I would keep them all.")
		}
		code, stdout, stderr := harness.RunWith(t, repo, env, "impact", "--files", reviewFile, "--for-review", "--context", "c")
		if code != harness.ExitFailure || !strings.Contains(stderr, `"filter-unavailable"`) || stdout != "" {
			t.Errorf("%s: exit %d, stdout %q, stderr %s; want filter-unavailable and no output", name, code, stdout, stderr)
		}
		if _, err := os.Stat(filepath.Join(repo, ".openrecord", ".searches")); !os.IsNotExist(err) {
			t.Errorf("%s: a search was stored: %v", name, err)
		}
	}
}

func TestImpactForReviewUsageErrors(t *testing.T) {
	repo := impactFilesFixture(t)
	env := harness.StubFilter(t, "")
	for name, args := range map[string][]string{
		"no --context": {"--files", reviewFile, "--for-review"},
		"--literal":    {"--files", reviewFile, "--for-review", "--context", "c", "--literal", "upload"},
		"--only":       {"--files", reviewFile, "--for-review", "--context", "c", "--only", "specs"},
		"no --files":   {"decisions/root/structure/go.md", "--for-review", "--context", "c"},
	} {
		code, _, stderr := harness.RunWith(t, repo, env, append([]string{"impact"}, args...)...)
		if code != harness.ExitFailure || !strings.Contains(stderr, `"usage"`) {
			t.Errorf("%s: exit %d, %s; want a usage failure", name, code, stderr)
		}
	}
}
