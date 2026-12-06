package setup

import (
	"errors"
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/finding"
)

// The ports are fakes: nothing here opens a socket or writes outside a
// test's own temporary directory.

// fakeTarget is a deploy target in memory: the files on disk by path, the
// manifest the previous deploy left, and what this deploy saved.
type fakeTarget struct {
	dir      string
	files    map[string][]byte
	manifest []ManifestEntry
	saved    []ManifestEntry
	emitter  string
	writeErr error
	calls    []string
}

func newTarget() *fakeTarget { return &fakeTarget{files: map[string][]byte{}} }

func (f *fakeTarget) Manifest(dir string) []ManifestEntry {
	f.dir = dir
	return f.manifest
}

func (f *fakeTarget) Read(dir, path string) ([]byte, bool) {
	contents, ok := f.files[path]
	return contents, ok
}

func (f *fakeTarget) Write(dir, path string, contents []byte) error {
	f.calls = append(f.calls, "write "+path)
	if f.writeErr != nil {
		return f.writeErr
	}
	f.files[path] = contents
	return nil
}

func (f *fakeTarget) Remove(dir, path string) error {
	f.calls = append(f.calls, "remove "+path)
	delete(f.files, path)
	return nil
}

func (f *fakeTarget) SaveManifest(dir string, entries []ManifestEntry, emitter string) error {
	f.calls = append(f.calls, "manifest")
	f.saved, f.emitter = entries, emitter
	return nil
}

// fakeJev answers Endpoint from OPENRECORD_JEV_ENDPOINT, refusing "bad",
// and records the key Probe was sent.
type fakeJev struct {
	state    JevState
	probed   bool
	probeKey string
}

func (j *fakeJev) Endpoint(getenv func(string) string) (string, error) {
	endpoint := getenv("OPENRECORD_JEV_ENDPOINT")
	if endpoint == "bad" {
		return "", errors.New("endpoint bad is not a URL")
	}
	if endpoint == "" {
		endpoint = "https://default"
	}
	return endpoint, nil
}

func (j *fakeJev) Probe(key, endpoint string) JevState {
	j.probed, j.probeKey = true, key
	state := j.state
	state.Endpoint = endpoint
	return state
}

// fakeEmbeddings answers Endpoint from OPENRECORD_EMBEDDINGS_ENDPOINT,
// refusing "bad", counts vectors from cached, and records the key Probe was
// sent.
type fakeEmbeddings struct {
	state     EmbeddingsState
	cached    int
	cachedErr error
	probed    bool
	probeKey  string
	countedIn string
}

func (e *fakeEmbeddings) Endpoint(getenv func(string) string) (string, error) {
	endpoint := getenv("OPENRECORD_EMBEDDINGS_ENDPOINT")
	if endpoint == "bad" {
		return "", errors.New("endpoint bad is not a URL")
	}
	if endpoint == "" {
		endpoint = "https://default"
	}
	return endpoint, nil
}

func (e *fakeEmbeddings) Probe(key, endpoint string) EmbeddingsState {
	e.probed, e.probeKey = true, key
	state := e.state
	state.Endpoint = endpoint
	return state
}

func (e *fakeEmbeddings) CachedVectors(dir string) (int, error) {
	e.countedIn = dir
	return e.cached, e.cachedErr
}

func wantUsage(t *testing.T, err error, contains string) {
	t.Helper()
	if err == nil {
		t.Fatalf("err = nil, want a usage finding containing %q", contains)
	}
	var found finding.Finding
	if !errors.As(err, &found) || found.Code != finding.CodeUsage {
		t.Fatalf("err = %#v, want a finding with code %s", err, finding.CodeUsage)
	}
	if !strings.Contains(err.Error(), contains) {
		t.Fatalf("err = %v, want it to contain %q", err, contains)
	}
}
