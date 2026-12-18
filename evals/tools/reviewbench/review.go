package main

import (
	"encoding/json"
	"strings"

	"github.com/franwerner/open-record/internal/search"
)

// view is the one way a served record is shown to the reviewer: its chunk
// closest to the query by cosine, whole, as the product serves it. It names
// the summary's keys in a recorded run, as the four views earlier runs
// compared did.
const view = "chunk"

// served is one record search served for a query, with its chunk closest to
// the query.
type served struct {
	Record record
	Chunk  string
}

// content is what the reviewer sees of a served record below its header.
func (s served) content() string {
	if strings.TrimSpace(s.Chunk) == "" {
		return ""
	}
	return "Excerpt:\n" + strings.TrimSpace(s.Chunk)
}

// bestChunks is each record's chunk closest to the query by cosine, keyed by
// path, through the product's own ranking (search.RankRecords), so the view
// shows what the meaning pass found best. vectors[i] embeds chunks[i].
func bestChunks(chunks []search.Chunk, vectors [][]float32, query []float32) (map[string]string, error) {
	ranked, err := search.RankRecords(chunks, vectors, [][]float32{query}, len(chunks))
	if err != nil {
		return nil, err
	}
	best := make(map[string]string, len(ranked))
	for _, r := range ranked {
		best[r.Path] = r.Text
	}
	return best, nil
}

// reviewMessages asks the reviewer, acting as the agent that ran the search,
// which served records govern or contradict the task.
func reviewMessages(task string, records []served) []message {
	var b strings.Builder
	b.WriteString("Task:\n" + task + "\n\nServed records:\n")
	for _, s := range records {
		b.WriteString("\n### " + s.Record.Path + "\nTitle: " + s.Record.Title + "\nDescription: " + s.Record.Description + "\n")
		if content := s.content(); content != "" {
			b.WriteString(content + "\n")
		}
	}
	b.WriteString("\nWhich of these records govern the task or contradict it? Answer {\"paths\": [...]} " +
		"with their paths exactly as written above, or {\"paths\": []} when none does.")
	return []message{
		{Role: "system", Content: "You are a coding agent about to start a task in a project that keeps its " +
			"decisions and specs as records. A search of those records served the ones below. Before you " +
			"change anything you must name the records that govern the task — the ones it must follow — or " +
			"that it would contradict. Leave out records that are merely about the same area. You answer with " +
			"JSON only, no prose."},
		{Role: "user", Content: b.String()},
	}
}

// jsonObject is the first `{` to the last `}` of a model's answer, which
// survives a fenced code block and a sentence around it.
func jsonObject(answer string) (string, bool) {
	start := strings.IndexByte(answer, '{')
	end := strings.LastIndexByte(answer, '}')
	if start < 0 || end < start {
		return "", false
	}
	return answer[start : end+1], true
}

// parseReview reads the reviewer's {"paths": [...]}, from a fenced block or
// prose too: the paths trimmed, blanks and repeats dropped. An answer with no
// JSON object or no paths key is unusable.
func parseReview(answer string) ([]string, bool) {
	object, ok := jsonObject(answer)
	if !ok {
		return nil, false
	}
	var parsed struct {
		Paths *[]string `json:"paths"`
	}
	if err := json.Unmarshal([]byte(object), &parsed); err != nil || parsed.Paths == nil {
		return nil, false
	}
	paths := []string{}
	seen := map[string]bool{}
	for _, path := range *parsed.Paths {
		path = strings.TrimSpace(path)
		if path == "" || seen[path] {
			continue
		}
		seen[path] = true
		paths = append(paths, path)
	}
	return paths, true
}

// judge scores the paths a reviewer returned: whether the target is among
// them, and how many are neither the target nor a record the query accepts.
func judge(paths []string, target string, also []string) reviewResult {
	accepted := map[string]bool{target: true}
	for _, path := range also {
		accepted[path] = true
	}
	r := reviewResult{Paths: paths, Returned: len(paths)}
	for _, path := range paths {
		if path == target {
			r.Found = true
		}
		if !accepted[path] {
			r.Extra++
		}
	}
	return r
}
