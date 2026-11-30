package cli

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// Issue 23: sessions inside runs. See internal/store/run_session.go and
// docs/reference/cli-claude-code.md#run-guard-start.

// pendingSessionMaxAge is how long a session's photo waits for a run before
// it is pruned: past it, nothing will ever read it.
const pendingSessionMaxAge = 7 * 24 * time.Hour

type sessionStartInput struct {
	SessionID string `json:"session_id"`
}

// runGuardStart is the SessionStart hook: it takes the session's photo
// once — a resumed, compacted or cleared session keeps the one it has —
// and prunes stale pending photos. It never blocks a session from
// starting: anything it cannot do, it skips.
func runGuardStart(env Env, args []string) error {
	if len(args) > 0 {
		return Errorf(finding.CodeUsage, "run guard start takes no arguments, got %q — it reads the SessionStart event as JSON on stdin", args[0])
	}
	raw, err := io.ReadAll(os.Stdin)
	if err != nil {
		return Errorf(finding.CodeUsage, "run guard start: reading stdin: %v", err)
	}
	var input sessionStartInput
	if err := json.Unmarshal(raw, &input); err != nil {
		return Errorf(finding.CodeUsage, "run guard start: stdin is not the SessionStart JSON Claude Code sends: %v", err)
	}
	sessionID := sessionIDFrom(input.SessionID)
	repo := hookRepo(env)
	if sessionID == "" || !isDir(filepath.Join(repo, store.Root)) {
		return env.WriteJSON(map[string]any{})
	}
	main := mainCheckout(repo)
	store.PrunePendingSessions(main, pendingSessionMaxAge, time.Now())
	if _, _, found, err := findSession(main, sessionID); err != nil || found {
		return env.WriteJSON(map[string]any{})
	}
	snapshot, err := captureChangedFiles(repo)
	if err != nil {
		return env.WriteJSON(map[string]any{})
	}
	session := store.Session{
		ID: sessionID, Repo: repo, Head: gitHeadCommit(repo), Snapshot: snapshot,
		Started: time.Now().UTC().Format("2006-01-02"),
	}
	_ = store.SaveSessionAt(main, store.PendingSessionFilePath(sessionID), session)
	return env.WriteJSON(map[string]any{})
}

// sessionIDFrom is the session's id: the hook payload's, or else the
// CLAUDE_CODE_SESSION_ID Claude Code sets in every Bash and hook
// subprocess. "" when neither is a usable id.
func sessionIDFrom(fromInput string) string {
	id := strings.TrimSpace(fromInput)
	if id == "" {
		id = strings.TrimSpace(os.Getenv("CLAUDE_CODE_SESSION_ID"))
	}
	if !store.ValidID(id) {
		return ""
	}
	return id
}

// findSession finds a session's photo: pending, or adopted by any run.
func findSession(main, sessionID string) (store.Session, string, bool, error) {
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
// Code has no session, and that is fine.
func adoptSession(main, runID string) {
	sessionID := sessionIDFrom("")
	if sessionID == "" {
		return
	}
	target := store.SessionFilePath(runID, sessionID)
	if _, found, _ := store.LoadSessionAt(main, target); found {
		return
	}
	session, rel, found, err := findSession(main, sessionID)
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

// outsideTaskChanges lists the code files that changed during the session
// in the repository it works in and that no task covers: not already
// changed like this when the session started, not part of a done task's
// files there. While a task of that repository's run is in progress,
// whatever changes is that task's, so nothing is reported.
func outsideTaskChanges(main string, session store.Session) ([]string, error) {
	if !isDir(session.Repo) {
		return nil, nil
	}
	if _, open, err := openTaskIn(session.Repo); err != nil || open {
		return nil, err
	}
	current, err := captureChangedFiles(session.Repo)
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
		if !samePath(work, workRepo) {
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

// outsideTaskReason names the files and what to do about them.
func outsideTaskReason(files []string) string {
	return "code changed during this session that no task covers: " + strings.Join(files, ", ") +
		". Every code change goes through a run task: undo these changes, or start a task of the run that works " +
		"here (`openrecord run task start <run> <task>`) and redo them inside it."
}
