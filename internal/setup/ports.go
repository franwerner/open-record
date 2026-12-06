// Package setup is the setup feature (docs/ARCHITECTURE.md): `deploy`,
// which installs the bundled skills, subagents and shared files into a
// Claude Code configuration directory, and `jev status` and `embeddings
// status`, which report whether a search could reach Jev and the embeddings
// endpoint. It reaches the outside world — the deploy target, Jev and the
// embeddings endpoint over HTTP, the vector cache, the embedded bundle —
// only through the ports below; cli builds the real ones.
package setup

import "io/fs"

// File is one file deploy installs: its slash-separated path under the
// target and its contents.
type File struct {
	Path     string
	Contents []byte
}

// Change is what deploy did to one path under the target: created,
// updated, unchanged, overwritten, removed or kept, with a note when the
// action alone would leave a reader guessing.
type Change struct {
	Path   string `json:"path"`
	Action string `json:"action"`
	Note   string `json:"note,omitempty"`
}

// ManifestEntry is one file a deploy wrote into a target, and the hash of
// what it wrote: what lets a later deploy tell a file it may remove from one
// somebody edited since.
type ManifestEntry struct {
	Path string
	Hash string
}

// Target is the directory deploy installs into. It carries out what Deploy
// decided and decides nothing itself: it reads what a previous deploy
// recorded and what is on disk, writes and removes single files, and saves
// the manifest. Paths are slash-separated and relative to dir.
type Target interface {
	// Manifest is what the previous deploy recorded; empty when there is
	// none or it cannot be trusted.
	Manifest(dir string) []ManifestEntry
	// Read returns a file's contents, and whether it could be read.
	Read(dir, path string) ([]byte, bool)
	// Write replaces a file, creating its directories.
	Write(dir, path string, contents []byte) error
	// Remove deletes a file (one already gone is not an error) and the
	// directories that deletion left empty, never dir itself.
	Remove(dir, path string) error
	// SaveManifest records entries as what emitter wrote into dir.
	SaveManifest(dir string, entries []ManifestEntry, emitter string) error
}

// JevState is what probing Jev found.
type JevState struct {
	APIKey    bool   `json:"api_key"`
	Reachable bool   `json:"reachable"`
	Model     string `json:"model"`
	Endpoint  string `json:"endpoint"`
	Trouble   string `json:"trouble,omitempty"`
}

// Jev is Jev over HTTP: Endpoint resolves and validates the endpoint the
// environment getenv reads asks for, and Probe sends one minimal request to
// it with key — or none at all when key is empty.
type Jev interface {
	Endpoint(getenv func(string) string) (string, error)
	Probe(key, endpoint string) JevState
}

// EmbeddingsState is what probing the embeddings endpoint found.
type EmbeddingsState struct {
	APIKey    bool   `json:"api_key"`
	Reachable bool   `json:"reachable"`
	Model     string `json:"model"`
	Endpoint  string `json:"endpoint"`
	Trouble   string `json:"trouble,omitempty"`
}

// Embeddings is the embeddings endpoint and its vector cache: Endpoint
// resolves and validates the endpoint the environment getenv reads asks for,
// Probe sends one minimal request to it with key — or none at all when key
// is empty — and CachedVectors counts the vectors a cache directory holds,
// 0 when it does not exist.
type Embeddings interface {
	Endpoint(getenv func(string) string) (string, error)
	Probe(key, endpoint string) EmbeddingsState
	CachedVectors(dir string) (int, error)
}

// Deps bundles every port setup's use cases need, and Bundle, the files
// openrecord ships: skills/<name>/SKILL.md, agents/<name>.md and
// _shared/<file>.
type Deps struct {
	Bundle     fs.FS
	Target     Target
	Jev        Jev
	Embeddings Embeddings
}
