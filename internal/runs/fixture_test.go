package runs

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/franwerner/open-record/internal/check"
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/infra/dirs"
	"github.com/franwerner/open-record/internal/infra/git"
	"github.com/franwerner/open-record/internal/store"
	"github.com/franwerner/open-record/internal/verify"
)

// The fixture is a small store written straight through the store package:
// one component owning src/api, two accepted decisions under it (cache
// depends on storage) and one check enforcing cache. The ports are fakes:
// nothing here starts a process — git answers from fakeGit, a prepare
// command and a check from fake shells, the time from a fixed clock.

const (
	baseDecision  = "decisions/api/storage.md"
	childDecision = "decisions/api/cache.md"
)

const decisionBody = "## Context\n\nx\n\n## Decision\n\nx\n\n## Alternatives\n\nx\n\n## Consequences\n\nx\n"

func runsStore(t *testing.T) string {
	t.Helper()
	repo := filepath.Join(t.TempDir(), "app")
	if err := os.MkdirAll(filepath.Join(repo, "src/api"), 0o755); err != nil {
		t.Fatal(err)
	}
	components := store.Components{Components: []store.Component{{ID: "api", Paths: []string{"src/api"}}}}
	if err := components.Save(repo); err != nil {
		t.Fatal(err)
	}
	writeFile(t, repo, "decisions/api/"+store.IndexFile, store.RenderIndex(store.Index{Title: "api", Description: "d"}))
	writeRecord(t, repo, baseDecision, store.Record{Title: "t", Description: "where", Status: "accepted", Body: decisionBody})
	writeRecord(t, repo, childDecision, store.Record{
		Title: "t", Description: "cache", Status: "accepted", Body: decisionBody, DependsOn: []string{baseDecision},
	})
	checks := store.Checks{Checks: []store.Check{{ID: "unit", Command: "run-unit", JustifiedBy: baseDecision, Enforces: []string{childDecision}}}}
	if err := checks.Save(repo); err != nil {
		t.Fatal(err)
	}
	mustValidate(t, repo)
	return repo
}

func mustValidate(t *testing.T, repo string) {
	t.Helper()
	findings, err := check.Store(repo, store.Coordinate{}, git.Runner{})
	if err != nil {
		t.Fatal(err)
	}
	if finding.HasError(findings) {
		t.Fatalf("the fixture store does not validate: %v", findings)
	}
}

func writeRecord(t *testing.T, repo, relative string, record store.Record) {
	t.Helper()
	coordinate, err := store.ParseCoordinate(path.Dir(relative))
	if err != nil {
		t.Fatal(err)
	}
	record.BodyHash = store.BodyHash(record.Body)
	writeFile(t, repo, relative, store.RenderRecord(record, coordinate.Kind))
}

func writeFile(t *testing.T, repo, relative string, content []byte) {
	t.Helper()
	full := filepath.Join(repo, store.Root, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, content, 0o644); err != nil {
		t.Fatal(err)
	}
}

// fakeGit answers like a repository with one commit and a clean working
// tree when repo is true, and like no repository at all otherwise. It
// records every Combined and Run call, creates the worktree directory on
// `worktree add` and removes it on `worktree remove`.
type fakeGit struct {
	repo  bool
	calls []string
}

func (g *fakeGit) IsRepo(string) bool { return g.repo }

func (g *fakeGit) Output(dir string, args ...string) ([]byte, error) {
	if !g.repo {
		return nil, errors.New("not a git repository")
	}
	joined := strings.Join(args, " ")
	switch {
	case joined == "rev-parse HEAD":
		return []byte("abc123\n"), nil
	case joined == "rev-parse --show-toplevel":
		return []byte(dir + "\n"), nil
	case args[0] == "rev-parse":
		return nil, errors.New("exit status 1")
	}
	return nil, nil
}

func (g *fakeGit) Combined(dir string, args ...string) ([]byte, error) {
	g.calls = append(g.calls, strings.Join(args, " "))
	if !g.repo {
		return nil, errors.New("not a git repository")
	}
	switch {
	case len(args) > 5 && args[0] == "worktree" && args[1] == "add":
		return nil, os.MkdirAll(args[5], 0o755)
	case args[0] == "worktree" && args[1] == "remove":
		return nil, os.RemoveAll(args[len(args)-1])
	}
	return nil, nil
}

func (g *fakeGit) Run(string, ...string) error {
	return errors.New("exit status 1")
}

// fakeShell fails every command listed in failing, printing its name.
type fakeShell struct {
	ran     []string
	failing map[string]bool
}

func (s *fakeShell) Combined(dir, command string) ([]byte, error) {
	s.ran = append(s.ran, command)
	if s.failing[command] {
		return []byte(command + ": not found\n"), errors.New("exit status 127")
	}
	return nil, nil
}

// checkShell is verify's Shell: a check passes unless listed in failing.
type checkShell struct {
	ran     []string
	failing map[string]bool
}

func (s *checkShell) Run(dir, command string) error {
	s.ran = append(s.ran, command)
	if s.failing[command] {
		return errors.New("exit status 1")
	}
	return nil
}

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time        { return c.now }
func (c fixedClock) Sleep(d time.Duration) {}

type fakes struct {
	git    *fakeGit
	shell  *fakeShell
	checks *checkShell
}

func newDeps() (Deps, fakes) {
	f := fakes{
		git:    &fakeGit{},
		shell:  &fakeShell{failing: map[string]bool{}},
		checks: &checkShell{failing: map[string]bool{}},
	}
	clock := fixedClock{now: time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)}
	return Deps{Git: f.git, Shell: f.shell, Clock: clock, Dirs: dirs.Local{}, Checks: verify.Deps{Shell: f.checks, Clock: clock}}, f
}

// openRun saves an open run with no worktree (the main checkout works for
// it) whose plan holds records, the way `run start` leaves one before
// worktrees existed.
func openRun(t *testing.T, repo, id string, records ...string) {
	t.Helper()
	run := store.Run{ID: id, Scope: records, Commit: "abc123", State: store.RunStateOpen, Created: "2026-03-04"}
	if err := run.Save(repo); err != nil {
		t.Fatal(err)
	}
	plan := store.Plan{Records: []store.PlanRecord{}, OutsideScope: []store.OutsideScopeRecord{}}
	for _, record := range records {
		plan.Records = append(plan.Records, store.PlanRecord{Path: record, Status: "accepted", Compliance: store.StateUnknown})
	}
	if err := plan.Save(repo, id); err != nil {
		t.Fatal(err)
	}
}

func setTasks(t *testing.T, d Deps, repo, runID, tasks string) {
	t.Helper()
	read := func() ([]byte, error) { return []byte(tasks), nil }
	if _, err := SetTasks(d, SetTasksInput{Main: repo, RunID: runID, Read: read}); err != nil {
		t.Fatal(err)
	}
}

func taskState(t *testing.T, repo, runID, taskID string) string {
	t.Helper()
	execution, err := store.LoadTaskExecution(repo, runID, taskID)
	if err != nil {
		t.Fatal(err)
	}
	return execution.State
}

func codeOf(err error) string {
	var item finding.Finding
	if errors.As(err, &item) {
		return item.Code
	}
	return ""
}
