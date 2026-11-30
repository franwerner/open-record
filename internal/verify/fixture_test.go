package verify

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
	"github.com/franwerner/open-record/internal/infra/git"
	"github.com/franwerner/open-record/internal/store"
)

// The fixture is a small store written straight through the store package:
// one component, two decisions under it, four checks enforcing the later
// decision (one taking `{files}`, one needing the sandbox) and one sandbox
// with setup, start, ready.http, one exercise and stop. The ports are fakes:
// nothing here starts a process, opens a socket or sleeps.

const (
	baseDecision  = "decisions/api/storage.md"
	childDecision = "decisions/api/cache.md"
	sandboxID     = "app"
	readyURL      = "http://127.0.0.1:1/health"
)

const decisionBody = "## Context\n\nx\n\n## Decision\n\nx\n\n## Alternatives\n\nx\n\n## Consequences\n\nx\n"

func verifyStore(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()

	components := store.Components{Components: []store.Component{{ID: "api", Paths: []string{"src/api"}}}}
	if err := os.MkdirAll(filepath.Join(repo, "src/api"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := components.Save(repo); err != nil {
		t.Fatal(err)
	}
	writeFile(t, repo, "decisions/api/"+store.IndexFile, store.RenderIndex(store.Index{Title: "api", Description: "d"}))
	writeRecord(t, repo, baseDecision, store.Record{Title: "t", Description: "where", Status: "accepted", Body: decisionBody})
	writeRecord(t, repo, childDecision, store.Record{
		Title: "t", Description: "cache", Status: "accepted", Body: decisionBody, DependsOn: []string{baseDecision},
	})

	sandboxes := store.Sandboxes{Sandboxes: []store.Sandbox{{
		ID: sandboxID, Description: "the app", Components: []string{"api"},
		Setup: []string{"setup-db"}, Start: "start-app",
		Ready:    store.Ready{Http: readyURL, Timeout: 3},
		Exercise: []string{"exercise-app"},
		Logs:     store.Logs{Source: "app.log", Format: store.DefaultLogsFormat},
		Stop:     "stop-app",
	}}}
	if err := sandboxes.Save(repo); err != nil {
		t.Fatal(err)
	}

	enforce := func(id, command, needs string) store.Check {
		return store.Check{ID: id, Command: command, JustifiedBy: baseDecision, Enforces: []string{childDecision}, Needs: needs}
	}
	checks := store.Checks{Checks: []store.Check{
		enforce("unit", "run-unit", ""),
		enforce("lint", "run-lint {files}", ""),
		enforce("e2e", "run-e2e", sandboxID),
		enforce("broken", "run-broken", ""),
	}}
	if err := checks.Save(repo); err != nil {
		t.Fatal(err)
	}

	findings, err := check.Store(repo, store.Coordinate{}, git.Runner{})
	if err != nil {
		t.Fatal(err)
	}
	if finding.HasError(findings) {
		t.Fatalf("the fixture store does not validate: %v", findings)
	}
	return repo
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

// fakeShell records every command it is asked to run, in order, and fails
// the ones listed in failing.
type fakeShell struct {
	ran     []string
	failing map[string]bool
}

func (s *fakeShell) Run(dir, command string) error {
	s.ran = append(s.ran, command)
	if s.failing[command] {
		return errors.New("exit status 1")
	}
	return nil
}

// fakeClock advances only when Sleep is called, so a ready timeout elapses
// instantly.
type fakeClock struct {
	now   time.Time
	slept time.Duration
}

func (c *fakeClock) Now() time.Time { return c.now }

func (c *fakeClock) Sleep(d time.Duration) {
	c.now = c.now.Add(d)
	c.slept += d
}

// fakeHTTP answers each probe with the next status in statuses, repeating
// the last one; an empty list refuses every connection.
type fakeHTTP struct {
	statuses []int
	probes   int
}

func (h *fakeHTTP) Get(url string, timeout time.Duration) (int, error) {
	h.probes++
	if len(h.statuses) == 0 {
		return 0, errors.New("connection refused")
	}
	index := h.probes - 1
	if index >= len(h.statuses) {
		index = len(h.statuses) - 1
	}
	return h.statuses[index], nil
}

// fakeGit answers `git status` with status and `git log` with logRef; any
// other command returns diff.
type fakeGit struct {
	repo   bool
	status string
	logRef string
	diff   string
}

func (g fakeGit) IsRepo(dir string) bool { return g.repo }

func (g fakeGit) Output(dir string, args ...string) ([]byte, error) {
	switch args[0] {
	case "status":
		return []byte(g.status), nil
	case "log":
		return []byte(g.logRef), nil
	}
	return []byte(g.diff), nil
}

type fakes struct {
	shell *fakeShell
	clock *fakeClock
	http  *fakeHTTP
}

func newDeps(failing ...string) (Deps, fakes) {
	f := fakes{
		shell: &fakeShell{failing: map[string]bool{}},
		clock: &fakeClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		http:  &fakeHTTP{statuses: []int{200}},
	}
	for _, command := range failing {
		f.shell.failing[command] = true
	}
	return Deps{Shell: f.shell, Git: fakeGit{}, HTTP: f.http, Clock: f.clock}, f
}

func joined(values []string) string { return strings.Join(values, " | ") }
