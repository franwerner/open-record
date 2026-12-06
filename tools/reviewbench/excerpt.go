package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/franwerner/open-record/internal/search"
)

// bodyLines splits a body into its lines, numbered from 1 by position; a
// trailing newline does not make an empty last line.
func bodyLines(body string) []string {
	body = strings.TrimSuffix(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	if body == "" {
		return nil
	}
	return strings.Split(body, "\n")
}

// numberLines is the body as DeepSeek sees it: every line prefixed with its
// number, so it can answer with a range instead of rewriting the text.
func numberLines(body string) string {
	lines := bodyLines(body)
	numbered := make([]string, len(lines))
	for index, line := range lines {
		numbered[index] = fmt.Sprintf("%d: %s", index+1, line)
	}
	return strings.Join(numbered, "\n")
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

// parseExcerpt turns DeepSeek's answer into the lines of the body it names,
// taken verbatim, so an excerpt is always a real quote. {"start_line": 0} is
// a usable answer meaning nothing is relevant: no excerpt. A range past the
// body is clamped to it, a missing or earlier end_line is the start line
// alone. An answer with no JSON object, no start_line or a negative one is
// unusable.
func parseExcerpt(answer, body string) (string, bool) {
	object, ok := jsonObject(answer)
	if !ok {
		return "", false
	}
	var parsed struct {
		Start *int `json:"start_line"`
		End   *int `json:"end_line"`
	}
	if err := json.Unmarshal([]byte(object), &parsed); err != nil || parsed.Start == nil || *parsed.Start < 0 {
		return "", false
	}
	if *parsed.Start == 0 {
		return "", true
	}
	lines := bodyLines(body)
	if len(lines) == 0 {
		return "", true
	}
	start := min(*parsed.Start, len(lines))
	end := start
	if parsed.End != nil {
		end = min(max(*parsed.End, start), len(lines))
	}
	return strings.Join(lines[start-1:end], "\n"), true
}

// bestChunks is each record's chunk closest to the query by cosine, keyed by
// path, through the product's own ranking (search.RankRecords), so the chunk
// mode shows what the meaning pass found best. vectors[i] embeds chunks[i].
func bestChunks(chunks []search.Chunk, vectors [][]float32, query []float32) (map[string]string, error) {
	ranked, err := search.RankRecords(chunks, vectors, query, len(chunks))
	if err != nil {
		return nil, err
	}
	best := make(map[string]string, len(ranked))
	for _, r := range ranked {
		best[r.Path] = r.Text
	}
	return best, nil
}

// excerptMessages asks DeepSeek for the one passage of a record that matters
// most to the task, as a line range of the numbered body.
func excerptMessages(task string, r record) []message {
	return []message{
		{Role: "system", Content: "You pick the passage of a project record that matters most to a task. " +
			"You answer with JSON only, no prose."},
		{Role: "user", Content: "Task:\n" + task + "\n\nRecord " + r.Path + " — " + r.Title +
			"\n\nIts body, every line prefixed with its number:\n\n" + numberLines(r.Body) +
			"\n\nAnswer with the line range of the single contiguous passage most relevant to the task, " +
			"the fewest lines that carry what matters to it, as {\"start_line\": n, \"end_line\": m}. " +
			"If nothing in the record is relevant to the task, answer {\"start_line\": 0}."},
	}
}
