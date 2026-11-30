package runs

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/franwerner/open-record/internal/store"
)

// Issue 23: sessions inside runs. See internal/store/run_session.go and
// docs/reference/cli-claude-code.md#run-guard-start.

// PendingSessionMaxAge is how long a session's photo waits for a run before
// it is pruned: past it, nothing will ever read it.
const PendingSessionMaxAge = 7 * 24 * time.Hour

// SessionIDFrom is the session's id: the hook payload's, or else fromEnv,
// the CLAUDE_CODE_SESSION_ID Claude Code sets in every Bash and hook
// subprocess (cli reads it). "" when neither is a usable id.
func SessionIDFrom(fromInput, fromEnv string) string {
	id := strings.TrimSpace(fromInput)
	if id == "" {
		id = strings.TrimSpace(fromEnv)
	}
	if !store.ValidID(id) {
		return ""
	}
	return id
}

// FindSession finds a session's photo: pending, or adopted by any run.
func FindSession(main, sessionID string) (store.Session, string, bool, error) {
	rel := store.PendingSessionFilePath(sessionID)
	if s, found, err := store.LoadSessionAt(main, rel); err != nil || found {
		return s, rel, found, err
	}
	ids, err := store.RunIDs(main)
	if err != nil {
		return store.Session{}, "", false, err
	}
	for _, runID := range ids {
		rel := store.SessionFilePath(runID, sessionID)
		if s, found, err := store.LoadSessionAt(main, rel); err != nil || found {
			return s, rel, found, err
		}
	}
	return store.Session{}, "", false, nil
}

// adoptSession records the calling session in runID: its pending photo
// moves into the run, or, when another run adopted it first, a copy of the
// same photo joins this one. Best effort — a command run outside Claude
// Code has no session (sessionID is ""), and that is fine.
func adoptSession(main, runID, sessionID string) {
	if sessionID == "" {
		return
	}
	target := store.SessionFilePath(runID, sessionID)
	if _, found, _ := store.LoadSessionAt(main, target); found {
		return
	}
	session, rel, found, err := FindSession(main, sessionID)
	if err != nil || !found {
		return
	}
	if err := store.SaveSessionAt(main, target, session); err != nil {
		return
	}
	if rel == store.PendingSessionFilePath(sessionID) {
		_ = os.Remove(filepath.Join(main, filepath.FromSlash(rel)))
	}
}

// OutsideTaskChanges lists the code files that changed during the session
// in the repository it works in and that no task covers: not already
// changed like this when the session started, not part of a done task's
// files there. While a task of that repository's run is in progress,
// whatever changes is that task's, so nothing is reported.
func OutsideTaskChanges(d Deps, main string, session store.Session) ([]string, error) {
	if !isDir(session.Repo) {
		return nil, nil
	}
	if _, open, err := OpenTaskIn(d, session.Repo); err != nil || open {
		return nil, err
	}
	current, err := CaptureChangedFiles(d, session.Repo)
	if err != nil {
		return nil, err
	}
	covered, err := filesDoneIn(main, session.Repo)
	if err != nil {
		return nil, err
	}
	var outside []string
	for path, hash := range current {
		if session.Snapshot[path] == hash || covered[path] {
			continue
		}
		outside = append(outside, path)
	}
	sort.Strings(outside)
	return outside, nil
}

// filesDoneIn collects the files every done task of the runs working in
// workRepo modified or created.
func filesDoneIn(main, workRepo string) (map[string]bool, error) {
	covered := map[string]bool{}
	ids, err := store.RunIDs(main)
	if err != nil {
		return nil, err
	}
	for _, runID := range ids {
		run, err := store.LoadRun(main, runID)
		if err != nil {
			return nil, err
		}
		work := run.Worktree
		if work == "" {
			work = main
		}
		if !SamePath(work, workRepo) {
			continue
		}
		tasks, err := store.LoadTasks(main, runID)
		if err != nil {
			if store.IsTasksUndeclared(err) {
				continue
			}
			return nil, err
		}
		for _, task := range tasks.Tasks {
			execution, err := store.LoadTaskExecution(main, runID, task.ID)
			if err != nil {
				return nil, err
			}
			if execution.Done == nil {
				continue
			}
			for _, path := range append(append([]string{}, execution.Done.Files.Modified...), execution.Done.Files.Created...) {
				covered[path] = true
			}
		}
	}
	return covered, nil
}

// OutsideTaskReason names the files and what to do about them.
func OutsideTaskReason(files []string) string {
	return "code changed during this session that no task covers: " + strings.Join(files, ", ") +
		". Every code change goes through a run task: undo these changes, or start a task of the run that works " +
		"here (`openrecord run task start <run> <task>`) and redo them inside it."
}

// TakeSessionPhoto is the SessionStart half of issue 23: it records, once,
// which code files were already changed when the session started in repo —
// a resumed, compacted or cleared session keeps the photo it has — and
// prunes stale pending photos. Best effort: anything it cannot do, it
// skips, because a session must never fail to start over it.
func TakeSessionPhoto(d Deps, repo, sessionID string) {
	main := MainCheckout(d.Git, repo)
	prunePendingSessions(main, PendingSessionMaxAge, d.Clock.Now())
	if _, _, found, err := FindSession(main, sessionID); err != nil || found {
		return
	}
	snapshot, err := CaptureChangedFiles(d, repo)
	if err != nil {
		return
	}
	session := store.Session{
		ID: sessionID, Repo: repo, Head: GitHeadCommit(d, repo), Snapshot: snapshot,
		Started: d.today(),
	}
	_ = store.SaveSessionAt(main, store.PendingSessionFilePath(sessionID), session)
}

// prunePendingSessions removes pending photos older than maxAge: a session
// that ended without ever using a run, and without Claude Code reporting its
// end, leaves one behind that nothing will ever read.
func prunePendingSessions(repo string, maxAge time.Duration, now time.Time) {
	dir := filepath.Join(repo, filepath.FromSlash(store.PendingSessionsDir))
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
