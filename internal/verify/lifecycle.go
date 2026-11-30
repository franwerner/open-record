package verify

import (
	"bytes"
	"encoding/json"
	"time"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// Task 13b: `check run` and `sandbox run`. There is no `verify` command;
// `run` was added to the existing `check` and `sandbox` groups instead,
// because the mechanical half of running a check or a sandbox (completing
// `{files}`, bringing an environment up, tearing it down, reporting
// pass/fail) is exactly what a binary should enforce deterministically
// rather than leave to whoever is implementing a task to reconstruct from
// `impact`'s output by hand every time. Judgment — which checks a task
// actually needs, what a sandbox's logs mean against what it `observes` —
// stays with whoever is driving; see docs/reference/cli-verify.md#check-run and
// docs/reference/cli-verify.md#sandbox-run.
//
// Output and execution logs are deliberately not stored anywhere in this
// task (no id, no `.openrecord/logs/`); a check's command output is
// discarded rather than captured — the simplest of the two choices the
// brief allowed, and nothing here needed the other one. Neither checks nor
// a sandbox's own setup/start/exercise/stop carry a timeout yet; only
// `ready` does, because without one a sandbox that never comes up would
// hang the whole command forever. Both are deferred to a follow-up task,
// same as the task's own "Fuera de esta tarea" says.

// StepResult is one lifecycle step `sandbox run`/`check run` reports: what
// ran — a shell command, or the URL/line `ready` waited on — and whether it
// succeeded, failed, or was skipped because an earlier step in the same
// cycle already failed (`stop` is the one step that never skips). Kind
// names which JSON key carries Value — "command" for every step except
// `ready`, which carries "http" or "log" instead, so a reader can tell "ran
// this" from "waited for this" without parsing Step. MarshalJSON keeps the
// field order stable (step, the command/http/log key, result, seconds)
// rather than whatever a struct tag's declared order would otherwise give.
type StepResult struct {
	Step    string
	Kind    string
	Value   string
	Result  string
	Seconds float64
}

func (s StepResult) MarshalJSON() ([]byte, error) {
	// A shell command routinely carries `&`, `<` or `>` — redirections,
	// backgrounding — none of which are HTML, so this never escapes them
	// the way json.Marshal's own default would; the same reasoning
	// governance.Output.MarshalJSON already follows for the rest of the
	// hand-rolled JSON.
	var buffer bytes.Buffer
	buffer.WriteByte('{')
	write := func(key string, value any) error {
		if buffer.Len() > 1 {
			buffer.WriteByte(',')
		}
		encodedKey, err := json.Marshal(key)
		if err != nil {
			return err
		}
		buffer.Write(encodedKey)
		buffer.WriteByte(':')
		var encoded bytes.Buffer
		encoder := json.NewEncoder(&encoded)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(value); err != nil {
			return err
		}
		encodedValue := bytes.TrimRight(encoded.Bytes(), "\n")
		buffer.Write(encodedValue)
		return nil
	}
	if err := write("step", s.Step); err != nil {
		return nil, err
	}
	if err := write(s.Kind, s.Value); err != nil {
		return nil, err
	}
	if err := write("result", s.Result); err != nil {
		return nil, err
	}
	if err := write("seconds", s.Seconds); err != nil {
		return nil, err
	}
	buffer.WriteByte('}')
	return buffer.Bytes(), nil
}

// runCommand runs command through the Shell port, with repoRoot as its
// working directory — the one execution path both `check run` and `sandbox
// run` use for every step (setup, start, exercise, stop, and a check's own
// command), timed on deps' clock. Its output is discarded: neither captured
// for the JSON result (13b's "Decidido" explicitly leaves logs and output
// for a later task) nor streamed anywhere.
func runCommand(deps Deps, repoRoot, command string) (seconds float64, err error) {
	start := deps.Clock.Now()
	err = deps.Shell.Run(repoRoot, command)
	return deps.since(start), err
}

// readyHTTPInterval is how often waitReady polls a ready.http URL, and how
// long each probe may take.
const readyHTTPInterval = 200 * time.Millisecond

// waitReady blocks until sandbox's ready condition is satisfied or its
// timeout elapses. Only ready.http is implemented: polling a URL until it
// answers 2xx is a few lines with the standard library. ready.log — waiting
// for a line in `start`'s own output — needs that output captured live
// while `start`'s process keeps running in the background, which the brief
// explicitly allowed deferring ("if that is impractical, implement http
// only and report it as a decision"); this is that decision, reported here
// rather than attempted half-way. A sandbox declaring ready.log always
// fails this step until a later task adds it.
func waitReady(deps Deps, ready store.Ready) error {
	timeout := ready.Timeout
	if timeout <= 0 {
		timeout = store.DefaultReadyTimeout
	}
	deadline := deps.Clock.Now().Add(time.Duration(timeout) * time.Second)

	if ready.Http == "" {
		return finding.Errorf(finding.CodeUsage,
			"ready.log is not implemented by `check run`/`sandbox run` yet — declare ready.http instead")
	}

	for {
		status, err := deps.HTTP.Get(ready.Http, readyHTTPInterval)
		if err == nil && status >= 200 && status < 300 {
			return nil
		}
		if deps.Clock.Now().After(deadline) {
			return finding.Errorf(finding.CodeUsage, "ready.http %q never answered 2xx within %ds", ready.Http, timeout)
		}
		deps.Clock.Sleep(readyHTTPInterval)
	}
}

// sandboxBringUp runs setup and start, in order, skipping whatever is left
// once one of them fails — the first half of either command's lifecycle,
// stopping short of `ready` on purpose: a caller that only wants to know
// setup/start succeeded (none exists today, but ready and bring-up are
// kept separable for that reason) can stop reading steps there.
func sandboxBringUp(deps Deps, repoRoot string, sandbox store.Sandbox) (steps []StepResult, ok bool) {
	ok = true
	runCommandStep := func(name, command string) {
		if !ok {
			steps = append(steps, StepResult{Step: name, Kind: "command", Value: command, Result: "skipped"})
			return
		}
		elapsed, err := runCommand(deps, repoRoot, command)
		result := "ok"
		if err != nil {
			result = "failed"
			ok = false
		}
		steps = append(steps, StepResult{Step: name, Kind: "command", Value: command, Result: result, Seconds: elapsed})
	}

	for _, command := range sandbox.Setup {
		runCommandStep("setup", command)
	}
	if sandbox.Start != "" {
		runCommandStep("start", sandbox.Start)
	}
	return steps, ok
}

// sandboxWaitReady appends `ready`'s own step to steps, skipping the wait
// entirely (reported "skipped") when upSoFar is already false — bring-up
// failed, so there is nothing to wait for. Returns whether ready itself
// succeeded.
func sandboxWaitReady(deps Deps, steps []StepResult, sandbox store.Sandbox, upSoFar bool) ([]StepResult, bool) {
	readyKind, readyValue := "http", sandbox.Ready.Http
	if sandbox.Ready.Log != "" {
		readyKind, readyValue = "log", sandbox.Ready.Log
	}
	if !upSoFar {
		return append(steps, StepResult{Step: "ready", Kind: readyKind, Value: readyValue, Result: "skipped"}), false
	}
	start := deps.Clock.Now()
	err := waitReady(deps, sandbox.Ready)
	elapsed := deps.since(start)
	result := "ok"
	ready := true
	if err != nil {
		result = "failed"
		ready = false
	}
	return append(steps, StepResult{Step: "ready", Kind: readyKind, Value: readyValue, Result: result, Seconds: elapsed}), ready
}

// sandboxTearDown always actually runs sandbox.Stop — the one step that
// never skips, regardless of what failed upstream — and returns its own
// step plus whether it succeeded.
func sandboxTearDown(deps Deps, repoRoot string, sandbox store.Sandbox) (StepResult, bool) {
	elapsed, err := runCommand(deps, repoRoot, sandbox.Stop)
	result := "ok"
	if err != nil {
		result = "failed"
	}
	return StepResult{Step: "stop", Kind: "command", Value: sandbox.Stop, Result: result, Seconds: elapsed}, err == nil
}

// sandboxCycle runs a sandbox's whole lifecycle for `sandbox run`: setup,
// start and ready (sandboxBringUp + sandboxWaitReady), then — only when
// includeExercise — its exercise commands, and always its stop
// (sandboxTearDown), in that order. Once any step fails, every later one
// before stop is reported "skipped" rather than attempted. upOK reports
// whether setup, start and ready all succeeded; cycleOK reports whether
// the whole cycle, through stop, had nothing fail at all. `check run`'s
// own use of a needed sandbox does NOT go through this function — it
// needs the sandbox to stay up while its checks run, so it calls
// sandboxBringUp/sandboxWaitReady and sandboxTearDown directly, with its
// checks run in between; see ExecuteChecks.
func sandboxCycle(deps Deps, repoRoot string, sandbox store.Sandbox, includeExercise bool) (steps []StepResult, upOK bool, cycleOK bool) {
	steps, setupOK := sandboxBringUp(deps, repoRoot, sandbox)
	steps, readyOK := sandboxWaitReady(deps, steps, sandbox, setupOK)
	upOK = readyOK
	failed := !readyOK

	if includeExercise {
		for _, command := range sandbox.Exercise {
			if failed {
				steps = append(steps, StepResult{Step: "exercise", Kind: "command", Value: command, Result: "skipped"})
				continue
			}
			elapsed, err := runCommand(deps, repoRoot, command)
			result := "ok"
			if err != nil {
				result = "failed"
				failed = true
			}
			steps = append(steps, StepResult{Step: "exercise", Kind: "command", Value: command, Result: result, Seconds: elapsed})
		}
	}

	stopStep, stopOK := sandboxTearDown(deps, repoRoot, sandbox)
	steps = append(steps, stopStep)

	cycleOK = !failed && stopOK
	return steps, upOK, cycleOK
}
