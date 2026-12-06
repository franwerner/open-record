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
	Query      query    `json:"query"`
	Paths      []string `json:"paths"`
	Found      bool     `json:"found"`
	Rank       int      `json:"rank"`
	Extra      int      `json:"extra"`
	Searches   []string `json:"searches"`
	Turns      int      `json:"turns"`
	DurationMS int64    `json:"duration_ms"`
	CostUSD    float64  `json:"cost_usd"`
	Model      string   `json:"model"`
	InputTok   int      `json:"input_tokens"`
	OutputTok  int      `json:"output_tokens"`
	Error      string   `json:"error,omitempty"`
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

// streamEvent is the part of a Claude Code stream-json line sessionbench reads.
type streamEvent struct {
	Type    string `json:"type"`
	Subtype string `json:"subtype"`
	Model   string `json:"model"`
	Message struct {
		Content []struct {
			Type  string `json:"type"`
			Name  string `json:"name"`
			Input struct {
				Command string `json:"command"`
			} `json:"input"`
		} `json:"content"`
	} `json:"message"`
	Result     string  `json:"result"`
	IsError    bool    `json:"is_error"`
	NumTurns   int     `json:"num_turns"`
	DurationMS int64   `json:"duration_ms"`
	CostUSD    float64 `json:"total_cost_usd"`
	Usage      struct {
		Input         int `json:"input_tokens"`
		CacheRead     int `json:"cache_read_input_tokens"`
		CacheCreation int `json:"cache_creation_input_tokens"`
		Output        int `json:"output_tokens"`
	} `json:"usage"`
}

const errNoResult = "no result in the session's stream"

var recordPath = regexp.MustCompile(`(?:decisions|specs)/[A-Za-z0-9_.\-/]+?\.md`)

// parseStream reads a session's stream-json: the model, every `openrecord
// search` the agent ran, and the final answer with its record paths in order.
func parseStream(stream []byte) result {
	var r result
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
			for _, c := range e.Message.Content {
				if c.Type == "tool_use" && c.Name == "Bash" && strings.Contains(c.Input.Command, "openrecord search") {
					r.Searches = append(r.Searches, c.Input.Command)
				}
			}
		case "result":
			sawResult = true
			r.Turns, r.DurationMS, r.CostUSD = e.NumTurns, e.DurationMS, e.CostUSD
			r.InputTok = e.Usage.Input + e.Usage.CacheRead + e.Usage.CacheCreation
			r.OutputTok = e.Usage.Output
			r.Paths = paths(e.Result)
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
