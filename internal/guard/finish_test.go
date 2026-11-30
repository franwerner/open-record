package guard

import (
	"errors"
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/runs"
)

func TestDecideStop(t *testing.T) {
	open := guardState{storeExists: true, taskOpen: true, task: runs.OpenTask{RunID: "run-1", TaskID: "work"}}

	t.Run("an open task blocks the first stop, naming how to close it", func(t *testing.T) {
		out := decideStop(false, open)
		if out.Decision != "block" {
			t.Fatalf("decision = %q, want block", out.Decision)
		}
		for _, want := range []string{"run-1", "work", "openrecord run task done run-1 work", "openrecord run gap add run-1"} {
			if !strings.Contains(out.Reason, want) {
				t.Errorf("reason does not mention %q: %q", want, out.Reason)
			}
		}
		if out.SystemMessage != "" {
			t.Errorf("a block carries a systemMessage: %q", out.SystemMessage)
		}
	})

	t.Run("an open task after a forced continuation lets it stop, telling the person", func(t *testing.T) {
		out := decideStop(true, open)
		if out.Decision != "" || out.Reason != "" {
			t.Fatalf("decision = %q (%q), want none: the agent was already told once", out.Decision, out.Reason)
		}
		for _, want := range []string{"run-1", "work", "in progress"} {
			if !strings.Contains(out.SystemMessage, want) {
				t.Errorf("systemMessage does not mention %q: %q", want, out.SystemMessage)
			}
		}
	})

	t.Run("no open task lets it stop silently", func(t *testing.T) {
		for _, state := range []guardState{{storeExists: true}, {}} {
			if out := decideStop(false, state); out != (StopOutput{}) {
				t.Errorf("decideStop(false, %+v) = %+v, want nothing", state, out)
			}
		}
	})

	t.Run("unreadable run state blocks once, then tells the person", func(t *testing.T) {
		broken := guardState{storeExists: true, err: errors.New("parse tasks.json: boom")}
		if out := decideStop(false, broken); out.Decision != "block" || !strings.Contains(out.Reason, "boom") {
			t.Errorf("first stop = %+v, want a block naming the error", out)
		}
		if out := decideStop(true, broken); out.Decision != "" || !strings.Contains(out.SystemMessage, "boom") {
			t.Errorf("forced continuation = %+v, want a systemMessage naming the error", out)
		}
	})
}
