package setup

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// The ports are fakes: nothing here runs qmd or npm, opens a socket, or
// writes outside a test's own temporary directory.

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

// fakeProject is QmdProject in memory: the state probing returns, the
// collections already registered, and every call made, in order.
type fakeProject struct {
	dir        string
	probe      QmdState
	check      QmdState
	registered []string
	listErr    error
	addErr     error
	prepareErr error
	calls      []string
}

func (p *fakeProject) Dir() string { return p.dir }
func (p *fakeProject) Prepare() error {
	p.calls = append(p.calls, "prepare")
	return p.prepareErr
}

func (p *fakeProject) Reset() error {
	p.calls = append(p.calls, "reset")
	return nil
}

func (p *fakeProject) Check() QmdState {
	p.calls = append(p.calls, "check")
	return p.check
}

func (p *fakeProject) Probe() QmdState {
	p.calls = append(p.calls, "probe")
	return p.probe
}

func (p *fakeProject) ListCollections() ([]string, error) {
	p.calls = append(p.calls, "list")
	return p.registered, p.listErr
}

func (p *fakeProject) AddCollection(name, dir string) error {
	p.calls = append(p.calls, "add "+name)
	return p.addErr
}

func (p *fakeProject) Update() error {
	p.calls = append(p.calls, "update")
	return nil
}

func (p *fakeProject) Embed() error {
	p.calls = append(p.calls, "embed")
	return nil
}

// fakeQmd is Qmd with the real naming scheme spelled out, so collection
// names in assertions read the way qmd names them.
type fakeQmd struct {
	installed  bool
	node       bool
	installErr error
	installs   int
	project    *fakeProject
	projectErr error
}

func (q *fakeQmd) Installed() bool     { return q.installed }
func (q *fakeQmd) NodeAvailable() bool { return q.node }
func (q *fakeQmd) Install() error {
	q.installs++
	return q.installErr
}

func (q *fakeQmd) Project() (QmdProject, error) {
	if q.projectErr != nil {
		return nil, q.projectErr
	}
	return q.project, nil
}

func (q *fakeQmd) Collections(project string, components []string) []string {
	names := make([]string, 0, len(components)+1)
	for _, component := range components {
		names = append(names, q.DecisionsCollection(project, component))
	}
	return append(names, q.SpecsCollection(project))
}

func (q *fakeQmd) DecisionsCollection(project, component string) string {
	return project + "-decisions-" + component
}
func (q *fakeQmd) SpecsCollection(project string) string { return project + "-specs" }
func (q *fakeQmd) PinnedVersion() string                 { return "9.9.9" }
func (q *fakeQmd) InstallSource() string                 { return "qmd.tgz" }
func (q *fakeQmd) Binary() string                        { return "qmd" }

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

func usable(value bool) *bool { return &value }

// declaredRepo is a repository whose store declares the given components,
// with a decisions directory for each of withDirs.
func declaredRepo(t *testing.T, components []string, withDirs ...string) string {
	t.Helper()
	repo := filepath.Join(t.TempDir(), "proj")
	declared := store.Components{}
	for _, id := range components {
		declared.Components = append(declared.Components, store.Component{ID: id, Paths: []string{"src/" + id}})
	}
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := declared.Save(repo); err != nil {
		t.Fatal(err)
	}
	for _, id := range withDirs {
		dir := (store.Coordinate{Kind: store.Decisions, Segments: []string{id}}).Dir(repo)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return repo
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
