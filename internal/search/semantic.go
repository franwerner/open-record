package search

import (
	"path"
	"sort"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/review"
	"github.com/franwerner/open-record/internal/store"
)

// collectionScope is one qmd collection to query, paired with the store
// coordinate it is rooted at — what a hit coming back from it is rebuilt
// relative to.
type collectionScope struct {
	Name       string
	Coordinate string
}

// collectionsFor resolves a --for coordinate to the set of qmd collections
// that cover it: `decisions/<c>[...]` and `specs[...]` each name exactly one.
// A bare `decisions` coordinate never reaches here — cli's --for rule
// rejects it before any lookup runs — so an empty result means no
// collection covers this coordinate at all.
//
// Each scope's Coordinate is where the *collection* is rooted — a component's
// decisions, or the whole specs store — never the (possibly deeper) requested
// coordinate: that is what a hit's relative path is translated against, and
// it is fixed by how the collection was registered, not by how far this one
// query descended into it.
func collectionsFor(q Qmd, project string, coordinate store.Coordinate) []collectionScope {
	switch {
	case coordinate.Kind == store.Decisions && coordinate.Depth() > 0:
		return []collectionScope{{
			Name:       q.DecisionsCollection(project, coordinate.Segments[0]),
			Coordinate: (store.Coordinate{Kind: store.Decisions, Segments: []string{coordinate.Segments[0]}}).String(),
		}}
	case coordinate.Kind == store.Specs:
		return []collectionScope{{
			Name:       q.SpecsCollection(project),
			Coordinate: (store.Coordinate{Kind: store.Specs}).String(),
		}}
	default:
		return nil
	}
}

// scanSemantic runs one qmd query across the union of collections every
// coordinate resolves to, and maps each surviving hit back to a store path.
// A hit on an index, or on a collection outside the resolved set, is dropped:
// groups are never in scope, and a hit naming a collection nobody queried
// should never happen.
//
// D8: before anything else, every collection this search needs must already
// be registered. An empty registration reads as "no index yet"; a partial
// one names what is missing. Checked before capabilities or query — and
// well before the caller ever builds a Jev request — so a project that has
// never run `openrecord qmd index` sends nothing to either.
func scanSemantic(q Qmd, project string, coordinates []store.Coordinate, semantic string) (map[string]review.Semantic, error) {
	byName := map[string]collectionScope{}
	for _, coordinate := range coordinates {
		for _, scope := range collectionsFor(q, project, coordinate) {
			byName[scope.Name] = scope
		}
	}
	if len(byName) == 0 {
		return map[string]review.Semantic{}, nil
	}

	registered, err := q.ListCollections()
	if err != nil {
		return nil, finding.Errorf(finding.CodeQmdUnavailable, "qmd collection list: %v; see `openrecord qmd status`", err)
	}
	have := make(map[string]bool, len(registered))
	for _, name := range registered {
		have[name] = true
	}
	var missing []string
	for name := range byName {
		if !have[name] {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		if len(missing) == len(byName) {
			return nil, finding.Errorf(finding.CodeQmdNotIndexed, "no qmd index for this project yet; run `openrecord qmd index`")
		}
		return nil, finding.Errorf(finding.CodeQmdNotIndexed,
			"qmd index is missing %s; run `openrecord qmd index`", strings.Join(missing, ", "))
	}

	embed, capErr := q.EmbedAvailable()
	if capErr != nil {
		return nil, finding.Errorf(finding.CodeQmdUnavailable, "qmd capabilities: %v; see `openrecord qmd status`", capErr)
	}
	if !embed {
		return nil, finding.Errorf(finding.CodeQmdUnavailable, "qmd's embedding model is unavailable; see `openrecord qmd status`")
	}

	names := make([]string, 0, len(byName))
	scopes := make([]collectionScope, 0, len(byName))
	for name, scope := range byName {
		names = append(names, name)
		scopes = append(scopes, scope)
	}
	sort.Strings(names)

	raw, err := q.Query(semantic, names)
	if err != nil {
		return nil, finding.Errorf(finding.CodeQmdUnavailable, "qmd query: %v; see `openrecord qmd status`", err)
	}

	hits := map[string]review.Semantic{}
	for _, hit := range raw {
		resolved, ok := translateSemanticHit(hit, scopes)
		if !ok {
			continue
		}
		// qmd's first hit per record wins: later ones for the same path are
		// dropped rather than overwriting it.
		if _, exists := hits[resolved]; exists {
			continue
		}
		hits[resolved] = review.Semantic{Line: hit.Line, Text: firstLine(hit.Snippet)}
	}
	return hits, nil
}

// translateSemanticHit maps one qmd hit back to a store path, dropping a hit
// on an index — groups are never in scope — or on a collection outside the
// resolved set, which should never happen since only that set was queried.
func translateSemanticHit(hit Hit, scopes []collectionScope) (string, bool) {
	rest := strings.TrimPrefix(hit.File, "qmd://")
	slash := strings.IndexByte(rest, '/')
	if slash < 0 {
		return "", false
	}
	collection, relative := rest[:slash], rest[slash+1:]
	for _, scope := range scopes {
		if scope.Name != collection {
			continue
		}
		resolved := path.Join(scope.Coordinate, relative)
		if path.Base(resolved) == store.IndexFile {
			return "", false
		}
		return resolved, true
	}
	return "", false
}

// firstLine keeps the line an agent would read out of a multi-line snippet.
func firstLine(snippet string) string {
	if index := strings.IndexByte(snippet, '\n'); index >= 0 {
		snippet = snippet[:index]
	}
	return strings.TrimSpace(snippet)
}
