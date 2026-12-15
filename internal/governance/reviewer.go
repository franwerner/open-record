package governance

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
)

// The groups the reviewer puts a record in. A record in either one is handed
// over: on labelled tasks, one in ten records that govern was called related
// (docs/rationale/a-reviewer-session-in-impact.md).
const (
	GroupGoverns = "governs"
	GroupRelated = "related"
	groupNone    = "no"
)

// The instructions below are the ones measured on the labelled tasks of the
// fixtures; a change to them is a change to measure.
const (
	// reviewerSystem opens the session.
	reviewerSystem = "You review the rules of a software project for one code change, in three steps. Do exactly the step " +
		"asked, and answer only with the JSON it asks for."

	stepDiscard = "STEP 1. You filter the rules of a software project for one code change. You get the change and a " +
		"numbered list of rules, each with its path, title and one-line description. Discard only the rules that " +
		"are clearly unrelated to this change: rules about a part of the product this change cannot affect. Keep " +
		"every rule the change could have to follow or could break. When unsure, keep the rule. " +
		`Answer with JSON only: {"discard": [the numbers of the rules to discard]}.`

	groupsRule = "Put each rule in one group. 'governs': the code of this change must comply with it, and you can name " +
		"something specific you would write differently, or must not write, because of this rule. 'related': it helps " +
		"to understand the area or describes something nearby, but nothing in this change's code is decided by it. " +
		"'no': neither. Rules about how all code is written, tested or structured govern every change that writes such " +
		"code. For each rule write first what it changes in the code, then the group. " +
		`Answer with JSON only: {"rules": [{"n": the number, "code": "at most 15 words: what you would write ` +
		`differently because of it, or none", "group": "governs|related|no"}]}.`

	stepTitles = "STEP 2. You review which rules of a software project govern one code change. You get the change and a " +
		"numbered list of rules, each with its path, title and one-line description. Give every rule a verdict, in " +
		"order, skipping none. " + groupsRule + "\n\nThe rules left, renumbered:\n"

	stepFull = "STEP 3. You take a second look at the rules that may govern one code change, now with the full text of " +
		"each. A title can promise more than the rule says: decide from what the text actually requires. Give every " +
		"rule a verdict, in order, skipping none. " + groupsRule + "\n\nThe rules left, renumbered, in full:\n"
)

// ReviewedChange is what the reviewer is told about the task: the --context,
// the --question values and the files. Nothing about openrecord.
type ReviewedChange struct {
	Context   string
	Questions []string
	Files     []string
}

// scopeRecord is one record of the files' scope, as the reviewer reads it.
type scopeRecord struct {
	Path, Title, Description, Body string
}

// ReviewedRecord is a record the reviewer handed over: which group it put it
// in and, in one line, what it changes in the code.
type ReviewedRecord struct {
	Path        string `json:"path"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Group       string `json:"group"`
	Note        string `json:"note"`
}

// reviewRecords opens one reviewer session and asks it three things in turn:
// which records are clearly unrelated to the change, which of the rest
// matter from their title and description, and which still do once read in
// full. It returns those, and the paths of every other record, both in the
// order given. An answer that is not what a step asks for is asked for once
// more; a reviewer that cannot answer is reviewer-unavailable, and nothing is
// handed over.
func reviewRecords(reviewer Reviewer, change ReviewedChange, scope []scopeRecord) (kept []ReviewedRecord, dropped []string, err error) {
	fail := func(err error) ([]ReviewedRecord, []string, error) {
		return nil, nil, finding.Errorf(finding.CodeReviewerUnavailable, "reviewer %s: %v", reviewer.Model(), err)
	}
	session, err := reviewer.Open(reviewerSystem)
	if err != nil {
		return fail(err)
	}
	defer session.Close()

	drop := map[string]bool{}
	var discard map[int]bool
	err = ask(session, stepDiscard+"\n\n"+changeText(change)+"\nRules:\n"+titleLines(scope), func(answer string) (err error) {
		discard, err = parseDiscard(answer, len(scope))
		return err
	})
	if err != nil {
		return fail(err)
	}
	left := make([]scopeRecord, 0, len(scope))
	for index, record := range scope {
		if discard[index+1] {
			drop[record.Path] = true
		} else {
			left = append(left, record)
		}
	}

	var verdicts []verdict
	for _, step := range []struct {
		instructions string
		render       func([]scopeRecord) string
	}{{stepTitles, titleLines}, {stepFull, fullTexts}} {
		if len(left) == 0 {
			break
		}
		err = ask(session, step.instructions+step.render(left), func(answer string) (err error) {
			verdicts, err = parseVerdicts(answer, len(left))
			return err
		})
		if err != nil {
			return fail(err)
		}
		next := make([]scopeRecord, 0, len(left))
		kept = kept[:0]
		for index, record := range left {
			given := verdicts[index]
			if given.group == groupNone {
				drop[record.Path] = true
				continue
			}
			next = append(next, record)
			kept = append(kept, ReviewedRecord{
				Path: record.Path, Title: record.Title, Description: record.Description, Group: given.group, Note: given.note,
			})
		}
		left = next
	}

	for _, record := range scope {
		if drop[record.Path] {
			dropped = append(dropped, record.Path)
		}
	}
	return kept, dropped, nil
}

// ask sends prompt and reads the answer with parse, asking once more, with
// what was wrong, when parse refuses it.
func ask(session ReviewSession, prompt string, parse func(string) error) error {
	answer, err := session.Ask(prompt)
	if err != nil {
		return err
	}
	invalid := parse(answer)
	if invalid == nil {
		return nil
	}
	answer, err = session.Ask(fmt.Sprintf("That answer cannot be used: %v. Do the same step again and answer only with the JSON it asks for.", invalid))
	if err != nil {
		return err
	}
	return parse(answer)
}

func changeText(change ReviewedChange) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Change: %s\nFiles: %s\n", change.Context, strings.Join(change.Files, ", "))
	if len(change.Questions) > 0 {
		b.WriteString("What the change touches:\n")
		for _, question := range change.Questions {
			fmt.Fprintf(&b, "- %s\n", question)
		}
	}
	return b.String()
}

func titleLines(records []scopeRecord) string {
	var b strings.Builder
	for index, record := range records {
		fmt.Fprintf(&b, "%d. %s | %s | %s\n", index+1, record.Path, record.Title, record.Description)
	}
	return b.String()
}

func fullTexts(records []scopeRecord) string {
	var b strings.Builder
	for index, record := range records {
		fmt.Fprintf(&b, "\n===== %d. %s\n%s\n\n%s\n", index+1, record.Title, record.Description, strings.TrimSpace(record.Body))
	}
	return b.String()
}

// decodeObject reads the first "{" to the last "}" of answer into target, so
// text around the object is ignored.
func decodeObject(answer string, target any) error {
	start, end := strings.Index(answer, "{"), strings.LastIndex(answer, "}")
	if start < 0 || end < start {
		return fmt.Errorf("it holds no JSON object: %.80q", answer)
	}
	if err := json.Unmarshal([]byte(answer[start:end+1]), target); err != nil {
		return fmt.Errorf("it is not the JSON asked for: %w", err)
	}
	return nil
}

func parseDiscard(answer string, size int) (map[int]bool, error) {
	var decoded struct {
		Discard *[]int `json:"discard"`
	}
	if err := decodeObject(answer, &decoded); err != nil {
		return nil, err
	}
	if decoded.Discard == nil {
		return nil, fmt.Errorf("it has no discard list: %.80q", answer)
	}
	drop := make(map[int]bool, len(*decoded.Discard))
	for _, number := range *decoded.Discard {
		if number < 1 || number > size {
			return nil, fmt.Errorf("it discards rule %d of %d", number, size)
		}
		drop[number] = true
	}
	return drop, nil
}

type verdict struct{ group, note string }

// parseVerdicts reads one verdict for each of the size rules: every number
// exactly once, with a known group and a note, folded to one line.
func parseVerdicts(answer string, size int) ([]verdict, error) {
	var decoded struct {
		Rules []struct {
			N     int    `json:"n"`
			Code  string `json:"code"`
			Group string `json:"group"`
		} `json:"rules"`
	}
	if err := decodeObject(answer, &decoded); err != nil {
		return nil, err
	}
	out := make([]verdict, size)
	for _, rule := range decoded.Rules {
		note := strings.Join(strings.Fields(rule.Code), " ")
		switch {
		case rule.N < 1 || rule.N > size:
			return nil, fmt.Errorf("it judges rule %d of %d", rule.N, size)
		case out[rule.N-1].group != "":
			return nil, fmt.Errorf("it judges rule %d twice", rule.N)
		case rule.Group != GroupGoverns && rule.Group != GroupRelated && rule.Group != groupNone:
			return nil, fmt.Errorf("rule %d has the unknown group %q", rule.N, rule.Group)
		case note == "":
			return nil, fmt.Errorf("rule %d says nothing about the code", rule.N)
		}
		out[rule.N-1] = verdict{group: rule.Group, note: note}
	}
	for index, given := range out {
		if given.group == "" {
			return nil, fmt.Errorf("it skips rule %d of %d", index+1, size)
		}
	}
	return out, nil
}
