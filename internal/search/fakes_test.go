package search

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// fakeEmbedder is Embedder in memory: every text gets the vector vectors
// names for it, or the zero-free default {0, 1}; err fails every call. It
// records every call's texts.
type fakeEmbedder struct {
	vectors map[string][]float32
	err     error
	calls   [][]string
}

func (e *fakeEmbedder) Embed(texts []string) ([][]float32, error) {
	e.calls = append(e.calls, append([]string(nil), texts...))
	if e.err != nil {
		return nil, e.err
	}
	out := make([][]float32, len(texts))
	for index, text := range texts {
		if vector, ok := e.vectors[text]; ok {
			out[index] = vector
			continue
		}
		out[index] = []float32{0, 1}
	}
	return out, nil
}

// fakeScorer answers each path's score from scores (0 when absent), or err.
type fakeScorer struct {
	scores map[string]float64
	err    error
	calls  int
	items  []Item
}

func (s *fakeScorer) Score(_ string, items []Item) (map[string]float64, error) {
	s.calls++
	s.items = items
	if s.err != nil {
		return nil, s.err
	}
	return s.scores, nil
}

func (*fakeScorer) Model() string { return "fake/model-1" }

// fixedClock is a Clock that never moves.
type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

var searchTime = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

// project is a repository named "proj" with an empty store root.
func project(t *testing.T) string {
	t.Helper()
	repo := filepath.Join(t.TempDir(), "proj")
	if err := os.MkdirAll(filepath.Join(repo, store.Root), 0o755); err != nil {
		t.Fatal(err)
	}
	return repo
}

// writeRecord writes a store record at its store-relative path, with the
// given description and body.
func writeRecord(t *testing.T, repo, path, description, body string) {
	t.Helper()
	full := filepath.Join(repo, store.Root, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\ntitle: \"t\"\ndescription: \"" + description + "\"\nstatus: accepted\n---\n\n" + body + "\n"
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mustCoordinate(t *testing.T, raw string) store.Coordinate {
	t.Helper()
	coordinate, err := store.ParseCoordinate(raw)
	if err != nil {
		t.Fatal(err)
	}
	return coordinate
}

// wantCode fails unless err is a finding with code.
func wantCode(t *testing.T, err error, code string) finding.Finding {
	t.Helper()
	var f finding.Finding
	if !errors.As(err, &f) {
		t.Fatalf("err = %v, want a finding %s", err, code)
	}
	if f.Code != code {
		t.Fatalf("code = %s (%s), want %s", f.Code, f.Message, code)
	}
	return f
}
