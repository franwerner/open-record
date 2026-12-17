package flows

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"unicode/utf8"

	"github.com/franwerner/open-record/evals/harness"
)

// draft-review: a reviewer session compares the draft of a record with the records already in scope, as
// task 33 measured it (frozen). One Sonnet session per draft, no tools. Its input is
// {store, kind: decision|spec, folder, draft: {title, description, body}}.
//
// Options: scope "folder" (only the records filed in input.folder) or "component" (the whole component);
// model (default claude-sonnet-5-5). A scope over fullChars characters is first cut by path, title and
// description, then what is left is judged in full.
//
// Relations: covers, edit, clash. Outcome: "new" when no record covers or edits the draft, "covered" when
// one covers it, "edit" otherwise.

const fullChars = 120000

const draftSystem = "You compare the draft of one project record with the records the project already has. Do exactly the step asked, and answer only with the JSON it asks for."

const pickPrompt = `From each record's path, title and description, pick every record that may (a) answer the same question as the draft, whatever its answer and whatever kind or folder it is in, or (b) state something that would be false if the draft were accepted. Sharing a topic is not enough. When unsure, pick it. Answer {"pick":[numbers]}.

THE DRAFT
`

const judgePrompt = `Here are records in full. For each one, in order and skipping none, write first the question the record as a whole decides or describes ("about", at most 12 words), then why it relates or not ("why", at most 20 words), then one relation with the draft:
- "covers": what the record is about is what the draft is about, and it already says everything that matters in the draft.
- "edit": what the record is about is what the draft is about, but the draft gives another answer or adds something to it: what the draft says belongs inside this record, as an update of it.
- "clash": the record is about something else, but a statement in it would be false if the draft were accepted. A difference both can hold with is not a clash.
- "no": none of these. A record about something else that mentions the draft's subject in a line or an edge case, agreeing with it, is "no": the draft would still be a record of its own. So is a list or a lifecycle with one entry on it.
Answer {"records":[{"n","about","why","relation"}]}.
`

var relations = map[string]bool{"covers": true, "edit": true, "clash": true, "no": true}

// home are the relations that say the draft belongs in a record.
var home = map[string]bool{"covers": true, "edit": true}

type draftReview struct{}

// outcome is the verdict the relations add up to.
func outcome(records *harness.OMap[harness.Relation]) string {
	found, covers := false, false
	for _, p := range records.Keys() {
		r, _ := records.Get(p)
		if home[r.Relation] {
			found = true
			covers = covers || r.Relation == "covers"
		}
	}
	switch {
	case !found:
		return "new"
	case covers:
		return "covered"
	}
	return "edit"
}

func scope(c *harness.Case, b *harness.Benchmark, options *harness.OMap[any]) ([]harness.Rec, error) {
	store := harness.FieldString(c.Input, "store")
	component, _ := b.Stores.Get(store)
	all, err := harness.FixtureRecords(store, harness.JSString(component))
	if err != nil {
		return nil, err
	}
	sc, present := options.Get("scope")
	switch sc {
	case "component":
		return all, nil
	case "folder":
		folder := harness.FieldString(c.Input, "folder")
		var out []harness.Rec
		for _, r := range all {
			if harness.Group(r.Path) == folder {
				out = append(out, r)
			}
		}
		return out, nil
	}
	shown := harness.Undefined
	if present {
		b, _ := json.Marshal(sc)
		shown = string(b)
	}
	return nil, fmt.Errorf("draft-review: options.scope must be folder or component, not %s", shown)
}

func (draftReview) Run(c *harness.Case, b *harness.Benchmark, options *harness.OMap[any], open harness.Open) (harness.Answer, error) {
	rs, err := scope(c, b, options)
	if err != nil {
		return harness.Answer{}, err
	}
	inScope := len(rs)
	model := "claude-sonnet-5-5"
	if m, ok := options.Get("model"); ok && m != nil {
		model = harness.JSString(m)
	}
	s := open(harness.SessionOptions{System: draftSystem, Model: model})
	draft, _ := c.Input.Get("draft")
	d := harness.DraftText(harness.Draft{
		Title: harness.FieldString(draft, "title"), Description: harness.FieldString(draft, "description"), Body: harness.FieldString(draft, "body"),
	})
	told := false
	if utf8.RuneCountInString(harness.Full(rs)) > fullChars {
		var pick []int
		err := s.Ask(pickPrompt+d+"\nRECORDS\n"+harness.Lines(rs), func(a map[string]any) error {
			xs, ok := a["pick"].([]any)
			seen := map[int]bool{}
			pick = nil
			for _, x := range xs {
				n, isInt := harness.Integer(x)
				if _, isNum := x.(float64); !isInt || !isNum || n < 1 || n > len(rs) {
					ok = false
					break
				}
				if !seen[n] {
					seen[n] = true
					pick = append(pick, n)
				}
			}
			if !ok {
				return errors.New("pick numbers out of range")
			}
			sort.Ints(pick)
			return nil
		})
		if err != nil {
			return harness.Answer{}, err
		}
		picked := make([]harness.Rec, len(pick))
		for i, n := range pick {
			picked[i] = rs[n-1]
		}
		rs = picked
		told = true
	}
	records := harness.NewOMap[harness.Relation]()
	if len(rs) > 0 {
		prompt := judgePrompt
		if !told {
			prompt += "\nTHE DRAFT\n" + d
		}
		err := s.Ask(prompt+"\nRECORDS\n"+harness.Full(rs), func(a map[string]any) error {
			got, err := judged(a, rs)
			if err != nil {
				return err
			}
			records = got
			return nil
		})
		if err != nil {
			return harness.Answer{}, err
		}
	}
	meta := harness.NewOMap[float64]()
	meta.Set("scope", float64(inScope))
	meta.Set("read in full", float64(len(rs)))
	o := outcome(records)
	return harness.Answer{Records: records, Outcome: &o, Meta: meta}, nil
}

// judged checks the judging step's answer and returns the records it relates to the draft.
func judged(a map[string]any, rs []harness.Rec) (*harness.OMap[harness.Relation], error) {
	xs, ok := a["records"].([]any)
	if !ok {
		return nil, errors.New("no records list")
	}
	ns := make([]float64, 0, len(xs))
	for _, x := range xs {
		n, _ := harness.Field(objectOf(x), "n")
		f, isNum := n.(float64)
		if !isNum {
			f = -1
		}
		ns = append(ns, f)
	}
	sort.Float64s(ns)
	if len(ns) != len(rs) {
		return nil, errors.New("every record exactly once")
	}
	for i, n := range ns {
		if n != float64(i+1) {
			return nil, errors.New("every record exactly once")
		}
	}
	for _, x := range xs {
		r, _ := harness.Field(objectOf(x), "relation")
		s, _ := r.(string)
		if !relations[s] {
			return nil, errors.New("relation not covers, edit, clash or no")
		}
	}
	out := harness.NewOMap[harness.Relation]()
	for _, x := range xs {
		o := objectOf(x)
		rel, _ := harness.Field(o, "relation")
		if rel == "no" {
			continue
		}
		n, _ := harness.Field(o, "n")
		why := ""
		if w, ok := harness.Field(o, "why"); ok && w != nil {
			why = harness.JSString(w)
		}
		out.Set(rs[int(n.(float64))-1].Path, harness.Relation{Relation: rel.(string), Why: &why})
	}
	return out, nil
}

// objectOf turns a JSON object into a harness object, so harness.Field reads it.
func objectOf(x any) any {
	m, ok := x.(map[string]any)
	if !ok {
		return x
	}
	o := harness.NewOMap[any]()
	for k, v := range m {
		o.Set(k, v)
	}
	return o
}

// Rescore is the flow's rescoring rules.
func (draftReview) Rescore(name string) (harness.Rescore, bool) {
	if name == "same-type" {
		return sameType, true
	}
	return nil, false
}

// sameType keeps a covers or edit relation only on a record of the draft's own type — any decision for a
// decision, a spec of the folder the draft is filed in for a spec — and drops the others: the recount
// task 33 found looking at both halves, still to confirm with new cases.
func sameType(a harness.Answer, c *harness.Case, _ *harness.Benchmark) (harness.Answer, error) {
	own := harness.FieldString(c.Input, "folder")
	if k, _ := c.Input.Get("kind"); k == "decision" {
		own = "decisions"
	}
	kindOf := func(p string) string {
		if len(p) >= len("decisions/") && p[:len("decisions/")] == "decisions/" {
			return "decisions"
		}
		return harness.Group(p)
	}
	records := harness.NewOMap[harness.Relation]()
	for _, p := range a.Records.Keys() {
		r, _ := a.Records.Get(p)
		if home[r.Relation] && kindOf(p) != own {
			continue
		}
		records.Set(p, r)
	}
	o := outcome(records)
	a.Records, a.Outcome = records, &o
	return a, nil
}
