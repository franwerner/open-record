package cli

import (
	"context"

	openrecord "github.com/franwerner/open-record"
	"github.com/franwerner/open-record/internal/infra/embeddings"
	"github.com/franwerner/open-record/internal/infra/emit"
	"github.com/franwerner/open-record/internal/infra/jev"
	"github.com/franwerner/open-record/internal/setup"
)

// setupDeps wires the setup feature's ports to the real adapters: the
// embedded bundle, the deploy target and its manifest through emit, Jev and
// the embeddings endpoint over HTTP, and the vector cache.
func setupDeps() setup.Deps {
	return setup.Deps{Bundle: openrecord.Bundle, Target: emitTarget{}, Jev: jevProbe{}, Embeddings: embeddingsProbe{}}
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

// embeddingsProbe is setup.Embeddings over the embeddings client and its
// cache.
type embeddingsProbe struct{}

func (embeddingsProbe) Endpoint(getenv func(string) string) (string, error) {
	return embeddings.EndpointFromEnv(getenv)
}

func (embeddingsProbe) Probe(key, endpoint string) setup.EmbeddingsState {
	status := embeddings.Client{Key: key, Endpoint: endpoint}.Probe(context.Background())
	return setup.EmbeddingsState{
		APIKey: status.APIKey, Reachable: status.Reachable, Model: status.Model,
		Endpoint: status.Endpoint, Trouble: status.Trouble,
	}
}

func (embeddingsProbe) CachedVectors(dir string) (int, error) { return embeddings.CachedVectors(dir) }
