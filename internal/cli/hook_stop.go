package cli

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// hook_stop.go implements `openrecord run guard finish` (alias `hook stop`) — the Claude Code Stop
// hook `openrecord protect` installs (issue 19, docs/reference/cli-claude-code.md#hook).
//
// It never runs a check: `run task done` is the one place checks run. All
// it guarantees is that an agent does not end its turn with a task still
// `in_progress` without being told — and that, if it insists, the person
// is. Stop fires at the end of every turn, including a turn that only asks
// the person a question mid-task, so it blocks once and then lets go:
// Claude Code's `stop_hook_active` says the agent is already continuing
// because of a Stop hook (verified against https://code.claude.com/docs/en/hooks,
// 2026-11-08: `decision: "block"` with a required `reason` keeps the agent
// going; `systemMessage` is shown to the person).

// stopInput is the subset of Claude Code's Stop payload this command reads.
type stopInput struct {
	StopHookActive bool   `json:"stop_hook_active"`
	SessionID      string `json:"session_id"`
}

// stopOutput is Claude Code's Stop hook output: a block (decision +
// reason, read by the agent), a note for the person (systemMessage), or
// nothing at all — every field omitted lets the agent stop.
type stopOutput struct {
	Decision      string `json:"decision,omitempty"`
	Reason        string `json:"reason,omitempty"`
	SystemMessage string `json:"systemMessage,omitempty"`
}

func runHookStop(env Env, args []string) error {
	if len(args) > 0 {
		return Errorf(finding.CodeUsage, "hook stop takes no arguments, got %q — it reads the Stop event as JSON on stdin", args[0])
	}
	raw, err := io.ReadAll(os.Stdin)
	if err != nil {
		return Errorf(finding.CodeUsage, "hook stop: reading stdin: %v", err)
	}
	var input stopInput
	// Fails loud for the same reason `hook check` does: unparseable stdin
	// is this command being miscalled, not a stop to judge.
	if err := json.Unmarshal(raw, &input); err != nil {
		return Errorf(finding.CodeUsage, "hook stop: stdin is not the Stop JSON Claude Code sends: %v", err)
	}
	repo := hookRepo(env)
	out := decideStop(input.StopHookActive, loadStopState(repo))
	if out == (stopOutput{}) {
		out = decideOutsideTask(input.StopHookActive, repo, sessionIDFrom(input.SessionID))
	}
	return env.WriteJSON(out)
}

// decideOutsideTask is Stop's second check (issue 23): code this session
// changed that no task covers. Same once-then-tell-the-person shape as the
// open-task reminder.
func decideOutsideTask(stopHookActive bool, repo, sessionID string) stopOutput {
	if sessionID == "" || !isDir(filepath.Join(repo, store.Root)) {
		return stopOutput{}
	}
	main := mainCheckout(repo)
	session, _, found, err := findSession(main, sessionID)
	if err != nil || !found {
		return stopOutput{}
	}
	files, err := outsideTaskChanges(main, session)
	if err != nil || len(files) == 0 {
		return stopOutput{}
	}
	if stopHookActive {
		return stopOutput{SystemMessage: "openrecord: " + outsideTaskReason(files)}
	}
	return stopOutput{Decision: "block", Reason: outsideTaskReason(files)}
}

// loadStopState is what Stop judges: any task in progress in any of the
// repository's runs, wherever its worktree is. A session in the main
// checkout may be driving a run's worktree, so the reminder is not limited
// to the run that works where the session started.
func loadStopState(repo string) guardState {
	if !isDir(filepath.Join(repo, store.Root)) {
		return guardState{}
	}
	state := guardState{storeExists: true}
	state.task, state.taskOpen, state.err = findOpenTask(mainCheckout(repo))
	return state
}

// decideStop is the pure decision: with a task in progress (or run state
// that cannot be read, which must never read as "nothing open"), block the
// first stop and tell the agent how to close the task; once the agent is
// already continuing because of that block, let it stop and tell the
// person instead.
func decideStop(stopHookActive bool, state guardState) stopOutput {
	if !state.storeExists {
		return stopOutput{}
	}
	if state.err != nil {
		problem := "openrecord cannot tell whether a task is still in progress: " + state.err.Error() +
			". Fix or remove that run until `openrecord run list` reads cleanly."
		if stopHookActive {
			return stopOutput{SystemMessage: problem}
		}
		return stopOutput{Decision: "block", Reason: problem}
	}
	if !state.taskOpen {
		return stopOutput{}
	}
	run, task := state.task.RunID, state.task.TaskID
	if stopHookActive {
		return stopOutput{SystemMessage: "openrecord: task `" + task + "` of run `" + run + "` is still in progress — " +
			"it was never closed with `openrecord run task done " + run + " " + task + "`, so its checks have not passed."}
	}
	return stopOutput{Decision: "block", Reason: "task `" + task + "` of run `" + run + "` is still in progress. " +
		"Close it with `openrecord run task done " + run + " " + task + "` (its checks must pass), or, if it needs a " +
		"decision nobody has made, add a gap with `openrecord run gap add " + run + "` so a person resolves it. If you are " +
		"waiting on the person, say so and stop again."}
}
