package records

import (
	"github.com/franwerner/open-record/internal/check"
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// Report is what `validate` writes: the coordinate it validated and every
// finding there, never null.
type Report struct {
	For      string            `json:"for"`
	Findings []finding.Finding `json:"findings"`
}

// Validate runs every rule of the store under the coordinate where ("" is
// the whole store).
func Validate(git Git, repo, where string) (Report, error) {
	coordinate, err := store.ParseCoordinate(where)
	if err != nil {
		return Report{}, err
	}
	findings, err := check.Store(repo, coordinate, git)
	if err != nil {
		return Report{}, err
	}
	if findings == nil {
		findings = []finding.Finding{}
	}
	return Report{For: coordinate.String(), Findings: findings}, nil
}
