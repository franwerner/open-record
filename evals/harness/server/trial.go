package server

import (
	"encoding/json"
	"net/http"
	"strconv"
	"unicode/utf8"

	"github.com/franwerner/open-record/evals/harness/results"
	"github.com/franwerner/open-record/evals/harness/workflow"
)

// TrialDetail is one trial as the Trial screen shows it: each step's transcript beside its checks.
type TrialDetail struct {
	Run     results.Run        `json:"run"`
	Index   int                `json:"index"`
	Of      int                `json:"of"`
	Trial   int                `json:"trial"`
	Example string             `json:"example,omitempty"`
	Variant string             `json:"variant,omitempty"`
	Pass    bool               `json:"pass"`
	Reached int                `json:"reached"`
	Score   float64            `json:"score"`
	Sec     float64            `json:"sec"`
	Tok     [3]float64         `json:"tok"`
	CostUSD *float64           `json:"cost_usd"`
	Invalid string             `json:"invalid,omitempty"`
	Error   string             `json:"error,omitempty"`
	Steps   []TrialStep        `json:"steps"`
	Final   []workflow.Outcome `json:"final"`
}

// TrialStep is one step of a trial: its transcript, in order, and its checks.
type TrialStep struct {
	ID       string             `json:"id"`
	Type     string             `json:"type"`
	Sec      float64            `json:"sec"`
	Error    string             `json:"error,omitempty"`
	Ended    string             `json:"ended,omitempty"`
	Answer   string             `json:"answer"`
	Items    []Item             `json:"items"`
	Outcomes []workflow.Outcome `json:"outcomes"`
}

// Item is one moment of a transcript: a message of the person or the agent, or a tool call with its result.
type Item struct {
	Kind string `json:"kind"` // person, agent, tool
	Text string `json:"text,omitempty"`
	// tool only: the tool_use id a check's At names, the tool, a one-line summary of its input, the whole
	// input, its result and whether it was an error.
	ID      string         `json:"id,omitempty"`
	Tool    string         `json:"tool,omitempty"`
	Summary string         `json:"summary,omitempty"`
	Input   map[string]any `json:"input,omitempty"`
	Result  string         `json:"result,omitempty"`
	IsError bool           `json:"is_error,omitempty"`
}

// resultLimit is the most characters of a tool result an item carries.
const resultLimit = 20000

func (s Server) trial(w http.ResponseWriter, r *http.Request) {
	run, err := s.run(r)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil {
		writeError(w, http.StatusNotFound, "no trial "+r.PathValue("n"))
		return
	}
	raw, err := s.DB.Raw(run.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if raw == nil {
		writeError(w, http.StatusNotFound, "this run kept no raw results")
		return
	}
	trials, err := rawTrials(raw)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if n < 0 || n >= len(trials) {
		writeError(w, http.StatusNotFound, "no trial "+r.PathValue("n"))
		return
	}
	// The case file as it is now says what each step sent; the run's own trials say the rest.
	types := map[string]workflow.Step{}
	if c, err := s.loadCase(splitBenchmark(run.Benchmark)); err == nil {
		for _, st := range c.Steps {
			types[st.ID] = st
		}
	}
	writeJSON(w, TrialOf(run, trials, n, types))
}

func splitBenchmark(b string) (role, name string) {
	for i := len(b) - 1; i >= 0; i-- {
		if b[i] == '/' {
			return b[:i], b[i+1:]
		}
	}
	return "", b
}

// TrialOf is the n-th trial of a run, its transcript split by step. A step's turns are those it recorded; a
// trial recorded before steps kept them is split as the steps ran: a say step answered one message, a talk
// step one per agent line of its conversation, an ask or change step none.
func TrialOf(run results.Run, trials []workflow.Trial, n int, steps map[string]workflow.Step) TrialDetail {
	t := trials[n]
	d := TrialDetail{
		Run: run, Index: n, Of: len(trials), Trial: t.Trial, Example: t.Example, Variant: t.Variant, Pass: t.Pass,
		Reached: t.Reached, Score: t.Score, Sec: t.Sec, Tok: t.Tok, Invalid: t.Invalid, Error: t.Error,
		Steps: []TrialStep{}, Final: orEmpty(t.Final), CostUSD: costOf(t.Events),
	}
	next := 0
	for _, st := range t.Steps {
		def := steps[st.ID]
		typ := def.Type
		turns := st.Turns
		if turns == nil {
			count := 0
			switch {
			case len(st.Conversation) > 0:
				typ = "talk"
				for _, l := range st.Conversation {
					if l.Who == "agent" {
						count++
					}
				}
			case st.Reply != nil:
				typ = "ask"
			case typ == "say" || typ == "talk" || (typ == "" && st.Answer != ""):
				count = 1
			}
			for i := 0; i < count && next < len(t.Events); i++ {
				turns = append(turns, next)
				next++
			}
		}
		ts := TrialStep{ID: st.ID, Type: typ, Sec: st.Sec, Error: st.Error, Ended: st.Ended, Answer: st.Answer, Items: []Item{}, Outcomes: orEmpty(st.Outcomes)}
		var persons []string
		for _, l := range st.Conversation {
			if l.Who == "person" {
				persons = append(persons, l.Text)
			}
		}
		for i, turn := range turns {
			if turn < 0 || turn >= len(t.Events) {
				continue
			}
			switch {
			case i < len(persons):
				ts.Items = append(ts.Items, Item{Kind: "person", Text: persons[i]})
			case i == 0 && def.Say != "":
				ts.Items = append(ts.Items, Item{Kind: "person", Text: def.Say})
			}
			ts.Items = append(ts.Items, itemsOf(t.Events[turn])...)
		}
		d.Steps = append(d.Steps, ts)
	}
	return d
}

func orEmpty(o []workflow.Outcome) []workflow.Outcome {
	if o == nil {
		return []workflow.Outcome{}
	}
	return o
}

// itemsOf turns one turn's stream-json events into transcript items: the agent's texts and its tool calls,
// each with the result that answered it.
func itemsOf(events []json.RawMessage) []Item {
	var items []Item
	at := map[string]int{}
	for _, raw := range events {
		var e struct {
			Type    string `json:"type"`
			Message struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(raw, &e) != nil {
			continue
		}
		var blocks []map[string]any
		if json.Unmarshal(e.Message.Content, &blocks) != nil {
			continue
		}
		for _, b := range blocks {
			switch {
			case e.Type == "assistant" && b["type"] == "text":
				if text, _ := b["text"].(string); text != "" {
					items = append(items, Item{Kind: "agent", Text: text})
				}
			case e.Type == "assistant" && b["type"] == "tool_use":
				id, _ := b["id"].(string)
				name, _ := b["name"].(string)
				input, _ := b["input"].(map[string]any)
				at[id] = len(items)
				items = append(items, Item{Kind: "tool", ID: id, Tool: name, Summary: summary(name, input), Input: input})
			case e.Type == "user" && b["type"] == "tool_result":
				id, _ := b["tool_use_id"].(string)
				if i, ok := at[id]; ok {
					items[i].Result = cut(contentText(b["content"]), resultLimit)
					items[i].IsError, _ = b["is_error"].(bool)
				}
			}
		}
	}
	return items
}

// summary is a tool call in one line: the command, the file or the pattern it is about.
func summary(tool string, input map[string]any) string {
	for _, k := range []string{"command", "file_path", "pattern", "path", "subagent_type", "description"} {
		if v, ok := input[k].(string); ok && v != "" {
			return cut(v, 300)
		}
	}
	b, _ := json.Marshal(input)
	return cut(tool+" "+string(b), 300)
}

func contentText(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	out := ""
	if list, ok := v.([]any); ok {
		for _, x := range list {
			if m, ok := x.(map[string]any); ok {
				if t, ok := m["text"].(string); ok {
					out += t
				}
			}
		}
	}
	return out
}

// cut keeps the first n bytes of s, never splitting a character.
func cut(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n] + "…"
}

// costOf is the API-priced cost the trial's sessions report, nil when none does.
func costOf(events [][]json.RawMessage) *float64 {
	sum, found := 0.0, false
	for _, turn := range events {
		for _, raw := range turn {
			var e struct {
				Type string   `json:"type"`
				Cost *float64 `json:"total_cost_usd"`
			}
			if json.Unmarshal(raw, &e) == nil && e.Type == "result" && e.Cost != nil {
				sum += *e.Cost
				found = true
			}
		}
	}
	if !found {
		return nil
	}
	return &sum
}
