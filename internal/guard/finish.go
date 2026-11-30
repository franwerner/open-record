package guard

import (
	"encoding/json"
	"path/filepath"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/runs"
	"github.com/franwerner/open-record/internal/store"
)

// finish.go implements `openrecord run guard finish` (alias `hook stop`) — the Claude Code Stop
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

// StopOutput is Claude Code's Stop hook output: a block (decision +
// reason, read by the agent), a note for the person (systemMessage), or
// nothing at all — every field omitted lets the agent stop.
type StopOutput struct {
	Decision      string `json:"decision,omitempty"`
	Reason        string `json:"reason,omitempty"`
	SystemMessage string `json:"systemMessage,omitempty"`
}

// Finish is the Stop hook: raw is the Stop event Claude Code sends on
// stdin. It blocks the first stop while a run task is still in progress,
// or while code this session changed is covered by no task, and tells the
// person instead once the agent is already continuing because of it.
func Finish(d Deps, h Hook, raw []byte) (StopOutput, error) {
	var input stopInput
	// Fails loud for the same reason `hook check` does: unparseable stdin
	// is this command being miscalled, not a stop to judge.
	if err := json.Unmarshal(raw, &input); err != nil {
		return StopOutput{}, finding.Errorf(finding.CodeUsage, "hook stop: stdin is not the Stop JSON Claude Code sends: %v", err)
	}
	repo := hookRepo(h)
	out := decideStop(input.StopHookActive, loadStopState(d, repo))
	if out == (StopOutput{}) {
		out = decideOutsideTask(d, input.StopHookActive, repo, runs.SessionIDFrom(input.SessionID, h.SessionEnv))
	}
	return out, nil
}

// decideOutsideTask is Stop's second check (issue 23): code this session
// changed that no task covers. Same once-then-tell-the-person shape as the
// open-task reminder.
func decideOutsideTask(d Deps, stopHookActive bool, repo, sessionID string) StopOutput {
	if sessionID == "" || !isDir(filepath.Join(repo, store.Root)) {
		return StopOutput{}
	}
	main := runs.MainCheckout(d.Runs.Git, repo)
	session, _, found, err := runs.FindSession(main, sessionID)
	if err != nil || !found {
		return StopOutput{}
	}
	files, err := runs.OutsideTaskChanges(d.Runs, main, session)
	if err != nil || len(files) == 0 {
		return StopOutput{}
	}
	if stopHookActive {
		return StopOutput{SystemMessage: "openrecord: " + runs.OutsideTaskReason(files)}
	}
	return StopOutput{Decision: "block", Reason: runs.OutsideTaskReason(files)}
}

// loadStopState is what Stop judges: any task in progress in any of the
// repository's runs, wherever its worktree is. A session in the main
// checkout may be driving a run's worktree, so the reminder is not limited
// to the run that works where the session started.
func loadStopState(d Deps, repo string) guardState {
	if !isDir(filepath.Join(repo, store.Root)) {
		return guardState{}
	}
	state := guardState{storeExists: true}
	state.task, state.taskOpen, state.err = runs.FindOpenTask(runs.MainCheckout(d.Runs.Git, repo))
	return state
}

// decideStop is the pure decision: with a task in progress (or run state
// that cannot be read, which must never read as "nothing open"), block the
// first stop and tell the agent how to close the task; once the agent is
// already continuing because of that block, let it stop and tell the
// person instead.
func decideStop(stopHookActive bool, state guardState) StopOutput {
	if !state.storeExists {
		return StopOutput{}
	}
	if state.err != nil {
		problem := "openrecord cannot tell whether a task is still in progress: " + state.err.Error() +
			". Fix or remove that run until `openrecord run list` reads cleanly."
		if stopHookActive {
			return StopOutput{SystemMessage: problem}
		}
		return StopOutput{Decision: "block", Reason: problem}
	}
	if !state.taskOpen {
		return StopOutput{}
	}
	run, task := state.task.RunID, state.task.TaskID
	if stopHookActive {
		return StopOutput{SystemMessage: "openrecord: task `" + task + "` of run `" + run + "` is still in progress — " +
			"it was never closed with `openrecord run task done " + run + " " + task + "`, so its checks have not passed."}
	}
	return StopOutput{Decision: "block", Reason: "task `" + task + "` of run `" + run + "` is still in progress. " +
		"Close it with `openrecord run task done " + run + " " + task + "` (its checks must pass), or, if it needs a " +
		"decision nobody has made, add a gap with `openrecord run gap add " + run + "` so a person resolves it. If you are " +
		"waiting on the person, say so and stop again."}
}
