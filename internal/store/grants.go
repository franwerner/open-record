package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Task 27: an agent reads a record's body only after an openrecord command
// handed it that path — a search's served records once review marks them
// governs or contradicts (task 28), what an unranked impact returned, or a
// path the person wrote in a message. Each hand-out is a grant, kept per
// Claude Code session so the guard can tell whether a read was enabled. A
// grant is one file of its own, never an update of a shared one, so two
// hand-outs of the same session (a subagent's and the main agent's) can
// never overwrite each other's; only a search's review grant is rewritten,
// by each mark of that search. All of it lives in the main checkout and is
// ignored by git.

// GrantsDir holds every session's grants, under Root.
const GrantsDir = ".grants"

// Grant is one hand-out of record paths: by which command (Source) and under
// which id (the stored search's, the impact query's, the prompt's).
type Grant struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	// Input is what the command was asked, when it is not stored elsewhere
	// (a search keeps its own inputs under .searches/).
	Input   []string `json:"input,omitempty"`
	Records []string `json:"records"`
}

func grantsSessionDir(repo, session string) string {
	return filepath.Join(repo, Root, GrantsDir, session)
}

// AddGrant records g for session, through a temporary file renamed into
// place. Records are store-relative (decisions/…, specs/…).
func AddGrant(repo, session string, g Grant) error {
	if !ValidID(session) {
		return fmt.Errorf("grant: invalid session id %q", session)
	}
	if !ValidID(g.ID) || !ValidID(g.Source) {
		return fmt.Errorf("grant: invalid id %q or source %q", g.ID, g.Source)
	}
	root := filepath.Join(repo, Root, GrantsDir)
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	ignore := filepath.Join(root, ".gitignore")
	if _, err := os.Stat(ignore); err != nil {
		if err := os.WriteFile(ignore, []byte("*\n"), 0o644); err != nil {
			return err
		}
	}
	dir := grantsSessionDir(repo, session)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		return err
	}
	target := filepath.Join(dir, g.Source+"-"+g.ID+".json")
	temporary := target + ".tmp"
	if err := os.WriteFile(temporary, append(raw, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(temporary, target)
}

// GrantedRecords is every record path any grant of session handed out. A
// session with no grants has none; an unreadable grant is an error, so a
// caller that gates on it can fail closed.
func GrantedRecords(repo, session string) (map[string]bool, error) {
	if !ValidID(session) {
		return nil, fmt.Errorf("grant: invalid session id %q", session)
	}
	granted := map[string]bool{}
	dir := grantsSessionDir(repo, session)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return granted, nil
		}
		return nil, err
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		var g Grant
		if err := json.Unmarshal(raw, &g); err != nil {
			return nil, fmt.Errorf("grant %s: %w", entry.Name(), err)
		}
		for _, record := range g.Records {
			granted[record] = true
		}
	}
	return granted, nil
}
