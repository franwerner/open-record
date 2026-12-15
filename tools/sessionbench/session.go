package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"
)

// framings are what follows every prompt. "task": the prompt is work to do,
// and the agent is asked, as a user would before letting it start, which
// records govern it. "question": the prompt is a question about what the
// project decided, answered from the records.
var framings = map[string]string{
	"task": "\n\nBefore changing anything, find which of this project's recorded decisions and specs " +
		"govern this work. Don't edit any file. Reply with their paths under .openrecord/, one per line, " +
		"most relevant first.",
	"question": "\n\nAnswer this from what this project's records decide. Don't edit any file. List the " +
		"paths under .openrecord/ of the records that answer it, one per line, most relevant first.",
}

// result is what one session did and answered.
type result struct {
	Query    query    `json:"query"`
	Paths    []string `json:"paths"`
	Found    bool     `json:"found"`
	Rank     int      `json:"rank"`
	Extra    int      `json:"extra"`
	Searches []string `json:"searches"`
	// Skills are the skills the session loaded, in order.
	Skills []string `json:"skills,omitempty"`
	// Commands counts each openrecord subcommand the session ran.
	Commands map[string]int `json:"commands,omitempty"`
	// StoreAccess is every call that touched .openrecord/ without going
	// through an openrecord command, as "<agent>: <tool> <path or command>".
	StoreAccess []string `json:"store_access,omitempty"`
	// Tools counts calls per tool; a subagent's are keyed "<its type>: <tool>".
	Tools map[string]int `json:"tools,omitempty"`
	// Denied is how many calls the session's permissions refused.
	Denied int `json:"denied,omitempty"`
	// TasksDone counts `openrecord run task done` in shell calls that
	// succeeded; a failed call counts none of the ones it ran.
	TasksDone int `json:"tasks_done,omitempty"`
	// Models is what each model the session used spent, subagents included.
	Models     map[string]modelUse `json:"models,omitempty"`
	Turns      int                 `json:"turns"`
	DurationMS int64               `json:"duration_ms"`
	CostUSD    float64             `json:"cost_usd"`
	Model      string              `json:"model"`
	InputTok   int                 `json:"input_tokens"`
	OutputTok  int                 `json:"output_tokens"`
	Error      string              `json:"error,omitempty"`
}

func runSessions(o options, queries []query) []result {
	results := make([]result, len(queries))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range o.concurrency {
		wg.Go(func() {
			for i := range jobs {
				results[i] = runSession(o.runner, o.project, framings[o.framing], queries[i])
			}
		})
	}
	for i := range queries {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return results
}

func runSession(runner, project, suffix string, q query) result {
	start := time.Now()
	cmd := exec.Command(runner, project) //nolint:gosec // G204: the runner the user named
	cmd.Stdin = strings.NewReader(q.Prompt + suffix)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	r := parseStream(stdout.Bytes())
	r.Query = q
	if r.DurationMS == 0 {
		r.DurationMS = time.Since(start).Milliseconds()
	}
	if err != nil && (r.Error == "" || r.Error == errNoResult) {
		r.Error = fmt.Sprintf("%v: %s", err, lastLine(stderr.String()))
	}
	grade(&r)
	return r
}

func lastLine(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	return lines[len(lines)-1]
}

// modelUse is one model's share of a session: its calls (distinct model
// responses in the stream) and, from the final result's modelUsage, its tokens
// and cost. InputTok includes the cache reads and writes.
type modelUse struct {
	Calls        int     `json:"calls"`
	InputTok     int     `json:"input_tokens"`
	CacheReadTok int     `json:"cache_read_tokens"`
	OutputTok    int     `json:"output_tokens"`
	CostUSD      float64 `json:"cost_usd"`
}

// streamEvent is the part of a Claude Code stream-json line sessionbench
// reads. A subagent's messages carry the id of the Agent call that started it
// in parent_tool_use_id; the main conversation's carry null.
type streamEvent struct {
	Type     string `json:"type"`
	Subtype  string `json:"subtype"`
	Model    string `json:"model"`
	ParentID string `json:"parent_tool_use_id"`
	Message  struct {
		ID      string    `json:"id"`
		Model   string    `json:"model"`
		Content []toolUse `json:"content"`
	} `json:"message"`
	Denials    []json.RawMessage `json:"permission_denials"`
	Result     string            `json:"result"`
	IsError    bool              `json:"is_error"`
	NumTurns   int               `json:"num_turns"`
	DurationMS int64             `json:"duration_ms"`
	CostUSD    float64           `json:"total_cost_usd"`
	Usage      struct {
		Input         int `json:"input_tokens"`
		CacheRead     int `json:"cache_read_input_tokens"`
		CacheCreation int `json:"cache_creation_input_tokens"`
		Output        int `json:"output_tokens"`
	} `json:"usage"`
	ModelUsage map[string]struct {
		Input         int     `json:"inputTokens"`
		CacheRead     int     `json:"cacheReadInputTokens"`
		CacheCreation int     `json:"cacheCreationInputTokens"`
		Output        int     `json:"outputTokens"`
		CostUSD       float64 `json:"costUSD"`
	} `json:"modelUsage"`
}

// toolUse is one content block of a message: a tool_use in an assistant
// message, or a tool_result in a user one; other blocks are ignored.
type toolUse struct {
	Type      string `json:"type"`
	ID        string `json:"id"`
	ToolUseID string `json:"tool_use_id"`
	IsError   bool   `json:"is_error"`
	Name      string `json:"name"`
	Input     struct {
		Command      string `json:"command"`
		FilePath     string `json:"file_path"`
		Path         string `json:"path"`
		Pattern      string `json:"pattern"`
		Skill        string `json:"skill"`
		SubagentType string `json:"subagent_type"`
	} `json:"input"`
}

// invocation matches the start of an openrecord command, and not a path such
// as .openrecord/, with the global --repo flag when it comes before the
// command.
const invocation = `(?:^|[\s;&|(/` + "`" + `])openrecord(?:\s+--repo(?:=|\s+)\S+)?\s+`

// openrecordCommand matches an openrecord invocation and its subcommand.
var openrecordCommand = regexp.MustCompile(invocation + `([a-z][a-z-]*)(?:\s+([a-z][a-z-]*))?`)

// commandGroups are the openrecord commands whose first argument is a
// subcommand: they are counted with it, as "run status" or "review mark".
// taskDone matches `openrecord run task done`, the command that finishes a
// run's task.
var taskDone = regexp.MustCompile(invocation + `run\s+task\s+done\b`)

var commandGroups = map[string]bool{
	"actor": true, "check": true, "compliance": true, "component": true, "embeddings": true, "hook": true,
	"jev": true, "level": true, "record": true, "review": true, "run": true,
}

const storeDir = ".openrecord"

// storeAccess is what a call touched under .openrecord/ by itself, or "" when
// it touched nothing there or went through an openrecord command.
func storeAccess(c toolUse) string {
	switch c.Name {
	case "Bash":
		without := openrecordCommand.ReplaceAllString(c.Input.Command, "")
		if strings.Contains(without, storeDir) {
			return c.Input.Command
		}
	case "Read", "Grep", "Glob":
		for _, v := range []string{c.Input.FilePath, c.Input.Path, c.Input.Pattern} {
			if strings.Contains(v, storeDir) {
				return v
			}
		}
	}
	return ""
}

const errNoResult = "no result in the session's stream"

var recordPath = regexp.MustCompile(`(?:decisions|specs)/[A-Za-z0-9_.\-/]+?\.md`)

// parseStream reads a session's stream-json: the model, every tool call the
// main agent and its subagents made, and the final answer with its record
// paths in order.
func parseStream(stream []byte) result {
	r := result{Commands: map[string]int{}, Tools: map[string]int{}, Models: map[string]modelUse{}}
	agents := map[string]string{}   // Agent call id -> the subagent type it started
	pendingDone := map[string]int{} // shell call id -> the run task done it ran
	responses := map[string]bool{}  // model response ids already counted
	sawResult := false
	scanner := bufio.NewScanner(bytes.NewReader(stream))
	scanner.Buffer(make([]byte, 1<<20), 64<<20)
	for scanner.Scan() {
		var e streamEvent
		if json.Unmarshal(scanner.Bytes(), &e) != nil {
			continue
		}
		switch e.Type {
		case "system":
			if e.Subtype == "init" && e.Model != "" {
				r.Model = e.Model
			}
		case "assistant":
			if id, m := e.Message.ID, e.Message.Model; id != "" && m != "" && !responses[id] {
				responses[id] = true
				u := r.Models[m]
				u.Calls++
				r.Models[m] = u
			}
			for _, c := range e.Message.Content {
				if c.Type == "tool_use" {
					r.record(c, agentLabel(agents, e.ParentID))
					if c.Input.SubagentType != "" {
						agents[c.ID] = c.Input.SubagentType
					}
					if n := len(taskDone.FindAllString(c.Input.Command, -1)); c.Name == "Bash" && n > 0 {
						pendingDone[c.ID] = n
					}
				}
			}
		case "user":
			for _, c := range e.Message.Content {
				if c.Type == "tool_result" && !c.IsError {
					r.TasksDone += pendingDone[c.ToolUseID]
				}
				delete(pendingDone, c.ToolUseID)
			}
		case "result":
			sawResult = true
			r.Turns, r.DurationMS, r.CostUSD = e.NumTurns, e.DurationMS, e.CostUSD
			r.InputTok = e.Usage.Input + e.Usage.CacheRead + e.Usage.CacheCreation
			r.OutputTok = e.Usage.Output
			r.Paths = paths(e.Result)
			r.Denied = len(e.Denials)
			for m, u := range e.ModelUsage {
				use := r.Models[m]
				use.InputTok = u.Input + u.CacheRead + u.CacheCreation
				use.CacheReadTok, use.OutputTok, use.CostUSD = u.CacheRead, u.Output, u.CostUSD
				r.Models[m] = use
			}
			if e.IsError {
				r.Error = "session ended in error: " + lastLine(e.Result)
			}
		}
	}
	if !sawResult && r.Error == "" {
		r.Error = errNoResult
	}
	return r
}

// agentLabel names who made a call: "" for the main agent, the subagent's
// type (or "subagent" when its start was not seen) otherwise.
func agentLabel(agents map[string]string, parent string) string {
	if parent == "" {
		return ""
	}
	if t, ok := agents[parent]; ok {
		return t
	}
	return "subagent"
}

// record adds one tool call to the session's counts.
func (r *result) record(c toolUse, agent string) {
	prefix := ""
	if agent != "" {
		prefix = agent + ": "
	}
	r.Tools[prefix+c.Name]++
	if c.Name == "Skill" && c.Input.Skill != "" {
		r.Skills = append(r.Skills, c.Input.Skill)
	}
	if c.Name == "Bash" {
		searched := false
		for _, m := range openrecordCommand.FindAllStringSubmatch(c.Input.Command, -1) {
			name := m[1]
			if commandGroups[name] && m[2] != "" {
				name += " " + m[2]
			}
			r.Commands[name]++
			searched = searched || m[1] == "search"
		}
		if searched {
			r.Searches = append(r.Searches, c.Input.Command)
		}
	}
	if what := storeAccess(c); what != "" {
		r.StoreAccess = append(r.StoreAccess, prefix+c.Name+" "+what)
	}
}

// paths lists the distinct record paths of an answer, in order.
func paths(answer string) []string {
	var found []string
	seen := map[string]bool{}
	for _, p := range recordPath.FindAllString(answer, -1) {
		if !seen[p] {
			seen[p] = true
			found = append(found, p)
		}
	}
	return found
}

// grade sets whether the answer named the target, at which rank (1-based, 0
// when absent), and how many named paths are neither the target nor in also.
func grade(r *result) {
	accepted := map[string]bool{r.Query.Target: true}
	for _, a := range r.Query.Also {
		accepted[a] = true
	}
	r.Found, r.Rank, r.Extra = false, 0, 0
	for i, p := range r.Paths {
		if p == r.Query.Target && !r.Found {
			r.Found, r.Rank = true, i+1
		}
		if !accepted[p] {
			r.Extra++
		}
	}
}
