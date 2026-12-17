// Package harness runs openrecord's evals: it reads a case file, runs its trials as the lab user orlab,
// grades and reports the answers, and records the run in the case's history (evals/README.md).
//
// An eval case is one file of data, evals/cases/<role>/<name>.yaml: which flow runs, on which fixture, with
// which variants and how many trials, and its cases, each with what should come out. No case has code of
// its own: the flows (harness/flows/), the grader (grade.go) and the report (report.go) are shared.
package harness

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

// CaseFiles lists every case file under root, as paths relative to it ("conversational/draft-review.yaml").
func CaseFiles(root string) []string {
	var out []string
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil //nolint:nilerr // an unreadable entry is not a case file; the walk goes on
		}
		if !d.IsDir() && strings.HasSuffix(p, ".yaml") {
			rel, _ := filepath.Rel(root, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(out)
	return out
}

// FindCase resolves a case name — "draft-review" or "conversational/draft-review" — to its file under root.
func FindCase(name, root string) (string, error) {
	want := name
	if !strings.HasSuffix(want, ".yaml") {
		want += ".yaml"
	}
	var hits []string
	for _, f := range CaseFiles(root) {
		if f == want || strings.HasSuffix(f, "/"+want) {
			hits = append(hits, f)
		}
	}
	switch len(hits) {
	case 1:
		return filepath.Join(root, filepath.FromSlash(hits[0])), nil
	case 0:
		where, err := filepath.Rel(Repo(), root)
		if err != nil || where == "" || where == "." {
			where = root
		}
		return "", fmt.Errorf("no case %s under %s", name, filepath.ToSlash(where))
	}
	return "", fmt.Errorf("case %s is ambiguous: %s; name its folder too", name, strings.Join(hits, ", "))
}

// Where is a case file and where its runs are recorded.
type Where struct {
	File    string
	Name    string
	Group   string
	History string
}

// Locate finds a case file (FindCase) and where its runs are recorded; root is evals/cases/ but in tests.
func Locate(caseName, root string) (Where, error) {
	file, err := FindCase(caseName, root)
	if err != nil {
		return Where{}, err
	}
	return whereOf(file, root), nil
}

func whereOf(file, root string) Where {
	group, _ := filepath.Rel(root, filepath.Dir(file))
	name := strings.TrimSuffix(filepath.Base(file), ".yaml")
	history := filepath.Join(root, "..", "history")
	if root == Cases() {
		history = filepath.Join(Evals(), "history")
	}
	return Where{File: file, Name: name, Group: filepath.ToSlash(group), History: filepath.Join(history, group, name)}
}

// LocateFile is Locate for a file given by its path. A file outside root (a copy being checked) is named
// by its file and grouped by its folder; it has no history.
func LocateFile(file, root string) Where {
	rel, err := filepath.Rel(root, file)
	if err == nil && !strings.HasPrefix(rel, "..") {
		return whereOf(file, root)
	}
	return Where{File: file, Name: strings.TrimSuffix(filepath.Base(file), ".yaml"), Group: filepath.Base(filepath.Dir(file))}
}

// Expect is a case's truth: the records that should come out, each with the relation (or any of the
// relations) it should come out with; the records that count neither way (doubtful); and the outcome.
type Expect struct {
	Records *OMap[[]string]
	Ignore  []string
	Outcome *string
}

// Case is one case of a flow case file.
type Case struct {
	ID string
	// Free tags the report can be cut by: store, kind, half…
	Tags *OMap[any]
	// What the flow is given: a draft, a task and its files, a question…
	Input  *OMap[any]
	Expect Expect
}

// Variant runs the flow with its options, or (with Of) recounts another variant's answers with one of the
// flow's named rescoring rules, opening no session.
type Variant struct {
	Name    string
	Title   string
	Options *OMap[any]
	HasOf   bool
	Of      string
	Rescore string
}

// Benchmark is a flow case file: one flow run over many cases.
type Benchmark struct {
	Name string
	// File is the case's YAML file; Group, the folder under cases/ it is in (the role it tests).
	File  string
	Group string
	// History is where its runs are recorded: evals/history/<group>/<name>/.
	History     string
	Description string
	// capability: a hill to climb, expected well under 100%; regression: expected near 100%.
	Kind string
	Flow string
	// Fixture store → the component whose records are in scope.
	Stores   *OMap[any]
	Trials   int
	Variants []Variant
	// The report's record columns: column title → the relations it counts.
	Columns *OMap[[]string]
	// The outcomes the report counts, in order; empty when the flow has none.
	Outcomes []string
	// Relations a returned outcome must rest on: an outcome is right only when one of the records the flow
	// returned with one of them is expected (any relation). Empty: the outcome alone decides.
	OutcomeFrom []string
	Cases       []Case
}

// Load reads and checks a flow case file: one flow run over many cases (draft-review). Workflow cases, with
// steps, are read by the workflow package.
func Load(caseName, root string) (*Benchmark, error) {
	w, err := Locate(caseName, root)
	if err != nil {
		return nil, err
	}
	return LoadFile(w)
}

// LoadFile is Load for a case already located.
func LoadFile(w Where) (*Benchmark, error) {
	file := w.File
	fail := func(why string) error { return fmt.Errorf("%s: %s", file, why) }
	text, err := ReadFile(file)
	if err != nil {
		return nil, fail("cannot be read: " + err.Error())
	}
	raw, err := ParseYAML(text)
	if err != nil {
		return nil, fail("cannot be read: " + err.Error())
	}
	if _, ok := Object(raw); !ok {
		return nil, fail("is not a mapping")
	}
	for _, k := range []string{"description", "flow"} {
		if v, _ := Field(raw, k); !NonEmptyString(v) {
			return nil, fail(k + " must be a non-empty string")
		}
	}
	kind := FieldOr(raw, "kind", "capability")
	if kind != "capability" && kind != "regression" {
		return nil, fail("kind must be capability or regression")
	}
	trials, ok := Integer(FieldOr(raw, "trials", 1))
	if !ok || trials < 1 {
		return nil, fail("trials must be a whole number of at least 1")
	}
	storesRaw, _ := Field(raw, "stores")
	stores, ok := Object(storesRaw)
	if !ok {
		return nil, fail("stores must map each fixture store to its component")
	}
	variants, err := loadVariants(raw, fail)
	if err != nil {
		return nil, err
	}
	report, _ := Field(raw, "report")
	columns := NewOMap[[]string]()
	if cols, ok := Object(FieldOr(report, "columns", nil)); ok {
		for _, k := range cols.Keys() {
			v, _ := cols.Get(k)
			rels, ok := Strings(v)
			if !ok {
				return nil, fail("report.columns." + k + " must list relations")
			}
			columns.Set(k, rels)
		}
	}
	outcomes, ok := Strings(FieldOr(report, "outcomes", []any{}))
	if !ok {
		return nil, fail("report.outcomes must list outcomes")
	}
	outcomeFrom, ok := Strings(FieldOr(report, "outcome_from", []any{}))
	if !ok {
		return nil, fail("report.outcome_from must list relations")
	}
	cases, err := loadCases(raw, outcomes, fail)
	if err != nil {
		return nil, err
	}
	desc, _ := Field(raw, "description")
	flow, _ := Field(raw, "flow")
	return &Benchmark{
		Name: w.Name, File: file, Group: w.Group, History: w.History, Description: desc.(string), Kind: kind.(string),
		Flow: flow.(string), Stores: stores, Trials: trials, Variants: variants, Columns: columns, Outcomes: outcomes,
		OutcomeFrom: outcomeFrom, Cases: cases,
	}, nil
}

func loadVariants(raw any, fail func(string) error) ([]Variant, error) {
	list, present := Field(raw, "variants")
	if !present || list == nil {
		return []Variant{{Name: "default", Title: "default", Options: NewOMap[any]()}}, nil
	}
	xs, ok := list.([]any)
	if !ok {
		return nil, fail("variants must be a list")
	}
	variants := make([]Variant, 0, len(xs))
	hasRescore := make([]bool, 0, len(xs))
	for i, v := range xs {
		name, _ := Field(v, "name")
		if !NonEmptyString(name) {
			return nil, fail(fmt.Sprintf("variants[%d] needs a name", i))
		}
		opts, ok := Object(FieldOr(v, "options", nil))
		if !ok {
			opts = NewOMap[any]()
		}
		x := Variant{Name: name.(string), Title: JSString(FieldOr(v, "title", name)), Options: opts}
		if of, ok := Field(v, "of"); ok {
			x.HasOf = true
			if s, isString := of.(string); isString {
				x.Of = s
			} else {
				x.Of = "\x00" + JSString(of) // matches no variant's name
			}
		}
		r, rescore := Field(v, "rescore")
		if rescore {
			x.Rescore = JSString(r)
		}
		variants = append(variants, x)
		hasRescore = append(hasRescore, rescore)
	}
	names := map[string]bool{}
	for _, v := range variants {
		if names[v.Name] {
			return nil, fail(fmt.Sprintf("variant %s is declared twice", v.Name))
		}
		names[v.Name] = true
	}
	for i, v := range variants {
		if v.HasOf != hasRescore[i] {
			return nil, fail(fmt.Sprintf("variant %s: of and rescore go together", v.Name))
		}
		if !v.HasOf {
			continue
		}
		runs := false
		for _, w := range variants {
			if w.Name == v.Of && !w.HasOf {
				runs = true
			}
		}
		if !runs {
			return nil, fail(fmt.Sprintf("variant %s: of names no variant that runs", v.Name))
		}
	}
	return variants, nil
}

func loadCases(raw any, outcomes []string, fail func(string) error) ([]Case, error) {
	list, _ := Field(raw, "cases")
	xs, ok := list.([]any)
	if !ok || len(xs) == 0 {
		return nil, fail("cases must be a non-empty list")
	}
	ids := map[string]bool{}
	cases := make([]Case, 0, len(xs))
	for i, c := range xs {
		where := fmt.Sprintf("cases[%d]", i)
		if id, _ := Field(c, "id"); truthy(id) {
			where += " (" + JSString(id) + ")"
		}
		idv, _ := Field(c, "id")
		if !NonEmptyString(idv) {
			return nil, fail(where + " needs an id")
		}
		id := idv.(string)
		if ids[id] {
			return nil, fail(fmt.Sprintf("case %s is declared twice", id))
		}
		ids[id] = true
		inputRaw, _ := Field(c, "input")
		input, ok := Object(inputRaw)
		if !ok {
			return nil, fail(where + " needs an input")
		}
		e := FieldOr(c, "expect", nil)
		records := NewOMap[[]string]()
		if recs, ok := Object(FieldOr(e, "records", nil)); ok {
			for _, p := range recs.Keys() {
				r, _ := recs.Get(p)
				rel, ok := Strings(r)
				if s, isString := r.(string); isString {
					rel, ok = []string{s}, true
				}
				if !ok || len(rel) == 0 {
					return nil, fail(fmt.Sprintf("%s: expect.records.%s must be a relation or a list of them", where, p))
				}
				records.Set(p, rel)
			}
		}
		ignore, ok := Strings(FieldOr(e, "ignore", []any{}))
		if !ok {
			return nil, fail(where + ": expect.ignore must list record paths")
		}
		var outcome *string
		if o, present := Field(e, "outcome"); present {
			s, isString := o.(string)
			if !isString || !contains(outcomes, s) {
				return nil, fail(fmt.Sprintf("%s: expect.outcome %s is not in report.outcomes", where, JSString(o)))
			}
			outcome = &s
		} else if len(outcomes) > 0 {
			return nil, fail(where + ": expect.outcome is missing")
		}
		tags, ok := Object(FieldOr(c, "tags", nil))
		if !ok {
			tags = NewOMap[any]()
		}
		if ignore == nil {
			ignore = []string{}
		}
		cases = append(cases, Case{ID: id, Tags: tags, Input: input, Expect: Expect{Records: records, Ignore: ignore, Outcome: outcome}})
	}
	return cases, nil
}

// truthy is JavaScript's truthiness, for the values a case file holds.
func truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case string:
		return x != ""
	case bool:
		return x
	case int:
		return x != 0
	case float64:
		return x != 0
	}
	return true
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}
