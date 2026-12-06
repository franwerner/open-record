package main

import (
	"encoding/json"
	"strings"

	"github.com/franwerner/open-record/internal/search"
)

// modes are the four ways a served record can be shown to the reviewer.
var modes = []struct {
	Name  string
	About string
}{
	{"full", "the whole record body"},
	{"line", "the one-line hint search returns today (`semantic.text`, `literal.text`), or nothing"},
	{"chunk", "the record's chunk closest to the query by cosine, whole; no LLM"},
	{"llm", "the passage DeepSeek names by line range, quoted verbatim from the body, or nothing"},
}

// served is one record search served for a query, with what each mode shows
// of it beyond its path, title and description.
type served struct {
	Record  record
	Hit     search.Record
	Chunk   string
	Excerpt string
}

// content is what a mode shows of a served record below its header.
func (s served) content(mode string) string {
	switch mode {
	case "full":
		return "Body:\n" + strings.TrimSpace(s.Record.Body)
	case "line":
		var hints []string
		if s.Hit.Semantic != nil && s.Hit.Semantic.Text != "" {
			hints = append(hints, "Line "+itoa(s.Hit.Semantic.Line)+": "+s.Hit.Semantic.Text)
		}
		if s.Hit.Literal != nil && s.Hit.Literal.Text != "" {
			hints = append(hints, "Line "+itoa(s.Hit.Literal.Line)+": "+s.Hit.Literal.Text)
		}
		return strings.Join(hints, "\n")
	case "chunk":
		return excerptBlock(s.Chunk)
	case "llm":
		return excerptBlock(s.Excerpt)
	}
	return ""
}

func excerptBlock(text string) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	return "Excerpt:\n" + strings.TrimSpace(text)
}

// reviewMessages asks the reviewer, acting as the agent that ran the search,
// which served records govern or contradict the task.
func reviewMessages(task, mode string, records []served) []message {
	var b strings.Builder
	b.WriteString("Task:\n" + task + "\n\nServed records:\n")
	for _, s := range records {
		b.WriteString("\n### " + s.Record.Path + "\nTitle: " + s.Record.Title + "\nDescription: " + s.Record.Description + "\n")
		if content := s.content(mode); content != "" {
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
