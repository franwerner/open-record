// Package setup is the setup feature (docs/ARCHITECTURE.md): `deploy`,
// which installs the bundled skills, subagents and shared files into a
// Claude Code configuration directory, `qmd status|install|index`, which
// report on, install and fill the semantic search engine, and `jev status`,
// which reports whether Jev can be reached. It reaches the outside world —
// the deploy target, the qmd binary, Jev over HTTP, the embedded bundle —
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

// QmdState is what can be known about qmd from outside it. Usable is nil
// when nothing asked whether it runs; Pinned is whether it is the release
// openrecord was built against.
type QmdState struct {
	Installed bool
	Path      string
	Version   string
	Usable    *bool
	Trouble   string
	Pinned    bool
}

// Qmd is the qmd binary as a whole: whether it and npm are on the PATH,
// installing it (streaming npm's output to stderr), the names it is built
// around, and Project, this repository's own qmd state directory, resolved
// but not yet prepared.
type Qmd interface {
	Installed() bool
	NodeAvailable() bool
	Install() error
	Project() (QmdProject, error)
	Collections(project string, components []string) []string
	DecisionsCollection(project, component string) string
	SpecsCollection(project string) string
	PinnedVersion() string
	InstallSource() string
	Binary() string
}

// QmdProject is qmd run against one project's own state directory: Dir is
// that directory, absolute; Prepare creates it, Reset destroys it; Check asks
// qmd its version, Probe also whether it runs; the rest register, refresh
// and embed collections, streaming qmd's output to stderr.
type QmdProject interface {
	Dir() string
	Prepare() error
	Reset() error
	Check() QmdState
	Probe() QmdState
	ListCollections() ([]string, error)
	AddCollection(name, dir string) error
	Update() error
	Embed() error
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

// Deps bundles every port setup's use cases need, and Bundle, the files
// openrecord ships: skills/<name>/SKILL.md, agents/<name>.md and
// _shared/<file>.
type Deps struct {
	Bundle fs.FS
	Target Target
	Qmd    Qmd
	Jev    Jev
}
