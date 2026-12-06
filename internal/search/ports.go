// Package search is the search feature (docs/ARCHITECTURE.md): `search`,
// which scopes the store, scans it literally, embeds it for meaning, asks
// Jev for relevance, serves the records that earn it and stores the search;
// and `review open|mark|status`, which read and advance that stored search.
// It reaches the outside world only through the ports below; cli builds the
// real ones — the embeddings client and the Jev client — and reads the
// process environment for them.
package search

import "time"

// Embedder turns texts into vectors, one per text and in order. Every way a
// request can fail to give a trustworthy vector is an error; it never
// returns a partial result.
type Embedder interface {
	Embed(texts []string) ([][]float32, error)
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
	Embedder Embedder
	Scorer   Scorer
	Clock    Clock
}
