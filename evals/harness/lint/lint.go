// Package lint is eval lint: what is wrongly written in evals/ is refused before any session opens. For
// each case file it checks the format (the loader the runner uses), that everything it names exists — the
// fixture, the person, the records and files of its checks —, and that every example passes its found
// checks with its own truth. Each problem is reported as `file:line: message`.
package lint

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/franwerner/open-record/evals/harness"
	"github.com/franwerner/open-record/evals/harness/workflow"
)

// Problem is one thing wrongly written, on its line.
type Problem struct {
	File    string
	Line    int
	Message string
}

func (p Problem) String() string { return fmt.Sprintf("%s:%d: %s", p.File, p.Line, p.Message) }

var (
	// leadingPath is the place a message starts with: "steps[0].expect[1]: …", "examples[3] (c04): …".
	leadingPath = regexp.MustCompile(`^([A-Za-z_][\w-]*(?:\[\d+\])?(?:\.[^.:\s\[]+(?:\[\d+\])?)*)(?: \([^)]*\))?: `)
	pathPart    = regexp.MustCompile(`^([^\[]+)(?:\[(\d+)\])?$`)
	keyNamed    = regexp.MustCompile(`unknown key (\w+)|^(\w+) must|(\w+)\.fixture`)
)

// lineOf finds the line of the YAML node a message points at — the place it starts with
// ("steps[0].with.draft", "examples[3]", "person"), or the key it names —, or 1. A place the file does
// not have is found by its longest part that it has.
func lineOf(text, message string) int {
	var doc yaml.Node
	if yaml.Unmarshal([]byte(text), &doc) != nil || len(doc.Content) == 0 {
		return 1
	}
	var path []any
	if m := leadingPath.FindStringSubmatch(message); m != nil {
		for _, part := range strings.Split(m[1], ".") {
			p := pathPart.FindStringSubmatch(part)
			if p == nil {
				break
			}
			path = append(path, p[1])
			if p[2] != "" {
				i, _ := strconv.Atoi(p[2])
				path = append(path, i)
			}
		}
	} else if m := keyNamed.FindStringSubmatch(message); m != nil {
		for _, k := range m[1:] {
			if k != "" {
				path = append(path, k)
				break
			}
		}
	}
	root := doc.Content[0]
	for n := len(path); n > 0; n-- {
		if node := nodeAt(root, path[:n]); node != nil {
			return node.Line
		}
	}
	return 1
}

func nodeAt(n *yaml.Node, path []any) *yaml.Node {
	for _, p := range path {
		switch k := p.(type) {
		case string:
			if n.Kind != yaml.MappingNode {
				return nil
			}
			var next *yaml.Node
			for i := 0; i+1 < len(n.Content); i += 2 {
				if n.Content[i].Value == k {
					next = n.Content[i+1]
					break
				}
			}
			if next == nil {
				return nil
			}
			n = next
		case int:
			if n.Kind != yaml.SequenceNode || k >= len(n.Content) {
				return nil
			}
			n = n.Content[k]
		}
	}
	return n
}

func recordsOf(fixture string) string {
	return filepath.Join(harness.Evals(), "fixtures", fixture, "records")
}

// fixtureExists reports whether evals/fixtures/<fixture>/ is a fixture: it has a project.json. Its records/
// may be missing, for a project with no records yet.
func fixtureExists(fixture string) bool {
	return harness.Exists(filepath.Join(harness.Evals(), "fixtures", fixture, "project.json"))
}

func relToRepo(p string) string {
	rel, err := filepath.Rel(harness.Repo(), p)
	if err != nil {
		return p
	}
	return filepath.ToSlash(rel)
}

// File checks one case file; root is evals/cases/ but in tests.
func File(file, root string) []Problem {
	var out []Problem
	rel := relToRepo(file)
	raw, err := harness.ReadFile(file)
	if err != nil {
		return []Problem{{File: rel, Line: 1, Message: "cannot be read: " + err.Error()}}
	}
	text := string(raw)
	seen := map[string]bool{}
	add := func(message string) {
		message = strings.Replace(message, file+": ", "", 1)
		message = strings.Replace(message, file, "", 1)
		if seen[message] {
			return
		}
		seen[message] = true
		out = append(out, Problem{File: rel, Line: lineOf(text, message), Message: message})
	}
	c, err := workflow.Load(harness.LocateFile(file, root))
	if err != nil {
		add(err.Error())
		return out
	}
	lintCase(c, add)
	return out
}

// lintCase checks that what a case names exists, and that every example passes with its own truth.
func lintCase(c *workflow.Case, add func(string)) {
	if c.Person != "" && !harness.Exists(workflow.PersonFile(c.Person)) {
		add("person: no " + relToRepo(workflow.PersonFile(c.Person)))
	}
	if c.Fixture != "" && !fixtureExists(c.Fixture) {
		add(fmt.Sprintf("world.fixture: no fixture %s in evals/fixtures/", c.Fixture))
	}
	for i, s := range c.Setup {
		if s.Change != nil {
			lintChange(c, *s.Change, fmt.Sprintf("world.setup[%d].change", i), add)
		}
	}
	examples := []*workflow.Example{nil}
	if len(c.Examples) > 0 {
		examples = examples[:0]
		for i := range c.Examples {
			examples = append(examples, &c.Examples[i])
		}
	}
	for i, ex := range examples {
		rc, err := c.For(ex)
		if err != nil {
			add(err.Error())
			continue
		}
		which := ""
		if ex != nil {
			which = fmt.Sprintf("examples[%d] (%s): ", i, ex.ID)
		}
		for si, s := range rc.Steps {
			if s.Change != nil {
				lintChange(rc, *s.Change, fmt.Sprintf("%ssteps[%d].change", which, si), add)
			}
			for j, x := range s.Expect {
				lintCheck(rc, s, x, fmt.Sprintf("steps[%d].expect[%d]", si, j), which, add)
			}
		}
		for j, x := range rc.Expect {
			lintCheck(rc, workflow.Step{}, x, fmt.Sprintf("expect[%d]", j), which, add)
		}
	}
}

// lintCheck checks the records one check names exist in its fixture — the ask step's with.store, or the
// world's — and that a found check passes with its own truth as the answer. which names the example a found
// check's truth comes from, when it does: a problem with that truth points at the example, any other at the
// check.
func lintCheck(c *workflow.Case, s workflow.Step, x workflow.Check, at, which string, add func(string)) {
	fixture := c.Fixture
	if s.With != nil {
		if store, ok := s.With.Get("store"); ok {
			fixture = harness.JSString(store)
		}
	}
	records := recordsOf(fixture)
	var named []string
	where := at + ": "
	switch x.Aspect {
	case "record":
		path, _ := x.Props.Get("path")
		exists, _ := x.Props.Get("exists")
		if p, ok := path.(string); ok && exists != false {
			named = append(named, p)
		}
	case "files":
		for _, k := range []string{"only_changed", "unchanged", "unchanged_during_step"} {
			v, _ := x.Props.Get(k)
			fs, _ := harness.Strings(v)
			for _, f := range fs {
				// Only a record must exist: another store file (checks.json) may be one a case wants never written.
				if isRecordFile(f) {
					named = append(named, strings.TrimPrefix(f, ".openrecord/"))
				}
			}
		}
	case "any":
		for _, way := range x.Any {
			for _, sub := range way {
				lintCheck(c, s, sub, at, which, add)
			}
		}
	case "run":
		v, _ := x.Props.Get("plan")
		plan, _ := harness.Strings(v)
		named = append(named, plan...)
	case "compliance":
		if r, ok := x.Props.Get("record"); ok {
			named = append(named, harness.JSString(r))
		}
	case "answer":
		if v, ok := x.Props.Get("names"); ok {
			expect, also := workflow.NamesOf(v)
			named = append(append(named, expect...), also...)
		}
	case "search":
		if v, ok := x.Props.Get("verdicts"); ok {
			m, _ := harness.Mapping(v)
			named = append(named, m.Keys()...)
		}
	case "code":
		path := harness.JSString(harness.FieldOr(x.Props, "path", ""))
		files := filepath.Join(harness.Evals(), "fixtures", fixture, "files")
		// A file read from the run may be one the run writes.
		inRun := harness.FieldString(x.Props, "in") == "run"
		if !inRun && !strings.HasPrefix(path, ".openrecord/") && fixtureExists(fixture) && !harness.Exists(filepath.Join(files, filepath.FromSlash(path))) {
			add(fmt.Sprintf("%s%s is not a file of fixture %s (evals/fixtures/%s/files/)", where, path, fixture, fixture))
		}
	case "found":
		e := workflow.ExpectOf(x.Props)
		named = append(append(named, e.Records.Keys()...), e.Ignore...)
		if !fixtureExists(fixture) {
			add(fmt.Sprintf("%s.with.store: no fixture %s in evals/fixtures/", strings.SplitN(at, ".", 2)[0], fixture))
			return
		}
		if which != "" {
			where = which
		}
		if !harness.GradeAnswer(OwnTruth(e), e, c.Report).Pass {
			add(fmt.Sprintf("%sits own truth, given as the answer, does not pass %s: the example is ambiguous", where, at))
		}
	}
	for _, p := range named {
		if fixtureExists(fixture) && !harness.Exists(filepath.Join(records, filepath.FromSlash(p))) {
			add(fmt.Sprintf("%s%s is not a record of fixture %s", where, p, fixture))
		}
	}
}

// lintChange checks the file a change step changes is one the world has: a record of the fixture, a file of its
// files/, or another store file, which the fixture's build writes (components.json).
func lintChange(c *workflow.Case, ch workflow.Change, at string, add func(string)) {
	if !fixtureExists(c.Fixture) {
		return
	}
	switch {
	case isRecordFile(ch.File):
		if !harness.Exists(filepath.Join(recordsOf(c.Fixture), filepath.FromSlash(strings.TrimPrefix(ch.File, ".openrecord/")))) {
			add(fmt.Sprintf("%s: %s is not a record of fixture %s", at, ch.File, c.Fixture))
		}
	case strings.HasPrefix(ch.File, ".openrecord/"):
	case !harness.Exists(filepath.Join(harness.Evals(), "fixtures", c.Fixture, "files", filepath.FromSlash(ch.File))):
		add(fmt.Sprintf("%s: %s is not a file of fixture %s (evals/fixtures/%s/files/)", at, ch.File, c.Fixture, c.Fixture))
	}
}

// isRecordFile reports whether a project path is a record of the store: a .md file under .openrecord/decisions/
// or .openrecord/specs/.
func isRecordFile(f string) bool {
	return (strings.HasPrefix(f, ".openrecord/decisions/") || strings.HasPrefix(f, ".openrecord/specs/")) && strings.HasSuffix(f, ".md")
}

// OwnTruth is a truth given as an answer: every expected record with its first relation, and the expected
// outcome.
func OwnTruth(e harness.Expect) harness.Answer {
	records := harness.NewOMap[harness.Relation]()
	for _, p := range e.Records.Keys() {
		r, _ := e.Records.Get(p)
		records.Set(p, harness.Relation{Relation: r[0]})
	}
	return harness.Answer{Records: records, Outcome: e.Outcome}
}

var lineMessage = regexp.MustCompile(`^line (\d+): (.*)$`)

// Person checks a simulated person's file (evals/fixtures/<fixture>/people/<name>.md).
func Person(file string) []Problem {
	raw, err := harness.ReadFile(file)
	if err != nil {
		return []Problem{{File: relToRepo(file), Line: 1, Message: "cannot be read: " + err.Error()}}
	}
	var out []Problem
	for _, p := range workflow.PersonProblems(string(raw)) {
		m := lineMessage.FindStringSubmatch(p)
		n, _ := strconv.Atoi(m[1])
		out = append(out, Problem{File: relToRepo(file), Line: n, Message: m[2]})
	}
	return out
}

var peopleFile = regexp.MustCompile(`(^|/)people/[^/]+\.md$`)

// PeopleFiles lists every simulated person's file under evals/fixtures/.
func PeopleFiles() []string {
	base := filepath.Join(harness.Evals(), "fixtures")
	var out []string
	_ = filepath.WalkDir(base, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil //nolint:nilerr // an unreadable entry is not a person's file; the walk goes on
		}
		rel, _ := filepath.Rel(base, p)
		if !d.IsDir() && peopleFile.MatchString(filepath.ToSlash(rel)) {
			out = append(out, p)
		}
		return nil
	})
	return out
}

// AllFiles is every case file under evals/cases/ and every simulated person's file.
func AllFiles() []string {
	var out []string
	for _, f := range harness.CaseFiles(harness.Cases()) {
		out = append(out, filepath.Join(harness.Cases(), filepath.FromSlash(f)))
	}
	return append(out, PeopleFiles()...)
}

// Lint checks the files given, or every file when none is.
func Lint(files []string) []Problem {
	all := AllFiles()
	if len(files) > 0 {
		all = nil
		for _, f := range files {
			abs, err := filepath.Abs(f)
			if err != nil {
				abs = f
			}
			all = append(all, abs)
		}
	}
	var out []Problem
	for _, f := range all {
		if strings.HasSuffix(f, ".md") {
			out = append(out, Person(f)...)
		} else {
			out = append(out, File(f, harness.Cases())...)
		}
	}
	return out
}
