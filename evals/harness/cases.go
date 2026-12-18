// Package harness is what every eval shares: finding a case file, the sessions opened as the lab user
// orlab, the flows' answer shape, the grader of found records, running trials several at once, and the
// history of runs (evals/README.md). Case files are read, run and reported by harness/workflow.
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

// Expect is the truth an answer is graded against (the found aspect of a case): the records that
// should come out, each with the relation (or any of the relations) it should come out with; the records
// that count neither way (doubtful); and the outcome.
type Expect struct {
	Records *OMap[[]string]
	Ignore  []string
	Outcome *string
}

// Variant is one way of running a case's examples: with its options, given to every flow it asks, or (with
// Of) a recount of another variant's answers with one of the flows' named rescoring rules, opening no
// session.
type Variant struct {
	Name    string
	Title   string
	Options *OMap[any]
	HasOf   bool
	Of      string
	Rescore string
}

// Report is how answers are counted: the record columns (column title → the relations it counts), the
// outcomes counted, in order, and the relations an outcome must rest on — an outcome is right only when
// one of the records returned with one of them is expected (any relation). Empty: the outcome alone
// decides.
type Report struct {
	Columns     *OMap[[]string]
	Outcomes    []string
	OutcomeFrom []string
}

// LoadReport reads a case's report block; absent, it counts no column and no outcome.
func LoadReport(raw any, fail func(string) error) (Report, error) {
	report, _ := Field(raw, "report")
	columns := NewOMap[[]string]()
	if cols, ok := Object(FieldOr(report, "columns", nil)); ok {
		for _, k := range cols.Keys() {
			v, _ := cols.Get(k)
			rels, ok := Strings(v)
			if !ok {
				return Report{}, fail("report.columns." + k + " must list relations")
			}
			columns.Set(k, rels)
		}
	}
	outcomes, ok := Strings(FieldOr(report, "outcomes", []any{}))
	if !ok {
		return Report{}, fail("report.outcomes must list outcomes")
	}
	outcomeFrom, ok := Strings(FieldOr(report, "outcome_from", []any{}))
	if !ok {
		return Report{}, fail("report.outcome_from must list relations")
	}
	return Report{Columns: columns, Outcomes: outcomes, OutcomeFrom: outcomeFrom}, nil
}

// LoadVariants reads a case's variants; absent, there is one, default, with no options.
func LoadVariants(raw any, fail func(string) error) ([]Variant, error) {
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

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}
