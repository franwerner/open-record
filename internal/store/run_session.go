package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/franwerner/open-record/internal/finding"
)

// Issue 23: a session is one Claude Code session's stretch of work. Its
// photo — taken when the session starts, before any run may exist — is what
// tells "changed during this session" apart from "already like that", so a
// code change no task covers can be caught. A session's photo waits under
// PendingSessionsDir until the session first uses a run, and then lives in
// that run's sessions/ (a session may work on more than one run; each gets
// a copy of the same photo). All of it is ignored by git, under RunsDir.

// PendingSessionsDir holds the photos of sessions that have not used a run
// yet, store-relative. Its leading dot keeps RunIDs from reading it as a
// run.
const PendingSessionsDir = RunsDir + "/.pending"

// PendingSessionFilePath and SessionFilePath locate one session's photo.
func PendingSessionFilePath(sessionID string) string {
	return PendingSessionsDir + "/" + sessionID + ".json"
}
func SessionFilePath(runID, sessionID string) string {
	return RunDir(runID) + "/sessions/" + sessionID + ".json"
}

// Session is one session's photo.
type Session struct {
	Version string `json:"version"`
	ID      string `json:"id"`
	// Repo is the repository the session works in: where the photo was
	// taken and where its changes are judged.
	Repo string `json:"repo"`
	// Head is the commit Repo was at when the session started.
	Head string `json:"head"`
	// Snapshot is every file git considered changed at session start,
	// with its content fingerprint — the same shape a task's snapshot has.
	Snapshot map[string]string `json:"snapshot"`
	Started  string            `json:"started"`
	Hash     string            `json:"hash,omitempty"`
}

// StoredHash implements HashCarrier.
func (s Session) StoredHash() string { return s.Hash }

// WithHash implements HashCarrier.
func (s Session) WithHash(hash string) any {
	s.Hash = hash
	return s
}

// SaveSessionAt writes s at the store-relative path rel under repo.
func SaveSessionAt(repo, rel string, s Session) error {
	s.Version = Format
	if s.Snapshot == nil {
		s.Snapshot = map[string]string{}
	}
	hash, err := StampHash(s)
	if err != nil {
		return err
	}
	s.Hash = hash
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := EnsureRunsGitignore(repo); err != nil {
		return err
	}
	target := filepath.Join(repo, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, append(raw, '\n'), 0o644)
}

// LoadSessionAt reads the session photo at rel, refusing one that cannot be
// trusted. ok is false when no such file exists.
func LoadSessionAt(repo, rel string) (Session, bool, error) {
	raw, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(rel)))
	if err != nil {
		if os.IsNotExist(err) {
			return Session{}, false, nil
		}
		return Session{}, false, finding.Errorf(finding.CodeRunUnreadable, "read %s: %v", rel, err).At(rel)
	}
	var s Session
	if err := json.Unmarshal(raw, &s); err != nil {
		return Session{}, false, finding.Errorf(finding.CodeRunUnreadable, "parse %s: %v", rel, err).At(rel)
	}
	if findings := VerifyHash(rel, raw, s); len(findings) > 0 {
		return Session{}, false, findings[0]
	}
	return s, true, nil
}

// PrunePendingSessions removes pending photos older than maxAge: a session
// that ended without ever using a run, and without Claude Code reporting its
// end, leaves one behind that nothing will ever read.
func PrunePendingSessions(repo string, maxAge time.Duration, now time.Time) {
	dir := filepath.Join(repo, filepath.FromSlash(PendingSessionsDir))
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		info, err := entry.Info()
		if err == nil && now.Sub(info.ModTime()) > maxAge {
			_ = os.Remove(filepath.Join(dir, entry.Name()))
		}
	}
}
