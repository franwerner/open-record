package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	openrecord "github.com/franwerner/open-record"
	"github.com/franwerner/open-record/internal/catalogue"
	"github.com/franwerner/open-record/internal/search"
	"github.com/franwerner/open-record/internal/setup"
)

// The two ways the bench writes a task's search inputs (-ask).
const (
	// askGuide has a model write them following the shipped guide
	// (deploy/_shared/search.md) and the concerns catalogue, as an agent
	// would: what the bench then measures is the guide (task 28, S13).
	askGuide = "guide"
	// askTask is the first runs' way: the task text as --context and the
	// one --question, with literal terms derived from it.
	askTask = "task"
)

const defaultAskModel = "anthropic/claude-haiku-5.5"

// params are one task's search inputs: the --context line, the --question
// values and the --literal terms. The ranked impact and the global search of
// a task both run with the same params.
type params struct {
	Context   string   `json:"context"`
	Questions []string `json:"questions"`
	Literal   []string `json:"literal"`
}

// taskParams are the params of -ask task: the task text as both the context
// and the one question, and the literal terms derived from it.
func taskParams(t task) params {
	return params{Context: t.Task, Questions: []string{t.Task}, Literal: literalTerms(t.Task)}
}

// validate checks params as the product would take them: one non-blank
// context line, 1 to search.MaxQuestions non-blank questions, and at most
// search.MaxLiteralTerms non-blank literal terms.
func (p params) validate() error {
	switch {
	case strings.TrimSpace(p.Context) == "":
		return errors.New("context is blank")
	case strings.ContainsAny(p.Context, "\r\n"):
		return errors.New("context is more than one line")
	case len(p.Questions) == 0 || len(p.Questions) > search.MaxQuestions:
		return fmt.Errorf("%d questions, want 1 to %d", len(p.Questions), search.MaxQuestions)
	case len(p.Literal) > search.MaxLiteralTerms:
		return fmt.Errorf("%d literal terms, want at most %d", len(p.Literal), search.MaxLiteralTerms)
	}
	for _, question := range p.Questions {
		if strings.TrimSpace(question) == "" {
			return errors.New("a question is blank")
		}
	}
	for _, term := range p.Literal {
		if strings.TrimSpace(term) == "" {
			return errors.New("a literal term is blank")
		}
	}
	return nil
}

// askCost is what writing one task's params cost: the chat requests (two
// when the first answer was invalid), their usage and wall time.
type askCost struct {
	Requests int     `json:"requests"`
	Usage    usage   `json:"usage"`
	MS       float64 `json:"ms"`
}

// askFailure is a task the model gave no valid params for: it is not
// measured, and the report and the record name it.
type askFailure struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

// askInfo is how a run's params were written: the mode, the model that wrote
// them, whether they were reused from -params-in (with that file's sha256),
// how many questions and literal terms a measured task had on average, and
// the tasks that got none.
type askInfo struct {
	Mode             string       `json:"mode"`
	Model            string       `json:"model,omitempty"`
	Reused           bool         `json:"reused"`
	ParamsSHA256     string       `json:"params_sha256,omitempty"`
	QuestionsPerTask float64      `json:"questions_per_task"`
	LiteralPerTask   float64      `json:"literal_per_task"`
	Failed           []askFailure `json:"failed"`
}

// label names the params on one line: the mode, and for a model's the model
// and whether they were reused.
func (a askInfo) label() string {
	if a.Mode != askGuide {
		return "ask " + a.Mode
	}
	if a.Reused {
		return fmt.Sprintf("ask guide (%s, reused params %s)", a.Model, shortHash(a.ParamsSHA256))
	}
	return fmt.Sprintf("ask guide (%s)", a.Model)
}

func shortHash(sum string) string { return sum[:min(12, len(sum))] }

// asker writes a task's params with a model following the guide. Its prompt
// holds only the guide, the concerns catalogue and the task's text and files:
// never its labels (governs, also), its situation or any record.
type asker struct {
	chat   chatClient
	model  string
	system string
}

func newAsker(chat chatClient, model string) (*asker, error) {
	system, err := askerSystemPrompt()
	if err != nil {
		return nil, err
	}
	return &asker{chat: chat, model: model, system: system}, nil
}

// askerSystemPrompt is what every task's request starts with: what to
// answer and how, the guide as deploy installs it, and the concerns
// catalogue with each concern's topics, since the model cannot run
// `openrecord concerns`.
func askerSystemPrompt() (string, error) {
	guide, err := openrecord.Bundle.ReadFile(setup.SharedDir + "/search.md")
	if err != nil {
		return "", fmt.Errorf("reading the guide: %w", err)
	}
	var b strings.Builder
	b.WriteString("You write the inputs of an openrecord search for one code change, following the guide below " +
		"exactly as an agent would: one --context line, one --question for each concern of the catalogue the change " +
		"touches, in the words a rule would use, and the --literal terms.\n\n" +
		"You cannot run commands: the concerns catalogue `openrecord concerns` prints is given after the guide, " +
		"with each concern's topics.\n\n" +
		"Answer with one JSON object and nothing else:\n" +
		`{"context": "<the --context line>", "questions": ["<one --question>", ...], "literal": ["<one --literal term>", ...]}` + "\n" +
		fmt.Sprintf("with 1 to %d questions and 0 to %d literal terms.\n\n", search.MaxQuestions, search.MaxLiteralTerms))
	b.WriteString("# The guide: " + setup.SharedDir + "/search.md\n\n")
	b.WriteString(strings.TrimSpace(strings.ReplaceAll(string(guide), setup.SharedPlaceholder, setup.SharedDir)))
	b.WriteString("\n\n# The concerns catalogue\n\n")
	for _, concern := range catalogue.All() {
		fmt.Fprintf(&b, "- `%s`: %s\n", concern.ID, concern.Description)
		for _, topic := range concern.Topics {
			fmt.Fprintf(&b, "  - `%s`: %s\n", topic.ID, topic.Summary)
		}
	}
	return b.String(), nil
}

// askerUserPrompt is a task's own part of the request: its text and files.
func askerUserPrompt(t task) string {
	var b strings.Builder
	b.WriteString("# The change\n\n" + t.Task + "\n\nFiles it touches:\n")
	for _, file := range t.Files {
		b.WriteString("- " + file + "\n")
	}
	b.WriteString("\nWrite the search inputs for this change as the guide says, as one JSON object.")
	return b.String()
}

// promptChars is the length of a task's whole request, for the dry run.
func (a *asker) promptChars(t task) int { return len(a.system) + len(askerUserPrompt(t)) }

// ask writes one task's params. An answer that is not valid params is sent
// back once, with what was wrong; a second invalid answer, or a chat error,
// fails the task.
func (a *asker) ask(t task) (params, askCost, error) {
	messages := []message{{Role: "system", Content: a.system}, {Role: "user", Content: askerUserPrompt(t)}}
	var cost askCost
	for attempt := 0; ; attempt++ {
		reply, err := a.chat.complete(context.Background(), a.model, 0, messages)
		cost.Requests++
		cost.Usage.add(reply.Usage)
		cost.MS += milliseconds(reply.Duration)
		if err != nil {
			return params{}, cost, err
		}
		p, err := parseParams(reply.Content)
		if err == nil {
			return p, cost, nil
		}
		if attempt == 1 {
			return params{}, cost, fmt.Errorf("invalid answer twice: %w", err)
		}
		messages = append(messages,
			message{Role: "assistant", Content: reply.Content},
			message{Role: "user", Content: "That answer is not valid: " + err.Error() + ". Answer again with only the JSON object."})
	}
}

// parseParams reads a model's answer: one JSON object with exactly the
// fields of params, optionally inside one ``` fence, and valid.
func parseParams(content string) (params, error) {
	text := strings.TrimSpace(content)
	if strings.HasPrefix(text, "```") && strings.HasSuffix(text, "```") && len(text) >= 6 {
		text = strings.TrimSpace(strings.TrimPrefix(text[3:len(text)-3], "json"))
	}
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.DisallowUnknownFields()
	var p params
	if err := decoder.Decode(&p); err != nil {
		return params{}, fmt.Errorf("not the JSON object asked for: %w", err)
	}
	if decoder.More() {
		return params{}, errors.New("not the JSON object asked for: text after the object")
	}
	if err := p.validate(); err != nil {
		return params{}, err
	}
	return p, nil
}

// paramsFile is what -params writes and -params-in reads: every task's
// params by task ID, with the mode and model that wrote them.
type paramsFile struct {
	Ask   string            `json:"ask"`
	Model string            `json:"model,omitempty"`
	Tasks map[string]params `json:"tasks"`
}

func writeParams(path string, info askInfo, byID map[string]params) error {
	raw, err := json.MarshalIndent(paramsFile{Ask: info.Mode, Model: info.Model, Tasks: byID}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644) //nolint:gosec // G306: inputs of a run, readable like any file the user writes
}

// readParams reads a -params file a model wrote (-ask guide) and returns the
// params of every task, its model and its sha256. Every task must be there
// and valid: a rerun compares the same inputs, or it does not run.
func readParams(path string, tasks []task) (map[string]params, string, string, error) {
	raw, err := os.ReadFile(path) //nolint:gosec // G304: the params file the user named
	if err != nil {
		return nil, "", "", err
	}
	var file paramsFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, "", "", fmt.Errorf("%s: %w", path, err)
	}
	if file.Ask != askGuide {
		return nil, "", "", fmt.Errorf("%s holds params of -ask %q; -params-in reuses those a model wrote (-ask guide)", path, file.Ask)
	}
	for _, t := range tasks {
		p, ok := file.Tasks[t.ID]
		if !ok {
			return nil, "", "", fmt.Errorf("%s has no params for task %s", path, t.ID)
		}
		if err := p.validate(); err != nil {
			return nil, "", "", fmt.Errorf("%s, task %s: %w", path, t.ID, err)
		}
	}
	sum := sha256.Sum256(raw)
	return file.Tasks, file.Model, hex.EncodeToString(sum[:]), nil
}

// job is one task to measure, with its params and what writing them cost.
type job struct {
	task   task
	params params
	ask    askCost
}

// prepared is what a run measures: the jobs, and how their params were
// written.
type prepared struct {
	jobs []job
	info askInfo
}

// prepare gives every task its params: reused from -params-in, derived from
// the task text (-ask task, and -ask guide in a dry run, which sends nothing),
// or written by the asker. A task the asker gives no valid params is left
// out and named in info.Failed; when every task fails, the run fails.
func prepare(o options, tasks []task, a *asker) (prepared, error) {
	info := askInfo{Mode: o.ask, Failed: []askFailure{}}
	if o.ask == askGuide {
		info.Model = o.askModel
	}
	var jobs []job
	switch {
	case o.paramsIn != "":
		byID, model, sum, err := readParams(o.paramsIn, tasks)
		if err != nil {
			return prepared{}, fmt.Errorf("-params-in: %w", err)
		}
		info.Model, info.Reused, info.ParamsSHA256 = model, true, sum
		for _, t := range tasks {
			jobs = append(jobs, job{task: t, params: byID[t.ID]})
		}
	case o.ask == askTask || a == nil:
		for _, t := range tasks {
			jobs = append(jobs, job{task: t, params: taskParams(t)})
		}
	default:
		for _, t := range tasks {
			start := time.Now()
			p, cost, err := a.ask(t)
			if err != nil {
				fmt.Fprintf(os.Stderr, "impactbench: task %s gets no params: %v (%.1fs)\n", t.ID, err, time.Since(start).Seconds())
				info.Failed = append(info.Failed, askFailure{ID: t.ID, Reason: err.Error()})
				continue
			}
			jobs = append(jobs, job{task: t, params: p, ask: cost})
		}
		if len(jobs) == 0 {
			return prepared{}, fmt.Errorf("no task got params from %s; the first: %s", o.askModel, info.Failed[0].Reason)
		}
	}
	return prepared{jobs: jobs, info: info}, nil
}

// paramsByID are the params of the jobs, keyed by task ID.
func paramsByID(jobs []job) map[string]params {
	byID := make(map[string]params, len(jobs))
	for _, j := range jobs {
		byID[j.task.ID] = j.params
	}
	return byID
}

// withAverages fills the questions and literal terms per measured task.
func (a askInfo) withAverages(results []taskResult) askInfo {
	questions, literal := 0, 0
	for _, r := range results {
		questions += len(r.Params.Questions)
		literal += len(r.Params.Literal)
	}
	a.QuestionsPerTask, a.LiteralPerTask = share(questions, len(results)), share(literal, len(results))
	return a
}
