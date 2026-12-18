package workflow

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/franwerner/open-record/evals/harness"
)

// answer.names grades the record paths the agent named in its answer: every record of expect must be among
// them; a named record that is neither in expect nor in also is extra. It is the measure the retired
// sessionbench made — a real session given a fixture query's prompt names the records that govern the work —
// graded by the same rules: the paths are every decisions/… or specs/… .md path in the answer, distinct, in
// order, with or without .openrecord/ before them.

// NamesColumn is the column of a case's totals that counts the expected records its answers named.
const NamesColumn = "names the record"

// namedRelation is the relation a named record is graded with, so the one grader counts it.
const namedRelation = "named"

var recordPath = regexp.MustCompile(`(?:decisions|specs)/[A-Za-z0-9_.\-/]+?\.md`)

// NamedPaths lists the distinct record paths of an answer, in order.
func NamedPaths(answer string) []string {
	var out []string
	seen := map[string]bool{}
	for _, p := range recordPath.FindAllString(answer, -1) {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

// namesProblem says what is wrong with answer.names: a mapping of expect (a record path or a list of them)
// and, optionally, also (a list of record paths, maybe empty).
func namesProblem(v any) string {
	m, ok := harness.Mapping(v)
	if !ok {
		return "must be a mapping: expect (the records the answer must name) and also (records it may name too)"
	}
	for _, k := range m.Keys() {
		if k != "expect" && k != "also" {
			return "has no key " + k + ": expect, also"
		}
	}
	e, has := m.Get("expect")
	if _, ok := Texts(e); !has || !ok {
		return "expect is a record path, or a list of them, the answer must name"
	}
	if a, has := m.Get("also"); has {
		if _, ok := harness.Strings(a); !ok {
			return "also is a list of record paths the answer may name too"
		}
	}
	return ""
}

// NamesOf reads answer.names: the records expected and the ones also accepted.
func NamesOf(v any) (expect, also []string) {
	m, _ := harness.Mapping(v)
	e, _ := m.Get("expect")
	expect, _ = Texts(e)
	a, _ := m.Get("also")
	also, _ = harness.Strings(a)
	return expect, also
}

// NamesGrade grades an answer's named records against answer.names with the one grader: each expected
// record is a record of the truth, the also records are ignored, and the column NamesColumn counts them.
func NamesGrade(answer string, names any) harness.Grade {
	expect, also := NamesOf(names)
	truth := harness.NewOMap[[]string]()
	for _, p := range expect {
		truth.Set(p, []string{namedRelation})
	}
	got := harness.NewOMap[harness.Relation]()
	for _, p := range NamedPaths(answer) {
		got.Set(p, harness.Relation{Relation: namedRelation})
	}
	if also == nil {
		also = []string{}
	}
	columns := harness.NewOMap[[]string]()
	columns.Set(NamesColumn, []string{namedRelation})
	return harness.GradeAnswer(harness.Answer{Records: got}, harness.Expect{Records: truth, Ignore: also}, harness.Report{Columns: columns})
}

// namesPart checks answer.names: it passes when the answer named every expected record. Why says where
// each came, and the extra records.
func namesPart(names any, ctx Context) part {
	expect, _ := NamesOf(names)
	named := NamedPaths(ctx.Answer)
	g := NamesGrade(ctx.Answer, names)
	var where []string
	for _, p := range expect {
		rank := 0
		for i, n := range named {
			if n == p {
				rank = i + 1
				break
			}
		}
		if rank == 0 {
			where = append(where, p+" not named")
		} else {
			where = append(where, fmt.Sprintf("%s named at rank %d", p, rank))
		}
	}
	why := fmt.Sprintf("%s; %d record(s) named, %d extra", strings.Join(where, ", "), len(named), len(g.Extra))
	if len(g.Extra) > 0 {
		why += ": " + strings.Join(g.Extra, ", ")
	}
	return code(g.Pass, why)
}

// hasNames reports whether a check is an answer check with names.
func hasNames(c Check) bool { return c.Aspect == "answer" && c.Props.Has("names") }

// caseNames reports whether a case has an answer.names check in a step.
func caseNames(c *Case) bool {
	for _, s := range c.Steps {
		for _, x := range s.Expect {
			if hasNames(x) {
				return true
			}
		}
	}
	return false
}

// columnTitles are the columns of a case's totals: its report's, then NamesColumn when it has answer.names
// checks.
func columnTitles(c *Case) []string {
	titles := c.Report.Columns.Keys()
	if caseNames(c) && !contains(titles, NamesColumn) {
		titles = append(titles, NamesColumn)
	}
	return titles
}
