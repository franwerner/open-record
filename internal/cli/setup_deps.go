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
// embedded bundle, emit writing it with a manifest, the qmd binary against
// this project's own state directory, and Jev over HTTP.
func setupDeps(env Env) setup.Deps {
	return setup.Deps{Bundle: openrecord.Bundle, Emitter: bundleEmitter{}, Qmd: qmdTool{env: env}, Jev: jevProbe{}}
}

// bundleEmitter is setup.Emitter over emit: plan against the manifest a
// previous emit left in the directory, then apply.
type bundleEmitter struct{}

func (bundleEmitter) Emit(dir string, files []setup.File, emitter string) ([]setup.Change, error) {
	bundle := make([]emit.File, len(files))
	for index, file := range files {
		bundle[index] = emit.File{Path: file.Path, Contents: file.Contents}
	}
	changes := emit.Plan(dir, bundle, emit.LoadManifest(dir))
	if err := emit.Apply(dir, bundle, changes, emit.Meta{Emitter: emitter}); err != nil {
		return nil, err
	}
	var result []setup.Change
	for _, change := range changes {
		result = append(result, setup.Change{Path: change.Path, Action: string(change.Action), Note: change.Note})
	}
	return result, nil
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
