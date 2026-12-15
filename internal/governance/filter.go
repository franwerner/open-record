package governance

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/franwerner/open-record/internal/finding"
)

// FilterBatch is the most records one call to the filter model reads; a
// larger scope is sent in several calls.
const FilterBatch = 300

// filterParallel caps how many batches are asked at once.
const filterParallel = 4

// filterSystem is what the filter model is told. It names only the records
// clearly unrelated to the change and keeps every other one: a model asked to
// select what governs a change loses rules that discarding does not
// (tools/impactbench, 2026-12-15).
const filterSystem = "You filter the rules of a software project for one code change. You get the change and a " +
	"numbered list of rules, each with its path, title and one-line description. Discard only the rules that " +
	"are clearly unrelated to this change: rules about a part of the product this change cannot affect. Keep " +
	"every rule the change could have to follow or could break. When unsure, keep the rule. " +
	`Answer with JSON only: {"discard": [the numbers of the rules to discard]}.`

// FilterTask is the change the filter model judges records against: the
// --context, the --question values and the files.
type FilterTask struct {
	Context   string
	Questions []string
	Files     []string
}

// FilterRecord is what the filter model and the worker see of one record.
type FilterRecord struct {
	Path        string `json:"path"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

// filterRecords asks the filter model which records are clearly unrelated to
// the task, at most FilterBatch records per call, and returns the rest as
// kept and those as discarded, both in the order given. A record the model
// does not name is kept. An answer that does not parse, or names a number
// outside its batch, is asked once more; a model that cannot answer is
// filter-unavailable: nothing is served unfiltered.
func filterRecords(filter Filter, task FilterTask, records []FilterRecord) (kept, discarded []FilterRecord, err error) {
	var batches [][]FilterRecord
	for start := 0; start < len(records); start += FilterBatch {
		batches = append(batches, records[start:min(start+FilterBatch, len(records))])
	}
	drops := make([]map[int]bool, len(batches))
	errs := make([]error, len(batches))
	slots := make(chan struct{}, filterParallel)
	var wait sync.WaitGroup
	for index, batch := range batches {
		wait.Add(1)
		slots <- struct{}{}
		go func() {
			defer wait.Done()
			defer func() { <-slots }()
			drops[index], errs[index] = filterBatch(filter, task, batch)
		}()
	}
	wait.Wait()
	for index, batch := range batches {
		if errs[index] != nil {
			return nil, nil, errs[index]
		}
		for number, record := range batch {
			if drops[index][number+1] {
				discarded = append(discarded, record)
			} else {
				kept = append(kept, record)
			}
		}
	}
	return kept, discarded, nil
}

// filterBatch asks about one batch, numbered from 1, and returns the numbers
// the model discards.
func filterBatch(filter Filter, task FilterTask, batch []FilterRecord) (map[int]bool, error) {
	user := filterPrompt(task, batch)
	var last error
	for range 2 {
		answer, err := filter.Complete(filterSystem, user)
		if err != nil {
			return nil, finding.Errorf(finding.CodeFilterUnavailable, "filter model %s: %v", filter.Model(), err)
		}
		drop, err := parseDiscard(answer, len(batch))
		if err == nil {
			return drop, nil
		}
		last = err
	}
	return nil, finding.Errorf(finding.CodeFilterUnavailable, "filter model %s: %v", filter.Model(), last)
}

// filterPrompt is the change, then every record of the batch on one numbered
// line: path, title and description.
func filterPrompt(task FilterTask, batch []FilterRecord) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Change: %s\n", task.Context)
	if len(task.Files) > 0 {
		fmt.Fprintf(&b, "Files: %s\n", strings.Join(task.Files, ", "))
	}
	if len(task.Questions) > 0 {
		b.WriteString("What the change touches:\n")
		for _, question := range task.Questions {
			fmt.Fprintf(&b, "- %s\n", question)
		}
	}
	b.WriteString("\nRules:\n")
	for number, record := range batch {
		fmt.Fprintf(&b, "%d. %s | %s | %s\n", number+1, record.Path, record.Title, record.Description)
	}
	return b.String()
}

// parseDiscard reads {"discard": [numbers]} from the answer, taking the first
// "{" to the last "}" so text around the object is ignored. Every number must
// be one of the batch's.
func parseDiscard(answer string, size int) (map[int]bool, error) {
	start, end := strings.Index(answer, "{"), strings.LastIndex(answer, "}")
	if start < 0 || end < start {
		return nil, fmt.Errorf("answer holds no JSON object: %.80q", answer)
	}
	var decoded struct {
		Discard *[]int `json:"discard"`
	}
	if err := json.Unmarshal([]byte(answer[start:end+1]), &decoded); err != nil {
		return nil, fmt.Errorf("answer is not the JSON asked for: %w", err)
	}
	if decoded.Discard == nil {
		return nil, fmt.Errorf("answer has no discard list: %.80q", answer)
	}
	drop := make(map[int]bool, len(*decoded.Discard))
	for _, number := range *decoded.Discard {
		if number < 1 || number > size {
			return nil, fmt.Errorf("answer discards rule %d of %d", number, size)
		}
		drop[number] = true
	}
	return drop, nil
}
