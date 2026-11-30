package store

import (
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
)

// RecordLocation splits a store path into the level it belongs to and its slug,
// checking the level exists. Levels are created by `level add`, never here:
// doing it implicitly would mean inventing a description, which is the one thing
// the binary must not do.
func RecordLocation(repo, target string) (Coordinate, string, error) {
	cleaned := strings.TrimSuffix(strings.Trim(filepath.ToSlash(target), "/"), ".md")
	slug := path.Base(cleaned)
	parent := path.Dir(cleaned)
	if parent == "." || slug == "" {
		return Coordinate{}, "", finding.Errorf(finding.CodeInvalidCoordinate,
			"%q does not name a record inside a level, like decisions/api/security/rate-limiting.md", target)
	}
	coordinate, err := ParseCoordinate(parent)
	if err != nil {
		return Coordinate{}, "", err
	}
	if coordinate.Depth() == 0 {
		return Coordinate{}, "", finding.Errorf(finding.CodeInvalidCoordinate,
			"a record lives in a level, not directly in %s", coordinate.Kind)
	}
	if coordinate.Kind == Decisions && coordinate.Depth() < 2 {
		return Coordinate{}, "", finding.Errorf(finding.CodeInvalidCoordinate,
			"a decision lives in a concern, not directly in a component: %s/<concern>/%s.md", coordinate, slug)
	}
	if info, statErr := os.Stat(coordinate.Dir(repo)); statErr != nil || !info.IsDir() {
		return Coordinate{}, "", finding.Errorf(finding.CodeUsage,
			"%s does not exist; create it with `openrecord level add %s`", coordinate, coordinate)
	}
	return coordinate, slug, nil
}

// LoadActorsOrEmpty loads actors.json, treating an undeclared store as an
// empty, trustworthy set rather than a failure: a store with no actors.json
// yet is fine, right up until a spec that actually needs one reports its own
// finding (an unknown initiated-by id, an unknown @actor: mention) pointing
// at `actor add`. Any other failure — unreadable, tampered — is the
// caller's to report.
func LoadActorsOrEmpty(repo string) (Actors, error) {
	actors, err := LoadActors(repo)
	if err != nil {
		if IsActorsUndeclared(err) {
			return Actors{}, nil
		}
		return Actors{}, err
	}
	return actors, nil
}
