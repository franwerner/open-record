// Package lint is eval lint: what is wrongly written in evals/ is refused before any session opens. For
// each case file it checks the format (the same loaders the runner uses), that everything it names exists
// — the fixture, the records and files of its checks —, and, for a flow case file, that every case passes
// with its own truth. Each problem is reported as `file:line: message`.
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
	indexed   = regexp.MustCompile(`(steps|cases)\[(\d+)\](?:\.expect\[(\d+)\])?`)
	endExpect = regexp.MustCompile(`: expect\[(\d+)\]`)
	keyNamed  = regexp.MustCompile(`unknown key (\w+)|^[^:]*: (\w+) must|(\w+)\.fixture`)
	filePart  = regexp.MustCompile(`^.*?\.yaml: `)
)

// lineOf finds the line of the YAML node a loader message points at ("steps[0].expect[1]", "cases[3]"), or 1.
func lineOf(text, message string) int {
	var doc yaml.Node
	if yaml.Unmarshal([]byte(text), &doc) != nil || len(doc.Content) == 0 {
		return 1
	}
	var path []any
	if m := indexed.FindStringSubmatch(message); m != nil {
		i, _ := strconv.Atoi(m[2])
		path = append(path, m[1], i)
		if m[3] != "" {
			j, _ := strconv.Atoi(m[3])
			path = append(path, "expect", j)
		}
	} else if m := endExpect.FindStringSubmatch(message); m != nil {
		j, _ := strconv.Atoi(m[1])
		path = append(path, "expect", j)
	} else if m := keyNamed.FindStringSubmatch(filePart.ReplaceAllString(message, "")); m != nil {
		for _, k := range m[1:] {
			if k != "" {
				path = append(path, k)
				break
			}
		}
	}
	if len(path) == 0 {
		return 1
	}
	root := doc.Content[0]
	if n := nodeAt(root, path); n != nil {
		return n.Line
	}
	if root.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(root.Content); i += 2 {
			if root.Content[i].Value == path[0] {
				return root.Content[i].Line
			}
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
	add := func(message string, line int) {
		if line == 0 {
			line = lineOf(text, message)
		}
		message = strings.Replace(message, file+": ", "", 1)
		message = strings.Replace(message, file, "", 1)
		out = append(out, Problem{File: rel, Line: line, Message: message})
	}
	where := harness.LocateFile(file, root)
	if workflow.IsWorkflow(file) {
		c, err := workflow.Load(where)
		if err != nil {
			add(err.Error(), 0)
			return out
		}
		lintWorkflow(c, text, add)
		return out
	}
	b, err := harness.LoadFile(where)
	if err != nil {
		add(err.Error(), 0)
		return out
	}
	lintFlowCases(b, text, add)
	return out
}

func lintWorkflow(c *workflow.Case, text string, add func(string, int)) {
	if c.Person != "" && !harness.Exists(workflow.PersonFile(c.Person)) {
		add("person: no "+relToRepo(workflow.PersonFile(c.Person)), lineOf(text, "person must"))
	}
	records := recordsOf(c.Fixture)
	if !harness.Exists(records) {
		add(fmt.Sprintf("world.fixture: no fixture %s in evals/fixtures/", c.Fixture), lineOf(text, "world.fixture"))
	}
	type at struct {
		check workflow.Check
		where string
	}
	var all []at
	for i, s := range c.Steps {
		for j, x := range s.Expect {
			all = append(all, at{x, fmt.Sprintf("steps[%d].expect[%d]", i, j)})
		}
	}
	for j, x := range c.Expect {
		all = append(all, at{x, fmt.Sprintf(": expect[%d]", j)})
	}
	for _, a := range all {
		var named []string
		if a.check.Aspect == "record" {
			path, _ := a.check.Props.Get("path")
			exists, _ := a.check.Props.Get("exists")
			if p, ok := path.(string); ok && exists != false {
				named = append(named, p)
			}
		}
		if a.check.Aspect == "files" {
			for _, k := range []string{"only_changed", "unchanged"} {
				v, _ := a.check.Props.Get(k)
				fs, _ := harness.Strings(v)
				for _, f := range fs {
					if strings.HasPrefix(f, ".openrecord/") {
						named = append(named, strings.TrimPrefix(f, ".openrecord/"))
					}
				}
			}
		}
		for _, p := range named {
			if harness.Exists(records) && !harness.Exists(filepath.Join(records, filepath.FromSlash(p))) {
				add(fmt.Sprintf("%s: %s is not a record of fixture %s", a.where, p, c.Fixture), lineOf(text, a.where))
			}
		}
	}
}

func lintFlowCases(b *harness.Benchmark, text string, add func(string, int)) {
	for _, store := range b.Stores.Keys() {
		if !harness.Exists(recordsOf(store)) {
			add(fmt.Sprintf("stores: no fixture %s in evals/fixtures/", store), lineOf(text, "stores must"))
		}
	}
	for i := range b.Cases {
		c := &b.Cases[i]
		store := ""
		if s, ok := c.Input.Get("store"); ok && s != nil {
			store = harness.JSString(s)
		} else if keys := b.Stores.Keys(); len(keys) > 0 {
			store = keys[0]
		} else {
			store = harness.Undefined
		}
		records := recordsOf(store)
		at := fmt.Sprintf("cases[%d]", i)
		for _, p := range append(c.Expect.Records.Keys(), c.Expect.Ignore...) {
			if harness.Exists(records) && !harness.Exists(filepath.Join(records, filepath.FromSlash(p))) {
				add(fmt.Sprintf("%s (%s): %s is not a record of fixture %s", at, c.ID, p, store), lineOf(text, at))
			}
		}
		if !harness.GradeAnswer(OwnTruth(c), c, b).Pass {
			add(fmt.Sprintf("%s (%s): its own truth, given as the answer, does not pass: the case is ambiguous", at, c.ID), lineOf(text, at))
		}
	}
}

// OwnTruth is a case's truth given as an answer: every expected record with its first relation, and the
// expected outcome.
func OwnTruth(c *harness.Case) harness.Answer {
	records := harness.NewOMap[harness.Relation]()
	for _, p := range c.Expect.Records.Keys() {
		r, _ := c.Expect.Records.Get(p)
		records.Set(p, harness.Relation{Relation: r[0]})
	}
	return harness.Answer{Records: records, Outcome: c.Expect.Outcome}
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
