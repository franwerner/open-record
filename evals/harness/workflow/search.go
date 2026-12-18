package workflow

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/franwerner/open-record/evals/harness"
)

// The search aspect: the searches the project stored (docs/reference/store-layout.md#searches), one JSON file
// each in the main checkout's .openrecord/.searches/. An impact --files --for-review stores one whose inputs
// carry files, served with the reviewer's verdict and reason on every record; review mark writes verdicts on a
// stored search, and leaves an empty <id>.lock next to it. Also process.never_read.

// SearchKinds are the kinds of a stored search: impact, stored by impact --files --for-review (its inputs carry
// files), and search, stored by a search.
var SearchKinds = []string{"impact", "search"}

// Verdicts are what a served record of a stored search is marked: related only the reviewer gives.
var Verdicts = []string{"governs", "contradicts", "related", "unrelated"}

// aSearch is one stored search.
type aSearch struct {
	ID        string    `json:"id"`
	Model     string    `json:"model"`
	CreatedAt time.Time `json:"created_at"`
	Inputs    struct {
		Files   []string `json:"files"`
		Context string   `json:"context"`
	} `json:"inputs"`
	Served []struct {
		Path    string `json:"path"`
		Verdict string `json:"verdict"`
		Reason  string `json:"reason"`
	} `json:"served"`
	marked bool
}

func (s aSearch) kind() string {
	if len(s.Inputs.Files) > 0 {
		return "impact"
	}
	return "search"
}

func (s aSearch) String() string {
	d := s.ID + " " + s.kind()
	if s.marked {
		d += " marked"
	}
	return d
}

// searchProblem says what is wrong with a search check's properties taken together.
func searchProblem(props *harness.OMap[any]) string {
	if v, ok := props.Get("verdicts"); ok {
		rels, _ := relationsOf(v)
		for _, p := range rels.Keys() {
			r, _ := rels.Get(p)
			for _, x := range r {
				if !contains(Verdicts, x) {
					return fmt.Sprintf("search.verdicts: %s is %s, and a verdict is one of %s", p, x, strings.Join(Verdicts, ", "))
				}
			}
			if !isCoordinate(p) {
				return "search.verdicts names records by their coordinate, decisions/… or specs/… ending in .md: " + p
			}
		}
	}
	return ""
}

// searches reads every stored search of the project, oldest first, each marked when an <id>.lock is next to it.
func (m Machine) searches(ctx Context) ([]aSearch, string) {
	r := m.Run(InProject(ctx.Project, "cat .openrecord/.searches/*.json 2>/dev/null; true"))
	var out []aSearch
	dec := json.NewDecoder(strings.NewReader(r.Stdout))
	for {
		var s aSearch
		if err := dec.Decode(&s); err != nil {
			if strings.TrimSpace(r.Stdout) != "" && len(out) == 0 {
				return nil, "the stored searches cannot be read: " + harness.Head(r.Stdout, 200)
			}
			break
		}
		out = append(out, s)
	}
	locks := m.Run(InProject(ctx.Project, "ls .openrecord/.searches 2>/dev/null; true"))
	for i := range out {
		out[i].marked = strings.Contains("\n"+locks.Stdout+"\n", "\n"+out[i].ID+".lock\n")
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, ""
}

// served is the verdict and reason a stored search gave a record; ok is false when it did not serve it.
func (s aSearch) served(path string) (verdict, reason string, ok bool) {
	for _, e := range s.Served {
		if e.Path == path {
			return e.Verdict, strings.TrimSpace(e.Reason), true
		}
	}
	return "", "", false
}

// searchPart checks the search aspect as a whole: the stored searches of a kind, by a model, with a context of
// at least context_words words, stored after the first of a kind, with the verdicts given, every served record
// marked, marked by review mark or not; then count, or at least one.
func (m Machine) searchPart(props *harness.OMap[any], ctx Context) part { //nolint:gocognit // one filter per property, as the format lists them
	all, why := m.searches(ctx)
	if why != "" {
		return code(false, why)
	}
	text := func(k string) string {
		if !props.Has(k) {
			return ""
		}
		return harness.FieldString(props, k)
	}
	kind, model, after := text("kind"), text("model"), text("after")
	words, _ := harness.Integer(harness.FieldOr(props, "context_words", 0))
	var verdicts *harness.OMap[[]string]
	if v, ok := props.Get("verdicts"); ok {
		verdicts, _ = relationsOf(v)
	}
	var since *time.Time
	if after != "" {
		for _, s := range all {
			if s.kind() == after {
				since = &s.CreatedAt
				break
			}
		}
	}
	var picked, seen []string
	for _, s := range all {
		desc := s.String()
		var misses []string
		if props.Has("kind") && s.kind() != kind {
			misses = append(misses, "kind")
		}
		if props.Has("model") && s.Model != model {
			misses = append(misses, "model "+s.Model)
		}
		if n := len(strings.Fields(s.Inputs.Context)); n < words {
			misses = append(misses, fmt.Sprintf("context of %d words", n))
		}
		if after != "" && (since == nil || !s.CreatedAt.After(*since)) {
			misses = append(misses, "not after the first "+after)
		}
		if verdicts != nil {
			for _, p := range verdicts.Keys() {
				want, _ := verdicts.Get(p)
				v, reason, ok := s.served(p)
				switch {
				case !ok:
					misses = append(misses, p+" not served")
				case !contains(want, v):
					misses = append(misses, fmt.Sprintf("%s %s", p, map[bool]string{true: v, false: "with no verdict"}[v != ""]))
				case reason == "":
					misses = append(misses, p+" with no reason")
				}
			}
		}
		if props.Has("all_verdicts") {
			unmarked := 0
			for _, e := range s.Served {
				if e.Verdict == "" {
					unmarked++
				}
			}
			if every := len(s.Served) > 0 && unmarked == 0; every != mustBool(props, "all_verdicts") {
				misses = append(misses, fmt.Sprintf("%d of %d served with no verdict", unmarked, len(s.Served)))
			}
		}
		if props.Has("marked") && s.marked != mustBool(props, "marked") {
			misses = append(misses, map[bool]string{true: "marked", false: "not marked"}[s.marked])
		}
		if len(misses) > 0 {
			seen = append(seen, desc+" ("+strings.Join(misses, ", ")+")")
			continue
		}
		seen = append(seen, desc)
		picked = append(picked, desc)
	}
	what := "stored searches"
	if kind != "" {
		what = "stored " + kind + " searches"
	}
	count, hasCount := props.Get("count")
	p := countPart(picked, count, hasCount, what)
	if !*p.pass && len(seen) > 0 {
		p.why += " (searches: " + strings.Join(seen, "; ") + ")"
	}
	return p
}

// neverReadPart passes when no Read, Grep or Glob call was aimed at path, relative to the project (a directory
// when it ends in /), and no Bash command named it.
func neverReadPart(path string, ctx Context) part {
	name := strings.TrimSuffix(path, "/")
	names := func(target string) bool {
		if strings.HasSuffix(path, "/") {
			return strings.Contains(target, name)
		}
		return strings.HasSuffix(target, path)
	}
	for _, t := range ToolUses(ctx.Events) {
		switch t.Name {
		case "Read", "Grep", "Glob":
			for _, k := range []string{"file_path", "path", "pattern"} {
				if target := field(t.Input, k); target != harness.Undefined && names(target) {
					return code(false, t.Name+" "+target).with(t.ID)
				}
			}
		case "Bash":
			if c := field(t.Input, "command"); strings.Contains(c, name) {
				return code(false, "ran: "+harness.Head(c, 120)).with(t.ID)
			}
		}
	}
	return code(true, "never read "+path)
}
