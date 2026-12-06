package search

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/franwerner/open-record/internal/store"
)

// scopedFile is one record search may score: its path and which store it
// belongs to, for ReadRecord's kind argument.
type scopedFile struct {
	Path string
	Kind store.Kind
}

// Coordinates turns the --for values into the coordinates a search covers.
// No value — a blank one is no value — is the whole store: every spec and
// every component's decisions. A bare `decisions` is every component's
// decisions. Each value is checked for syntax here; one that names nothing in
// the store is refused when the scope is walked.
func Coordinates(raw []string) ([]store.Coordinate, error) {
	coordinates := make([]store.Coordinate, 0, len(raw))
	for _, value := range raw {
		if strings.TrimSpace(value) == "" {
			continue
		}
		coordinate, err := store.ParseCoordinate(value)
		if err != nil {
			return nil, err
		}
		coordinates = append(coordinates, coordinate)
	}
	if len(coordinates) == 0 {
		coordinates = append(coordinates, store.Coordinate{})
	}
	return coordinates, nil
}

// searchScope is the union of every coordinate's records, indexes excluded,
// deduplicated by path, minus --omit. It reports how many omitted values
// actually removed a scoped record, which is the one count the output names.
func searchScope(repo string, coordinates []store.Coordinate, omit []string) ([]scopedFile, int, error) {
	seen := map[string]scopedFile{}
	var order []string
	for _, coordinate := range coordinates {
		files, _, err := store.Walk(repo, coordinate)
		if err != nil {
			return nil, 0, err
		}
		for _, file := range files {
			if file.IsIndex {
				continue
			}
			if _, exists := seen[file.Path]; exists {
				continue
			}
			seen[file.Path] = scopedFile{Path: file.Path, Kind: file.Kind}
			order = append(order, file.Path)
		}
	}

	drop := map[string]bool{}
	for _, value := range omit {
		if normalized := normalizeOmit(value); normalized != "" {
			drop[normalized] = true
		}
	}

	sort.Strings(order)
	scope := make([]scopedFile, 0, len(order))
	omitted := 0
	for _, path := range order {
		if drop[path] {
			omitted++
			continue
		}
		scope = append(scope, seen[path])
	}
	return scope, omitted, nil
}

func normalizeOmit(value string) string {
	value = strings.TrimSpace(filepath.ToSlash(value))
	value = strings.TrimPrefix(value, "/")
	value = strings.TrimPrefix(value, store.Root+"/")
	return value
}
