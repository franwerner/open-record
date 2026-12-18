package workflow

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/franwerner/open-record/evals/harness"
)

// The agent under test: a Claude Code session as orlab, in the trial's project, with openrecord's skills
// deployed in it. Each `say` is one turn; later turns resume the same session. Edits are accepted, so a hand
// edit can happen and be caught. Besides the built-in tools, the MCP servers the shipped skills rely on are
// allowed: codegraph (code exploration) and context7 (library documentation), which evals/lab/setup.sh
// registers for orlab; openrecord-implement refuses to start without both.

// Said is what one turn of the agent gave.
type Said struct {
	SessionID string
	Events    []json.RawMessage
	Answer    string
	Error     string
	Tok       [3]float64
	Sec       float64
}

// agentTools are the tools the agent under test may use: built-in ones, and every tool of the MCP servers
// the shipped skills need (a bare `mcp__<server>` allows all of that server's tools).
var agentTools = []string{"Bash", "Edit", "Write", "Read", "Glob", "Grep", "mcp__codegraph", "mcp__context7"}

var agentFlags = "-p --output-format stream-json --verbose --permission-mode acceptEdits --allowedTools " +
	harness.Quote(strings.Join(agentTools, " "))

// orlabKeysFile is orlab's file of keys, which evals/lab/setup.sh writes: OPENROUTER_API_KEY among them.
const orlabKeysFile = "~/creds.env"

// AgentCommand is the shell command, run as orlab, of one turn of the agent in project, resuming sessionID
// when given, with model and, when not empty, effort. With creds (world.creds), it first exports every variable of orlab's ~/creds.env, and fails
// saying so when the file is missing; the file is only read by orlab's shell, never by the harness.
func AgentCommand(project, sessionID, model, effort string, creds bool) string {
	resume := " --model " + harness.Quote(model)
	if effort != "" {
		resume += " --effort " + harness.Quote(effort)
	}
	if sessionID != "" {
		resume += " --resume " + harness.Quote(sessionID)
	}
	cmd := InProject(project, "claude "+agentFlags+resume)
	if creds {
		cmd = "{ [ -f " + orlabKeysFile + " ] || { echo 'world.creds: orlab has no " + orlabKeysFile + " (evals/lab/setup.sh writes it)' >&2; exit 1; }; } && " +
			"set -a && . " + orlabKeysFile + " && set +a && " + cmd
	}
	return cmd
}

// Say sends text to the agent in project, resuming sessionID when given, with model and effort; creds loads orlab's ~/creds.env
// into the session (world.creds).
func Say(project, text, sessionID, model, effort string, creds bool) Said {
	t0 := time.Now()
	r := AsOrlab(AgentCommand(project, sessionID, model, effort, creds), &text)
	events := []json.RawMessage{}
	for _, line := range strings.Split(r.Stdout, "\n") {
		if strings.TrimSpace(line) == "" || !json.Valid([]byte(line)) {
			continue
		}
		events = append(events, json.RawMessage(line))
	}
	var result map[string]any
	id := ""
	for _, e := range events {
		d := object(e)
		if d["type"] == "result" {
			result = d
		}
		if s, ok := d["session_id"]; ok && truthy(s) {
			id = harness.JSString(s)
		}
	}
	u, _ := result["usage"].(map[string]any)
	s := Said{SessionID: id, Events: events, Sec: harness.Round(time.Since(t0).Seconds())}
	s.Tok = [3]float64{num(u["input_tokens"]) + num(u["cache_creation_input_tokens"]), num(u["cache_read_input_tokens"]), num(u["output_tokens"])}
	if result == nil {
		why := r.Stderr
		if why == "" {
			why = r.Stdout
		}
		s.Error = "the session gave no result (exit " + itoa(r.Code) + "): " + harness.Tail(why, 400)
		return s
	}
	answer := ""
	if res, ok := result["result"]; ok && res != nil {
		answer = harness.JSString(res)
	}
	s.Answer = answer
	if isErr, _ := result["is_error"].(bool); isErr {
		s.Error = "error"
		if res, ok := result["result"]; ok && res != nil {
			s.Error = harness.JSString(res)
		}
	}
	return s
}

// ToolUse is one tool call of the agent.
type ToolUse struct {
	// ID is the tool_use block's id, which its result and a check's evidence name.
	ID    string
	Name  string
	Input map[string]any
}

// ToolUses lists the tool calls in events: name and input.
func ToolUses(events []json.RawMessage) []ToolUse {
	var out []ToolUse
	for _, raw := range events {
		e := object(raw)
		if e["type"] != "assistant" {
			continue
		}
		msg, _ := e["message"].(map[string]any)
		content, _ := msg["content"].([]any)
		for _, b := range content {
			block, _ := b.(map[string]any)
			if block["type"] != "tool_use" {
				continue
			}
			input, ok := block["input"].(map[string]any)
			if !ok {
				input = map[string]any{}
			}
			id, _ := block["id"].(string)
			out = append(out, ToolUse{ID: id, Name: harness.JSString(block["name"]), Input: input})
		}
	}
	return out
}

// ToolCall is one tool call of the agent with what the tool answered.
type ToolCall struct {
	ID     string
	Name   string
	Input  map[string]any
	Result string
	// Error: the result is an error — the call was refused, or the command failed.
	Error bool
}

// ToolCalls lists the tool calls in events, in order, each with its result: the text of the tool_result
// block that answers it, empty when none does.
func ToolCalls(events []json.RawMessage) []ToolCall {
	var out []ToolCall
	at := map[string]int{}
	for _, raw := range events {
		e := object(raw)
		msg, _ := e["message"].(map[string]any)
		content, _ := msg["content"].([]any)
		for _, b := range content {
			block, _ := b.(map[string]any)
			switch {
			case e["type"] == "assistant" && block["type"] == "tool_use":
				input, ok := block["input"].(map[string]any)
				if !ok {
					input = map[string]any{}
				}
				id, _ := block["id"].(string)
				if id != "" {
					at[id] = len(out)
				}
				out = append(out, ToolCall{ID: id, Name: harness.JSString(block["name"]), Input: input})
			case e["type"] == "user" && block["type"] == "tool_result":
				id, _ := block["tool_use_id"].(string)
				if i, ok := at[id]; ok {
					out[i].Result = resultText(block["content"])
					out[i].Error, _ = block["is_error"].(bool)
				}
			}
		}
	}
	return out
}

// resultText is a tool_result's content as text: a string, or the text of its text blocks.
func resultText(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	xs, _ := v.([]any)
	var parts []string
	for _, x := range xs {
		b, _ := x.(map[string]any)
		if t, ok := b["text"].(string); ok {
			parts = append(parts, t)
		}
	}
	return strings.Join(parts, "\n")
}

// object is an event as a JSON object; nil when it is not one.
func object(raw json.RawMessage) map[string]any {
	var m map[string]any
	if json.Unmarshal(raw, &m) != nil {
		return nil
	}
	return m
}

func num(v any) float64 {
	f, _ := v.(float64)
	return f
}

func truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case string:
		return x != ""
	case bool:
		return x
	case float64:
		return x != 0
	}
	return true
}

func itoa(n int) string { return harness.JSString(n) }

// DeniedCalls lists the ids of the tool calls the session reports as denied: the permission_denials of its
// result events, which hold every call a hook or a permission rule refused.
func DeniedCalls(events []json.RawMessage) map[string]bool {
	out := map[string]bool{}
	for _, raw := range events {
		e := object(raw)
		if e["type"] != "result" {
			continue
		}
		denials, _ := e["permission_denials"].([]any)
		for _, d := range denials {
			x, _ := d.(map[string]any)
			if id, ok := x["tool_use_id"].(string); ok {
				out[id] = true
			}
		}
	}
	return out
}
