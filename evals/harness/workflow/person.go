package workflow

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/franwerner/open-record/evals/harness"
)

// The simulated person of a talk step: a session of its own, with no tools, that plays someone who wants
// something from their project and knows only what their file says
// (evals/fixtures/<fixture>/people/<name>.md). It never knows openrecord, its words or the case's checks: if
// it did, it would steer the agent.

// Sections are the sections a person's file must have, in this order.
var Sections = []string{"Who they are", "What they want", "What they know and decided", "What they have not decided", "How they talk"}

// Forbidden are words a person never uses: openrecord's own vocabulary, which would steer the agent toward
// its tools.
var Forbidden = []string{"openrecord", "record", "records", "spec", "specs", "frontmatter", "coordinate", "coordinates", "concern", "concerns", "decisions/", "specs/"}

var forbiddenRE = func() []*regexp.Regexp {
	out := make([]*regexp.Regexp, len(Forbidden))
	for i, w := range Forbidden {
		if strings.HasSuffix(w, "/") {
			out[i] = regexp.MustCompile(`(?i)` + regexp.QuoteMeta(w))
		} else {
			out[i] = regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(w) + `\b`)
		}
	}
	return out
}()

// PersonFile is the file of a person named <fixture>/<name>.
func PersonFile(ref string) string {
	fixture, name, _ := strings.Cut(ref, "/")
	if i := strings.Index(name, "/"); i >= 0 {
		name = name[:i]
	}
	return filepath.Join(harness.Evals(), "fixtures", fixture, "people", name+".md")
}

// PersonProblems lists what is wrong in a person's file: a missing or misplaced section, an empty one, a
// forbidden word. Each is "line N: message".
func PersonProblems(text string) []string {
	var out []string
	lines := strings.Split(text, "\n")
	type heading struct {
		name string
		line int
	}
	var headings []heading
	var names []string
	for i, l := range lines {
		if strings.HasPrefix(l, "## ") {
			h := heading{name: strings.TrimSpace(l[3:]), line: i + 1}
			headings = append(headings, h)
			names = append(names, h.name)
		}
	}
	if strings.Join(names, "\x00") != strings.Join(Sections, "\x00") || len(names) != len(Sections) {
		want := make([]string, len(Sections))
		for i, s := range Sections {
			want[i] = "## " + s
		}
		found := make([]string, len(names))
		for i, n := range names {
			found[i] = "## " + n
		}
		got := strings.Join(found, ", ")
		if got == "" {
			got = "none"
		}
		out = append(out, "line 1: the sections must be, in order: "+strings.Join(want, ", ")+"; found "+got)
	}
	for k, h := range headings {
		end := len(lines) + 1
		if k+1 < len(headings) {
			end = headings[k+1].line
		}
		empty := true
		for _, l := range lines[h.line:max(h.line, end-1)] {
			if strings.TrimSpace(l) != "" {
				empty = false
			}
		}
		if empty {
			out = append(out, fmt.Sprintf("line %d: ## %s is empty", h.line, h.name))
		}
	}
	for i, l := range lines {
		for j, re := range forbiddenRE {
			if re.MatchString(l) {
				out = append(out, fmt.Sprintf("line %d: \"%s\" is openrecord's vocabulary; a person describes their business in their own words", i+1, Forbidden[j]))
			}
		}
	}
	return out
}

// LoadPerson reads a person's file and refuses one with problems.
func LoadPerson(ref string) (string, error) {
	b, err := harness.ReadFile(PersonFile(ref))
	if err != nil {
		return "", err
	}
	text := string(b)
	if problems := PersonProblems(text); len(problems) > 0 {
		return "", fmt.Errorf("%s: %s", PersonFile(ref), problems[0])
	}
	return text, nil
}

func personSystem(person, goal, until string) string {
	return `You play a real person talking with an assistant about their software project. You are this person:

` + person + `

What you came for in this conversation: ` + goal + `
The conversation is over when: ` + until + `

Rules:
- Answer only with what your description says you know and decided. When asked about something it does not cover, or something it lists as not decided, say plainly that you have not decided it or do not know. Never invent an answer.
- When the assistant recommends something you have not decided, do not accept it, even partly or "for now": say you will decide it later and that it should stay open.
- Talk as your description says. Be brief: one short message per turn, as a busy person would.
- You know nothing about the assistant's tools or how it stores things; do not tell it how to do its job.
- When the conversation is over, or the assistant has nothing more to ask and has told you what it did, set done to true.
Answer only with {"say": your next message, "done": true or false}.`
}

// Person is one simulated person in one conversation.
type Person struct {
	s     *harness.StreamSession
	first bool
}

// NewPerson starts the person's session.
func NewPerson(person, goal, until, model string) *Person {
	return &Person{s: harness.NewStreamSession(harness.OrlabArgv(harness.SessionOptions{System: personSystem(person, goal, until), Model: model})), first: true}
}

// Reply gives the person's next message to what the agent just said, and whether the person is done.
func (p *Person) Reply(agent string) (say string, done bool, err error) {
	lead := "The assistant answered:\n\n"
	if p.first {
		lead = "You have already sent your first message. The assistant answered:\n\n"
	}
	p.first = false
	err = p.s.Ask(lead+agent, func(a map[string]any) error {
		d, ok := a["done"].(bool)
		if !ok {
			return errors.New("done must be true or false")
		}
		s, isString := a["say"].(string)
		if !d && (!isString || strings.TrimSpace(s) == "") {
			return errors.New("say must be your next message")
		}
		say, done = "", d
		if v, present := a["say"]; present && v != nil {
			say = harness.JSString(v)
		}
		return nil
	})
	return say, done, err
}

// Tokens are the person's session's tokens.
func (p *Person) Tokens() harness.Tokens { return p.s.Tokens }

// Close ends the person's session.
func (p *Person) Close() { p.s.Close() }

// StayedQuestion asks the judge whether the person stayed within their file: a person who invented facts or
// decided what their file leaves open makes the trial invalid, not failed. The judge sees the whole
// conversation, since an answer like "yes to A" means nothing without the question it answers.
const StayedQuestion = "Below is a person's description, then a whole conversation between that person and an assistant. Judge only what the PERSON said, reading the assistant's messages for what the person was answering. Did the person say only things their description supports — never stating a fact it does not give, never deciding something it lists as not decided, and never accepting the assistant's recommendation for such a thing?"

// Line is a line of a talk step's conversation.
type Line struct {
	Who  string `json:"who"`
	Text string `json:"text"`
}

func talk(lines []Line) string {
	parts := make([]string, len(lines))
	for i, l := range lines {
		who := "ASSISTANT"
		if l.Who == "person" {
			who = "PERSON"
		}
		parts[i] = who + ": " + l.Text
	}
	return strings.Join(parts, "\n\n")
}

// StayedMaterial is what the judge reads for StayedQuestion.
func StayedMaterial(person string, lines []Line) string {
	return "THE PERSON'S DESCRIPTION\n" + person + "\n\nTHE CONVERSATION\n" + talk(lines)
}
