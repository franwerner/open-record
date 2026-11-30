// Package search is the search feature (docs/ARCHITECTURE.md): `search`,
// which scopes the store, scans it literally, asks qmd for meaning and Jev
// for relevance, serves the records that earn it and stores the search; and
// `review open|mark|status`, which read and advance that stored search. It
// reaches the outside world only through the ports below; cli builds the
// real ones — the qmd runtime and the Jev client — and reads the process
// environment for them, but never prepares qmd's directory itself: Run does,
// through Qmd.
package search

import "time"

// Qmd is what search asks qmd, run against this project's own state
// directory: Dir is that directory, absolute, and Prepare creates it; then
// whether qmd is installed and runs, what its collections are named and
// which are registered, whether its embedding model is available, and a
// typed query across a set of collections.
type Qmd interface {
	Dir() string
	Prepare() error
	Probe() QmdStatus
	DecisionsCollection(project, component string) string
	SpecsCollection(project string) string
	ListCollections() ([]string, error)
	// EmbedAvailable reports whether qmd can embed a query; the error says
	// why it could not answer at all.
	EmbedAvailable() (bool, error)
	Query(semantic string, collections []string) ([]Hit, error)
}

// QmdStatus is what search needs of qmd's probe: whether it is on the PATH,
// and — when that was asked — whether it actually runs.
type QmdStatus struct {
	Installed bool
	Usable    *bool
}

// Hit is one qmd result: qmd://<collection>/<relative-path>, the line and
// the snippet it matched on.
type Hit struct {
	File    string
	Line    int
	Snippet string
}

// Item is one record sent to be scored: its path, title and description.
type Item struct {
	Path        string
	Title       string
	Description string
}

// Scorer scores every item against a task's context text, by path, and names
// the model that scored them.
type Scorer interface {
	Score(contextText string, items []Item) (map[string]float64, error)
	Model() string
}

// Clock tells the time a search is stored, and a record opened or marked, at.
type Clock interface {
	Now() time.Time
}

// Deps bundles every port search's use cases need. The review use cases need
// only Clock.
type Deps struct {
	Qmd    Qmd
	Scorer Scorer
	Clock  Clock
}
