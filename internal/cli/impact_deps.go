package cli

import (
	"github.com/franwerner/open-record/internal/governance"
	"github.com/franwerner/open-record/internal/infra/claudesession"
)

// claudeReviewer is governance.Reviewer over a Claude Code session.
type claudeReviewer struct{}

func (claudeReviewer) Open(system string) (governance.ReviewSession, error) {
	session, err := claudesession.Launcher{}.Open(system)
	if err != nil {
		return nil, err
	}
	return session, nil
}

func (claudeReviewer) Model() string { return claudesession.Model }
