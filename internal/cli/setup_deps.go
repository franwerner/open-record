package cli

import (
	"context"
	"os"

	openrecord "github.com/franwerner/open-record"
	"github.com/franwerner/open-record/internal/infra/emit"
	"github.com/franwerner/open-record/internal/infra/jev"
	"github.com/franwerner/open-record/internal/infra/qmd"
	"github.com/franwerner/open-record/internal/setup"
)

// setupDeps wires the setup feature's ports to the real adapters: the
// embedded bundle, the deploy target and its manifest through emit, the qmd binary against
// this project's own state directory, and Jev over HTTP.
func setupDeps(env Env) setup.Deps {
	return setup.Deps{Bundle: openrecord.Bundle, Target: emitTarget{}, Qmd: qmdTool{env: env}, Jev: jevProbe{}}
}

// emitTarget is setup.Target over internal/infra/emit: the deploy target
// directory and the manifest kept in it.
type emitTarget struct{}

func (emitTarget) Manifest(dir string) []setup.ManifestEntry {
	var entries []setup.ManifestEntry
	for _, entry := range emit.LoadManifest(dir).Entries {
		entries = append(entries, setup.ManifestEntry{Path: entry.Path, Hash: entry.Hash})
	}
	return entries
}

func (emitTarget) Read(dir, path string) ([]byte, bool) { return emit.Read(dir, path) }
func (emitTarget) Write(dir, path string, contents []byte) error {
	return emit.Write(dir, path, contents)
}
func (emitTarget) Remove(dir, path string) error { return emit.Remove(dir, path) }

// SaveManifest keeps a deploy that wrote nothing recording `"entries": null`,
// as every earlier build did.
func (emitTarget) SaveManifest(dir string, entries []setup.ManifestEntry, emitter string) error {
	var written []emit.Entry
	for _, entry := range entries {
		written = append(written, emit.Entry{Path: entry.Path, Hash: entry.Hash})
	}
	return emit.SaveManifest(dir, written, emitter)
}

// qmdTool is setup.Qmd over the qmd package, its project the one env runs in.
type qmdTool struct {
	env Env
}

func (qmdTool) Installed() bool     { return qmd.Installed() }
func (qmdTool) NodeAvailable() bool { return qmd.NodeAvailable() }

// Install streams npm's output to stderr; it takes no Runtime, so npm sees
// the plain process environment (QMD-2).
func (qmdTool) Install() error { return qmd.Install(os.Stderr, os.Stderr) }

// Project is this project's own state directory, resolved but not prepared.
func (t qmdTool) Project() (setup.QmdProject, error) {
	rt, err := runtimeFor(t.env)
	if err != nil {
		return nil, err
	}
	return qmdProject{rt: rt}, nil
}

func (qmdTool) Collections(project string, components []string) []string {
	return qmd.Collections(project, components)
}

func (qmdTool) DecisionsCollection(project, component string) string {
	return qmd.DecisionsCollection(project, component)
}
func (qmdTool) SpecsCollection(project string) string { return qmd.SpecsCollection(project) }
func (qmdTool) PinnedVersion() string                 { return qmd.PinnedVersion }
func (qmdTool) InstallSource() string                 { return qmd.InstallSource }
func (qmdTool) Binary() string                        { return qmd.Binary }

// qmdProject is setup.QmdProject over one qmd.Runtime; whatever qmd prints
// while registering, updating or embedding streams to stderr.
type qmdProject struct {
	rt qmd.Runtime
}

func (p qmdProject) Dir() string           { return p.rt.Dir }
func (p qmdProject) Prepare() error        { return p.rt.Prepare() }
func (p qmdProject) Reset() error          { return p.rt.Reset() }
func (p qmdProject) Check() setup.QmdState { return qmdState(qmd.Check(p.rt)) }
func (p qmdProject) Probe() setup.QmdState { return qmdState(qmd.Probe(p.rt)) }
func (p qmdProject) ListCollections() ([]string, error) {
	return qmd.ListCollections(p.rt)
}

func (p qmdProject) AddCollection(name, dir string) error {
	return qmd.AddCollection(p.rt, name, dir, os.Stderr)
}
func (p qmdProject) Update() error { return qmd.Update(p.rt, os.Stderr) }
func (p qmdProject) Embed() error  { return qmd.Embed(p.rt, os.Stderr) }

func qmdState(status qmd.Status) setup.QmdState {
	return setup.QmdState{
		Installed: status.Installed, Path: status.Path, Version: status.Version,
		Usable: status.Usable, Trouble: status.Trouble, Pinned: status.IsPinned(),
	}
}

// jevProbe is setup.Jev over the jev client.
type jevProbe struct{}

func (jevProbe) Endpoint(getenv func(string) string) (string, error) {
	return jev.EndpointFromEnv(getenv)
}

func (jevProbe) Probe(key, endpoint string) setup.JevState {
	status := jev.Client{Key: key, Endpoint: endpoint}.Probe(context.Background())
	return setup.JevState{
		APIKey: status.APIKey, Reachable: status.Reachable, Model: status.Model,
		Endpoint: status.Endpoint, Trouble: status.Trouble,
	}
}
