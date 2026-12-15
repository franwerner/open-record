package governance

import (
	"encoding/json"
	"sort"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

// impactRecordSet is every record path an unranked `impact --files` names.
func impactRecordSet(t *testing.T, repo string, files ...string) []string {
	t.Helper()
	stdout := harness.MustRun(t, repo, append([]string{"impact", "--files"}, files...)...)
	var tree any
	if err := json.Unmarshal([]byte(stdout), &tree); err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	var walk func(any)
	walk = func(node any) {
		switch value := node.(type) {
		case map[string]any:
			if path, ok := value["path"].(string); ok && strings.HasSuffix(path, ".md") {
				found[path] = true
			}
			for _, child := range value {
				walk(child)
			}
		case []any:
			for _, child := range value {
				walk(child)
			}
		}
	}
	walk(tree)
	paths := make([]string, 0, len(found))
	for path := range found {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

// Plain impact asks no model anything, and the flags of the ranking it used
// to do are refused, never quietly ignored.
func TestImpactTakesATaskOnlyForReview(t *testing.T) {
	repo := impactFilesFixture(t)
	file := []string{"impact", "--files", "src/api/handlers/upload.go"}
	for name, args := range map[string][]string{
		"--context alone":         append(file[:3:3], "--context", "accept larger uploads"),
		"blank --context":         append(file[:3:3], "--context", ""),
		"--question":              append(file[:3:3], "--context", "c", "--question", "upload size"),
		"--literal":               append(file[:3:3], "--literal", "upload"),
		"--question for review":   append(file[:3:3], "--for-review", "--context", "c", "--question", "upload size"),
		"--context with a record": {"impact", "decisions/root/structure/go.md", "--context", "c"},
	} {
		code, stdout, stderr := harness.RunWith(t, repo, harness.StubReviewer(t, harness.Reviewer{}), args...)
		if code != harness.ExitFailure || !strings.Contains(stderr, `"usage"`) || stdout != "" {
			t.Errorf("%s: exit %d, stdout %q, stderr %s; want a usage failure", name, code, stdout, stderr)
		}
	}
}
