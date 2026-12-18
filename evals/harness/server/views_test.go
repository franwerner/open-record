package server_test

import (
	"encoding/json"
	"testing"

	"github.com/franwerner/open-record/evals/harness/results"
	"github.com/franwerner/open-record/evals/harness/server"
	"github.com/franwerner/open-record/evals/harness/workflow"
)

func yes(b bool) *bool { return &b }

func outcome(key, step string, pass *bool) workflow.Outcome {
	return workflow.Outcome{Key: key, Step: step, Weight: "must", Label: key, Pass: pass, How: "code"}
}

// Two trials: the first passes both steps, the second fails the first step's must and never reaches the second.
var trials = []workflow.Trial{
	{Trial: 1, Pass: true, Reached: 2, Steps: []workflow.StepResult{
		{ID: "a", Outcomes: []workflow.Outcome{outcome("a.1", "a", yes(true))}},
		{ID: "b", Outcomes: []workflow.Outcome{outcome("b.1", "b", nil)}},
	}},
	{Trial: 2, Reached: 0, Steps: []workflow.StepResult{
		{ID: "a", Outcomes: []workflow.Outcome{outcome("a.1", "a", yes(false))}},
	}},
}

func TestTheGridCountsTheTrialsThatReachedEachCheck(t *testing.T) {
	g := server.GridOf(trials)
	if len(g.Checks) != 2 || g.Checks[0].Key != "a.1" || g.Checks[1].Key != "b.1" {
		t.Fatalf("checks %+v", g.Checks)
	}
	if g.Checks[0].Passed != 1 || g.Checks[0].Of != 2 || g.Checks[1].Passed != 0 || g.Checks[1].Of != 1 {
		t.Errorf("counts %+v", g.Checks)
	}
	if _, reached := g.Trials[1].Cells["b.1"]; reached {
		t.Errorf("trial 2 never reached b.1, yet has a cell")
	}
	if g.Trials[0].Cells["b.1"].Pass != nil {
		t.Errorf("an unknown answer of the judge must stay unknown")
	}
}

func event(s string) json.RawMessage { return json.RawMessage(s) }

func TestATrialIsSplitByStepWithItsToolCallsAndTheirResults(t *testing.T) {
	turn := []json.RawMessage{
		event(`{"type":"system","subtype":"init","model":"claude-opus-5-5"}`),
		event(`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"openrecord map"}}]}}`),
		event(`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"ok"}]}}`),
		event(`{"type":"assistant","message":{"content":[{"type":"text","text":"Done."}]}}`),
		event(`{"type":"result","total_cost_usd":0.5}`),
	}
	trial := workflow.Trial{Trial: 1, Events: [][]json.RawMessage{turn, turn, turn}, Steps: []workflow.StepResult{
		{ID: "ask", Answer: "Done."}, // recorded before steps kept their turns: one turn, as a say step
		{ID: "talk", Conversation: []workflow.Line{{Who: "person", Text: "hi"}, {Who: "agent", Text: "Done."}, {Who: "person", Text: "more"}, {Who: "agent", Text: "Done."}}},
	}}
	steps := map[string]workflow.Step{"ask": {ID: "ask", Type: "say", Say: "Map it."}}
	d := server.TrialOf(results.Run{}, []workflow.Trial{trial}, 0, steps)
	if len(d.Steps) != 2 {
		t.Fatalf("steps %+v", d.Steps)
	}
	first := d.Steps[0].Items
	if len(first) != 3 || first[0].Kind != "person" || first[0].Text != "Map it." || first[1].ID != "t1" || first[1].Result != "ok" || first[1].Summary != "openrecord map" || first[2].Text != "Done." {
		t.Errorf("first step %+v", first)
	}
	second := d.Steps[1]
	if second.Type != "talk" || len(second.Items) != 6 || second.Items[3].Text != "more" {
		t.Errorf("talk step %+v", second)
	}
	if d.CostUSD == nil || *d.CostUSD != 1.5 {
		t.Errorf("cost %v", d.CostUSD)
	}
}
