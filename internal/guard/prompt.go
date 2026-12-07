package guard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/runs"
	"github.com/franwerner/open-record/internal/store"
)

// userPromptInput is the part of Claude Code's UserPromptSubmit stdin this
// hook reads.
type userPromptInput struct {
	SessionID string `json:"session_id"`
	PromptID  string `json:"prompt_id"`
	Prompt    string `json:"prompt"`
}

// promptRecordPath finds what may be a record path in a message: decisions/…
// or specs/… at the start of a word, after an @, a quote or a backtick, or
// right after .openrecord/ (an absolute path).
var promptRecordPath = regexp.MustCompile("(^|[\\s@`\"'(\\[]|\\.openrecord/)((?:decisions|specs)/[A-Za-z0-9_.\\-/]+)")

// taskNotification starts a prompt that is a background task's result: the
// agent's own text, delivered as a prompt, never something the person wrote.
const taskNotification = "<task-notification>"

// Prompt is the UserPromptSubmit hook (task 27): every record the person
// names by its path in a message — with or without @, the .openrecord/
// prefix or .md — is granted to the session, when it exists. A task
// notification grants nothing. It never blocks the message.
func Prompt(d Deps, h Hook, raw []byte) error {
	var input userPromptInput
	if err := json.Unmarshal(raw, &input); err != nil {
		return finding.Errorf(finding.CodeUsage, "run guard prompt: stdin is not the UserPromptSubmit JSON Claude Code sends: %v", err)
	}
	if strings.HasPrefix(strings.TrimSpace(input.Prompt), taskNotification) {
		return nil
	}
	session := runs.SessionIDFrom(input.SessionID, h.SessionEnv)
	if !store.ValidID(session) {
		return nil
	}
	main := runs.MainCheckout(d.Runs.Git, hookRepo(h))
	records := namedRecords(main, input.Prompt)
	if len(records) == 0 {
		return nil
	}
	id := input.PromptID
	if !store.ValidID(id) {
		id = store.StampID(d.Runs.Clock.Now())
	}
	return store.AddGrant(main, session, store.Grant{ID: id, Source: "prompt", Records: records})
}

// namedRecords is every existing record whose path text names, sorted.
func namedRecords(main, text string) []string {
	found := map[string]bool{}
	for _, match := range promptRecordPath.FindAllStringSubmatch(text, -1) {
		record := strings.TrimRight(match[2], ".,;:!?/")
		if !strings.HasSuffix(record, ".md") {
			record += ".md"
		}
		if filepath.Base(record) == store.IndexFile || strings.Contains(record, "..") {
			continue
		}
		info, err := os.Stat(filepath.Join(main, store.Root, filepath.FromSlash(record)))
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		found[record] = true
	}
	records := make([]string, 0, len(found))
	for record := range found {
		records = append(records, record)
	}
	sort.Strings(records)
	return records
}
