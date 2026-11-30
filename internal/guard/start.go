package guard

import (
	"encoding/json"
	"path/filepath"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/runs"
	"github.com/franwerner/open-record/internal/store"
)

// Issue 23: sessions inside runs. See internal/store/run_session.go and
// docs/reference/cli-claude-code.md#run-guard-start.

type sessionStartInput struct {
	SessionID string `json:"session_id"`
}

// Start is the SessionStart hook: raw is the event Claude Code sends on
// stdin. Inside an openrecord repository it takes the session's photo once
// (runs.TakeSessionPhoto). It never blocks a session from starting: the
// only error is stdin that is not the SessionStart JSON at all.
func Start(d Deps, h Hook, raw []byte) error {
	var input sessionStartInput
	if err := json.Unmarshal(raw, &input); err != nil {
		return finding.Errorf(finding.CodeUsage, "run guard start: stdin is not the SessionStart JSON Claude Code sends: %v", err)
	}
	sessionID := runs.SessionIDFrom(input.SessionID, h.SessionEnv)
	repo := hookRepo(h)
	if sessionID == "" || !isDir(filepath.Join(repo, store.Root)) {
		return nil
	}
	runs.TakeSessionPhoto(d.Runs, repo, sessionID)
	return nil
}
