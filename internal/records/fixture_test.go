package records

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/infra/git"
	"github.com/franwerner/open-record/internal/store"
)

// The fixture is a small store built through the use cases themselves: two
// components, one actor, a concern level, a decision and a flow spec started
// by the actor. Every test starts from it and states only what it changes.

const (
	decision = "decisions/api/data/storage.md"
	flowSpec = "specs/flow/upload.md"
)

const decisionBody = "## Context\n\nx\n\n## Decision\n\nx\n\n## Alternatives\n\nx\n\n## Consequences\n\nx\n"

const flowBody = "## Purpose\n\n@actor:visitor uploads a file.\n\n## Main flow\n\n1. @actor:visitor sends the file.\n" +
	"2. The system stores it.\n\n## Branches\n\n- **[2] The file is too large** → 413, nothing is stored.\n\n" +
	"## Scenarios\n\n### Scenario: Upload succeeds\n\n- **GIVEN** a\n- **WHEN** b\n- **THEN** c\n"

func fixtureStore(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	for _, dir := range []string{"src/api", "src/web"} {
		if err := os.MkdirAll(filepath.Join(repo, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	must(t, func() error {
		_, err := AddComponent(repo, "api", []string{"src/api"}, "API", "the server")
		return err
	})
	must(t, func() error {
		_, err := AddComponent(repo, "web", []string{"src/web"}, "Web", "the client")
		return err
	})
	must(t, func() error {
		return AddActor(repo, store.Actor{ID: "visitor", Kind: store.ActorHuman, Description: "someone browsing"})
	})
	must(t, func() error { _, err := AddLevel(repo, "decisions/api/data", "Data", "where data lives"); return err })
	must(t, func() error { _, err := AddLevel(repo, "specs/flow", "", ""); return err })
	writeOK(t, repo, WriteInput{Target: decision, Fields: Fields{Title: "t", Description: "where files live", Status: "accepted"}, Body: decisionBody})
	writeOK(t, repo, WriteInput{Target: flowSpec, Fields: Fields{
		Title: "t", Description: "upload a file", Status: "accepted", Components: []string{"api"}, InitiatedBy: []string{"visitor"},
	}, Body: flowBody})

	report, err := Validate(git.Runner{}, repo, "")
	if err != nil {
		t.Fatal(err)
	}
	if finding.HasError(report.Findings) {
		t.Fatalf("the fixture store does not validate: %v", report.Findings)
	}
	return repo
}

func must(t *testing.T, step func() error) {
	t.Helper()
	if err := step(); err != nil {
		t.Fatal(err)
	}
}

func writeOK(t *testing.T, repo string, in WriteInput) Written {
	t.Helper()
	written, rejected, err := Write(repo, in)
	if err != nil || rejected != nil {
		t.Fatalf("write %s: err %v, rejected %v", in.Target, err, rejected)
	}
	return written
}

func storeFile(repo, relative string) string {
	return filepath.Join(repo, store.Root, filepath.FromSlash(relative))
}

func read(t *testing.T, repo, relative string) string {
	t.Helper()
	raw, err := os.ReadFile(storeFile(repo, relative))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// snapshot is every file under .openrecord/ with its content, so a refused
// command can be shown to have left the store exactly as it was.
func snapshot(t *testing.T, repo string) map[string]string {
	t.Helper()
	files := map[string]string{}
	root := filepath.Join(repo, store.Root)
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		raw, readErr := os.ReadFile(path)
		files[strings.TrimPrefix(path, root)] = string(raw)
		return readErr
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func assertUnchanged(t *testing.T, before, after map[string]string) {
	t.Helper()
	if len(before) != len(after) {
		t.Fatalf("store has %d files, had %d", len(after), len(before))
	}
	for name, content := range before {
		if after[name] != content {
			t.Errorf("%s changed", name)
		}
	}
}

// usage asserts err is a usage finding whose message contains want.
func usage(t *testing.T, err error, want string) {
	t.Helper()
	assertFinding(t, err, finding.CodeUsage, want)
}

func assertFinding(t *testing.T, err error, code, want string) {
	t.Helper()
	var got finding.Finding
	if !errors.As(err, &got) {
		t.Fatalf("err = %v, want a %s finding", err, code)
	}
	if got.Code != code || !strings.Contains(got.Message, want) {
		t.Errorf("err = %s %q, want %s containing %q", got.Code, got.Message, code, want)
	}
}

// tamper rewrites a stored file's content behind the tool's back.
func tamper(t *testing.T, repo, relative, old, replacement string) {
	t.Helper()
	content := read(t, repo, relative)
	if !strings.Contains(content, old) {
		t.Fatalf("%s does not contain %q", relative, old)
	}
	if err := os.WriteFile(storeFile(repo, relative), []byte(strings.Replace(content, old, replacement, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}
