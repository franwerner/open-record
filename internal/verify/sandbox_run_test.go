package verify

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/franwerner/open-record/internal/store"
)

func stepsLine(steps []StepResult) string {
	var parts []string
	for _, step := range steps {
		parts = append(parts, step.Step+"="+step.Result)
	}
	return joined(parts)
}

func TestSandboxRunWholeCycleWaitsUntilReadyAnswers2xx(t *testing.T) {
	repo := verifyStore(t)
	deps, f := newDeps()
	f.http.statuses = []int{503, 503, 200}

	result, rejected, err := SandboxRun(deps, repo, SandboxRunInput{IDs: []string{sandboxID}})
	if err != nil || rejected != nil {
		t.Fatalf("SandboxRun: rejected %v, err %v", rejected, err)
	}
	if !result.OK || result.Entry == nil {
		t.Fatalf("result = %+v, want an ok entry", result)
	}
	if got := stepsLine(result.Entry.Steps); got != "setup=ok | start=ok | ready=ok | exercise=ok | stop=ok" {
		t.Errorf("steps %s", got)
	}
	if f.http.probes != 3 || f.clock.slept != 2*readyHTTPInterval {
		t.Errorf("probes %d, slept %v; want 3 probes and two intervals", f.http.probes, f.clock.slept)
	}
	if got := result.Entry.Because.NeededBy; len(got) != 1 || got[0] != "e2e" {
		t.Errorf("needed_by = %v, want [e2e]", got)
	}
}

func TestSandboxRunReadyTimeoutSkipsExerciseButStillStops(t *testing.T) {
	repo := verifyStore(t)
	deps, f := newDeps()
	f.http.statuses = nil // nothing ever answers

	started := time.Now()
	result, _, err := SandboxRun(deps, repo, SandboxRunInput{IDs: []string{sandboxID}})
	if err != nil {
		t.Fatal(err)
	}
	if time.Since(started) > 2*time.Second {
		t.Error("the readiness wait slept for real")
	}
	if result.OK {
		t.Error("OK = true although ready never answered")
	}
	if got := stepsLine(result.Entry.Steps); got != "setup=ok | start=ok | ready=failed | exercise=skipped | stop=ok" {
		t.Errorf("steps %s", got)
	}
	if got := joined(f.shell.ran); got != "setup-db | start-app | stop-app" {
		t.Errorf("ran %s", got)
	}
	// Timeout 3s polled every 200ms: probes at 0s, 0.2s … 3.0s are still
	// inside it; the one at 3.2s is the first past the deadline.
	if f.http.probes != 17 {
		t.Errorf("probes = %d, want 17 for a 3s timeout", f.http.probes)
	}
	if ready := result.Entry.Steps[2]; ready.Seconds < 3 {
		t.Errorf("ready took %vs on the fake clock, want at least the 3s timeout", ready.Seconds)
	}
}

func TestSandboxRunRefusesMoreThanOneIDAndAnUndeclaredOne(t *testing.T) {
	repo := verifyStore(t)
	deps, _ := newDeps()
	_, _, err := SandboxRun(deps, repo, SandboxRunInput{IDs: []string{"a", "b"}})
	if err == nil || err.Error() != "sandbox run takes one argument (an id), got 2: a b" {
		t.Errorf("err = %v", err)
	}
	_, _, err = SandboxRun(deps, repo, SandboxRunInput{IDs: []string{"ghost"}})
	if err == nil || err.Error() != `sandbox run: "ghost" is not declared` {
		t.Errorf("err = %v", err)
	}
}

func TestSandboxRunFilesSelectsTheSandboxAGoverningCheckNeeds(t *testing.T) {
	repo := verifyStore(t)
	deps, _ := newDeps()
	result, _, err := SandboxRun(deps, repo, SandboxRunInput{Files: []string{"src/api/a.go"}})
	if err != nil {
		t.Fatal(err)
	}
	if result.Files == nil || len(result.Files.Sandboxes) != 1 || result.Files.Sandboxes[0].ID != sandboxID {
		t.Fatalf("files result = %+v", result.Files)
	}
	result, _, err = SandboxRun(deps, repo, SandboxRunInput{Files: []string{"elsewhere/a.go"}})
	if err != nil || len(result.Files.Sandboxes) != 0 {
		t.Errorf("an ungoverned file selected %+v, err %v", result.Files, err)
	}
}

func TestStepResultKeepsKeyOrderAndDoesNotEscapeShell(t *testing.T) {
	// cli writes through an encoder with HTML escaping off; json.Marshal
	// would escape the output of any MarshalJSON again.
	var raw bytes.Buffer
	encoder := json.NewEncoder(&raw)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(StepResult{Step: "setup", Kind: "command", Value: "a && b > c", Result: "ok", Seconds: 0.5}); err != nil {
		t.Fatal(err)
	}
	if want := `{"step":"setup","command":"a && b > c","result":"ok","seconds":0.5}` + "\n"; raw.String() != want {
		t.Errorf("got %s, want %s", raw.String(), want)
	}
}

func TestSandboxEditSwitchesReadyAndRemoveIsHeldByANeedingCheck(t *testing.T) {
	repo := verifyStore(t)
	item, err := EditSandbox(repo, sandboxID, SandboxFields{ReadyLog: " listening "})
	if err != nil {
		t.Fatal(err)
	}
	if item.Ready.Http != "" || item.Ready.Log != "listening" || item.Ready.Timeout != 3 {
		t.Errorf("ready = %+v, want log only, timeout kept", item.Ready)
	}
	err = RemoveSandbox(repo, sandboxID)
	if err == nil || err.Error() != `"app" is still needed by 1 check(s) and was not removed: e2e` {
		t.Errorf("err = %v", err)
	}
	if err := RemoveCheck(repo, "e2e"); err != nil {
		t.Fatal(err)
	}
	if err := RemoveSandbox(repo, sandboxID); err != nil {
		t.Fatal(err)
	}
	if set, err := store.LoadSandboxes(repo); err != nil || len(set.Sandboxes) != 0 {
		t.Errorf("sandboxes after remove = %+v, %v", set, err)
	}
}

func TestAddSandboxFillsDefaultsAndRefusesADuplicate(t *testing.T) {
	repo := verifyStore(t)
	item, err := AddSandbox(repo, "worker", SandboxFields{
		Description: "w", Components: []string{"api"}, Start: "start-w", ReadyHTTP: readyURL, LogsSource: "w.log", Stop: "stop-w",
	})
	if err != nil {
		t.Fatal(err)
	}
	if item.Ready.Timeout != store.DefaultReadyTimeout || item.Logs.Format != store.DefaultLogsFormat {
		t.Errorf("defaults not filled: %+v", item)
	}
	if _, err := AddSandbox(repo, "worker", SandboxFields{}); err == nil {
		t.Error("a duplicate id was accepted")
	}
	if _, err := AddSandbox(repo, "other", SandboxFields{ReadyTimeout: "60s"}); err == nil {
		t.Error("an invalid --ready-timeout was accepted")
	}
}

// ParseReadyTimeout is the one place --ready-timeout's raw flag text is
// told apart from "not given" at all (0, never a value
// `sandbox-ready-timeout-invalid` could also mean).
func TestParseReadyTimeout(t *testing.T) {
	t.Run("empty means not given", func(t *testing.T) {
		seconds, err := ParseReadyTimeout("")
		if err != nil || seconds != 0 {
			t.Errorf("ParseReadyTimeout(\"\") = %d, %v, want 0, nil", seconds, err)
		}
	})

	t.Run("a positive integer is accepted", func(t *testing.T) {
		seconds, err := ParseReadyTimeout("90")
		if err != nil || seconds != 90 {
			t.Errorf("ParseReadyTimeout(\"90\") = %d, %v, want 90, nil", seconds, err)
		}
	})

	for _, invalid := range []string{"0", "-1", "1.5", "60s", "not-a-number"} {
		t.Run("rejected: "+invalid, func(t *testing.T) {
			if _, err := ParseReadyTimeout(invalid); err == nil {
				t.Errorf("ParseReadyTimeout(%q) accepted", invalid)
			}
		})
	}
}
