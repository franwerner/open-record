package runs

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

const (
	coverageSpec  = "specs/flow/sign-up.md"
	coverageOther = "decisions/api/contracts/versioning.md"
)

// coverageFixture is the project fixture with every scenario of the sign-up
// spec annotated in one committed test file, and a run with one task over
// that spec, already started, and a second task over an unrelated decision.
// It returns the repository, the run id, the
// worktree and the spec's anchors.
func coverageFixture(t *testing.T) (repo, id, wt string, anchors []string) {
	t.Helper()
	repo = harness.Project(t)
	impact := harness.Decode[struct {
		Scenarios map[string][]string `json:"scenarios"`
	}](t, harness.MustRun(t, repo, "impact", coverageSpec))
	for anchor := range impact.Scenarios {
		anchors = append(anchors, anchor)
	}
	sort.Strings(anchors)
	if len(anchors) < 2 {
		t.Fatalf("%s has %d scenarios: the fixture needs at least two", coverageSpec, len(anchors))
	}
	if err := os.WriteFile(filepath.Join(repo, "src", "api", "signup_test.go"), []byte(annotations(anchors...)), 0o644); err != nil {
		t.Fatal(err)
	}
	harness.GitCommit(t, repo)

	id, wt = harness.StartRunTasks(t, repo, []string{coverageSpec, coverageOther}, []map[string]any{
		harness.Task("signup", coverageSpec), harness.Task("other", coverageOther),
	})
	harness.MustRun(t, repo, "run", "task", "start", id, "signup")
	return repo, id, wt, anchors
}

func annotations(anchors ...string) string {
	var out strings.Builder
	out.WriteString("package api\n\n")
	for _, anchor := range anchors {
		out.WriteString("// @record:" + coverageSpec + "#" + anchor + "\n")
	}
	return out.String()
}

func writeIn(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRunTaskDoneRefusesALostScenario(t *testing.T) {
	repo, id, wt, anchors := coverageFixture(t)
	// The test for the first scenario is gone; the rest stay.
	writeIn(t, wt, "src/api/signup_test.go", annotations(anchors[1:]...))

	code, stdout, stderr := harness.Run(t, repo, "run", "task", "done", id, "signup")
	if code == harness.ExitOK {
		t.Fatalf("run task done closed a task that left %s#%s with no test: %s", coverageSpec, anchors[0], stdout)
	}
	if !strings.Contains(stderr, "task-coverage-lost") || !strings.Contains(stderr, coverageSpec+"#"+anchors[0]) {
		t.Errorf("the refusal does not name the lost scenario %s#%s: %s", coverageSpec, anchors[0], stderr)
	}
	if got := taskState(t, repo, id, "signup"); got != "in_progress" {
		t.Errorf("task state = %q after a refused close, want in_progress", got)
	}
	if _, ok := worktreeCompliance(t, wt, coverageSpec); ok {
		t.Errorf("a refused close wrote compliance")
	}

	// Putting the test back lets it close.
	writeIn(t, wt, "src/api/signup_test.go", annotations(anchors...))
	harness.MustRun(t, repo, "run", "task", "done", id, "signup")
}

func TestRunTaskDoneAllowsMovingATest(t *testing.T) {
	repo, id, wt, anchors := coverageFixture(t)
	// The first scenario's test moves to another file: still covered.
	writeIn(t, wt, "src/api/signup_test.go", annotations(anchors[1:]...))
	writeIn(t, wt, "src/api/signup_more_test.go", annotations(anchors[0]))

	harness.MustRun(t, repo, "run", "task", "done", id, "signup")
}

func TestRunTaskDoneAllowsAddingTests(t *testing.T) {
	repo, id, wt, anchors := coverageFixture(t)
	writeIn(t, wt, "src/api/signup_extra_test.go", annotations(anchors[0]))

	harness.MustRun(t, repo, "run", "task", "done", id, "signup")
}

func TestRunTaskDoneRefusesALostScenarioOfAnotherRecord(t *testing.T) {
	repo, id, wt, anchors := coverageFixture(t)

	// A task over a different record still may not drop this spec's tests.
	harness.MustRun(t, repo, "run", "task", "done", id, "signup")
	harness.MustRun(t, repo, "run", "task", "start", id, "other")
	if err := os.Remove(filepath.Join(wt, "src", "api", "signup_test.go")); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := harness.Run(t, repo, "run", "task", "done", id, "other")
	if code == harness.ExitOK {
		t.Fatalf("run task done closed a task that removed every test of %s: %s", coverageSpec, stdout)
	}
	for _, anchor := range anchors {
		if !strings.Contains(stderr, coverageSpec+"#"+anchor) {
			t.Errorf("the refusal does not name %s#%s: %s", coverageSpec, anchor, stderr)
		}
	}
}
