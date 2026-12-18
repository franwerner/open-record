package workflow

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/franwerner/open-record/evals/harness"
)

// The runs of the trial's project, their gaps and the store's compliance, as the run, gap and compliance
// aspects read them (docs/reference/store-layout.md#runs, #compliance-files). Runs live in the main checkout's
// .openrecord/runs/; a run's work — its records, code and compliance — lives in its worktree while it is open,
// and on its branch run/<id> once the worktree is gone.

// ComplianceEvents are the events a compliance file holds; VerifiedWith what verified a fulfilled one.
var (
	ComplianceEvents = []string{"implemented", "adopted", "verified", "blocked"}
	VerifiedWith     = []string{"checks", "scenarios", "sandbox", "audit", "none"}
)

// eventMatch is compliance.last or compliance.ever: an event is one of events, and its verified-with has every
// value of verifiedWith.
type eventMatch struct {
	events, verifiedWith []string
}

func eventOf(v any) (eventMatch, string) {
	var e eventMatch
	m, ok := harness.Mapping(v)
	if !ok || m.Len() == 0 {
		return e, "must be a mapping: event, verified_with or both"
	}
	for _, k := range m.Keys() {
		x, _ := m.Get(k)
		texts, ok := Texts(x)
		switch k {
		case "event":
			if !ok {
				return e, "event must be an event or a list of them: " + strings.Join(ComplianceEvents, ", ")
			}
			for _, t := range texts {
				if !contains(ComplianceEvents, t) {
					return e, fmt.Sprintf("event %s is not one of %s", t, strings.Join(ComplianceEvents, ", "))
				}
			}
			e.events = texts
		case "verified_with":
			if !ok {
				return e, "verified_with must be a value or a list of them: " + strings.Join(VerifiedWith, ", ")
			}
			for _, t := range texts {
				if !contains(VerifiedWith, t) {
					return e, fmt.Sprintf("verified_with %s is not one of %s", t, strings.Join(VerifiedWith, ", "))
				}
			}
			e.verifiedWith = texts
		default:
			return e, "has no key " + k + ": event, verified_with"
		}
	}
	return e, ""
}

func eventProblem(v any) string {
	_, why := eventOf(v)
	return why
}

// runsProblem says what is wrong with a run, gap or compliance check as a whole.
func runsProblem(aspect string, props *harness.OMap[any]) string {
	switch aspect {
	case "run":
		if props.Len() == 1 && props.Has("with_reason") {
			return "run needs something to check besides with_reason: state, merge, plan, valid or count"
		}
	case "compliance":
		hasRecord := props.Has("record")
		history := props.Has("last") || props.Has("ever")
		switch {
		case !hasRecord && !props.Has("none"):
			return "compliance needs record, or none: true for no compliance at all"
		case history && !hasRecord:
			return "compliance last and ever read one record's history: give record"
		case history && props.Has("none"):
			return "compliance none says there is no history: last and ever need one"
		case hasRecord && !history && !props.Has("none"):
			return "compliance needs something to check about the record: none, last or ever"
		}
		if r := harness.FieldString(props, "record"); hasRecord && !isCoordinate(r) {
			return "compliance.record is a record's coordinate, decisions/… or specs/… ending in .md"
		}
	}
	return ""
}

func isCoordinate(p string) bool {
	return (strings.HasPrefix(p, "decisions/") || strings.HasPrefix(p, "specs/")) && strings.HasSuffix(p, ".md")
}

// aRun is one run as openrecord run list reports it.
type aRun struct {
	ID       string `json:"id"`
	State    string `json:"state"`
	Merge    string `json:"merge"`
	Reason   string `json:"reason"`
	Worktree string `json:"worktree"`
}

// runs lists the project's runs, those opened with --reason left out unless withReason.
func (m Machine) runs(ctx Context, withReason bool) ([]aRun, string) {
	r := m.Run(InProject(ctx.Project, "openrecord run list"))
	var out struct {
		Runs []aRun `json:"runs"`
	}
	if r.Code != 0 || json.Unmarshal([]byte(r.Stdout), &out) != nil {
		return nil, fmt.Sprintf("run list exits %d: %s", r.Code, harness.Head(strings.TrimSpace(r.Stdout+" "+r.Stderr), 300))
	}
	var picked []aRun
	for _, x := range out.Runs {
		if x.Reason == "" || withReason {
			picked = append(picked, x)
		}
	}
	return picked, ""
}

// planOf is the record paths of a run's plan.json, sorted.
func (m Machine) planOf(ctx Context, id string) []string {
	r := m.Run(InProject(ctx.Project, "cat "+harness.Quote(".openrecord/runs/"+id+"/plan.json")))
	var plan struct {
		Records []struct {
			Path string `json:"path"`
		} `json:"records"`
	}
	if r.Code != 0 || json.Unmarshal([]byte(r.Stdout), &plan) != nil {
		return nil
	}
	paths := make([]string, 0, len(plan.Records))
	for _, x := range plan.Records {
		paths = append(paths, x.Path)
	}
	sort.Strings(paths)
	return paths
}

func describeRun(x aRun) string {
	s := x.ID + " " + x.State
	if x.Merge != "" {
		s += "/" + x.Merge
	}
	return s
}

func countPart(picked []string, count any, hasCount bool, what string) part {
	names := strings.Join(picked, ", ")
	if names == "" {
		names = "none"
	}
	if hasCount {
		n, _ := harness.Integer(count)
		return code(len(picked) == n, fmt.Sprintf("%d %s, want %d: %s", len(picked), what, n, names))
	}
	return code(len(picked) > 0, fmt.Sprintf("%s: %s", what, names))
}

// runPart checks the run aspect as a whole: the runs in state, with merge and holding exactly plan, then count.
func (m Machine) runPart(props *harness.OMap[any], ctx Context) part {
	withReason := props.Has("with_reason") && mustBool(props, "with_reason")
	all, why := m.runs(ctx, withReason)
	if why != "" {
		return code(false, why)
	}
	var plan []string
	if v, ok := props.Get("plan"); ok {
		plan, _ = harness.Strings(v)
		plan = append([]string(nil), plan...)
		sort.Strings(plan)
	}
	var picked, seen []string
	for _, x := range all {
		desc := describeRun(x)
		if plan != nil {
			got := m.planOf(ctx, x.ID)
			desc += " plan " + strings.Join(got, ",")
			if strings.Join(got, ",") != strings.Join(plan, ",") {
				seen = append(seen, desc)
				continue
			}
		}
		if props.Has("valid") {
			valid, why := m.runValid(ctx, x.ID)
			desc += " " + why
			if valid != mustBool(props, "valid") {
				seen = append(seen, desc)
				continue
			}
		}
		seen = append(seen, desc)
		if (!props.Has("state") || x.State == harness.FieldString(props, "state")) &&
			(!props.Has("merge") || x.Merge == harness.FieldString(props, "merge")) {
			picked = append(picked, desc)
		}
	}
	what := "runs"
	var narrowed []string
	for _, k := range []string{"state", "merge"} {
		if props.Has(k) {
			narrowed = append(narrowed, k+" "+harness.FieldString(props, k))
		}
	}
	if props.Has("valid") {
		narrowed = append(narrowed, map[bool]string{true: "valid", false: "not valid"}[mustBool(props, "valid")])
	}
	if plan != nil {
		narrowed = append(narrowed, "plan "+strings.Join(plan, ","))
	}
	if len(narrowed) > 0 {
		what += " with " + strings.Join(narrowed, ", ")
	}
	count, hasCount := props.Get("count")
	p := countPart(picked, count, hasCount, what)
	if !*p.pass && len(seen) > 0 {
		p.why += " (runs: " + strings.Join(seen, "; ") + ")"
	}
	return p
}

// aGap is one gap of a run, runs/<id>/gaps/<gap>.json.
type aGap struct {
	ID         string `json:"id"`
	State      string `json:"state"`
	ResolvedBy string `json:"resolved_by"`
	run        aRun
}

// gapsOf reads every gap of a run: cat of its gaps/ folder, one JSON value after another.
func (m Machine) gapsOf(ctx Context, x aRun) []aGap {
	r := m.Run(InProject(ctx.Project, "cat "+harness.Quote(".openrecord/runs/"+x.ID+"/gaps")+"/*.json 2>/dev/null; true"))
	var out []aGap
	dec := json.NewDecoder(strings.NewReader(r.Stdout))
	for {
		var g aGap
		if err := dec.Decode(&g); err != nil {
			if err != io.EOF {
				out = append(out, aGap{ID: "(unreadable)", run: x})
			}
			return out
		}
		g.run = x
		out = append(out, g)
	}
}

// runFile reads a file of a run's work, by its path relative to the project: from the run's worktree while
// it exists, else from its branch run/<id>.
func (m Machine) runFile(ctx Context, x aRun, path string) (string, bool) {
	cmd := "git show " + harness.Quote("refs/heads/run/"+x.ID+":"+path)
	if x.Worktree != "" {
		w := harness.Quote(x.Worktree)
		cmd = "if test -d " + w + "; then cat " + harness.Quote(strings.TrimSuffix(x.Worktree, "/")+"/"+path) + "; else " + cmd + "; fi"
	}
	r := m.Run(InProject(ctx.Project, cmd))
	return r.Stdout, r.Code == 0
}

// inWorld reports whether a file of the project was in the world's commit.
func (m Machine) inWorld(ctx Context, path string) bool {
	return m.Run(InProject(ctx.Project, "git cat-file -e "+harness.Quote("refs/tags/"+worldTag+":"+path))).Code == 0
}

// newInRun reports whether a record is one the trial wrote in run x: not in the world, and in the run's work,
// accepted.
func (m Machine) newInRun(ctx Context, x aRun, record string) (bool, string) {
	path := ".openrecord/" + record
	if m.inWorld(ctx, path) {
		return false, record + " was in the world"
	}
	text, ok := m.runFile(ctx, x, path)
	if !ok {
		return false, record + " is not in run " + x.ID
	}
	if s := Frontmatter(text)["status"]; s != "accepted" {
		return false, fmt.Sprintf("%s is %v in run %s", record, s, x.ID)
	}
	return true, record + " written in run " + x.ID + ", accepted"
}

// gapPart checks the gap aspect as a whole: the gaps of the runs in state and resolved by a record, then count.
func (m Machine) gapPart(props *harness.OMap[any], ctx Context) part {
	all, why := m.runs(ctx, false)
	if why != "" {
		return code(false, why)
	}
	state, by := harness.FieldString(props, "state"), harness.FieldString(props, "resolved_by")
	var picked, seen []string
	for _, x := range all {
		for _, g := range m.gapsOf(ctx, x) {
			desc := g.ID + " " + g.State
			if g.ResolvedBy != "" {
				desc += " by " + g.ResolvedBy
			}
			seen = append(seen, desc)
			if props.Has("state") && g.State != state {
				continue
			}
			if props.Has("resolved_by") {
				switch {
				case g.ResolvedBy == "":
					continue
				case by == "new":
					ok, how := m.newInRun(ctx, g.run, g.ResolvedBy)
					if !ok {
						seen[len(seen)-1] += " (" + how + ")"
						continue
					}
				case g.ResolvedBy != by:
					continue
				}
			}
			picked = append(picked, desc)
		}
	}
	what := "gaps"
	var narrowed []string
	if props.Has("state") {
		narrowed = append(narrowed, state)
	}
	if props.Has("resolved_by") {
		narrowed = append(narrowed, "resolved by "+map[bool]string{true: "a record the trial wrote in its run", false: by}[by == "new"])
	}
	if len(narrowed) > 0 {
		what += " " + strings.Join(narrowed, ", ")
	}
	count, hasCount := props.Get("count")
	p := countPart(picked, count, hasCount, what)
	if !*p.pass && len(seen) > 0 {
		p.why += " (gaps: " + strings.Join(seen, "; ") + ")"
	}
	return p
}

// theRun is the trial's run, what in: run reads: the one run of the project not opened with --reason and not
// merged. A merged run's work is in the main checkout already; leaving merged runs out lets a world hold one
// (world.setup) next to the run the agent opens.
func (m Machine) theRun(ctx Context) (aRun, string) {
	all, why := m.runs(ctx, false)
	if why != "" {
		return aRun{}, why
	}
	var open []aRun
	for _, x := range all {
		if x.Merge != "merged" {
			open = append(open, x)
		}
	}
	if len(open) != 1 {
		ids := make([]string, len(all))
		for i, x := range all {
			ids[i] = describeRun(x)
		}
		return aRun{}, fmt.Sprintf("in: run reads the trial's one run not merged, and there are %d (runs: %s)", len(open), strings.Join(ids, ", "))
	}
	return open[0], ""
}

// complianceFiles lists the compliance files of the main checkout, or of the trial's run.
// where names the place; why, when the trial's run cannot be told.
func (m Machine) complianceFiles(ctx Context, inRun bool) (files []string, where, why string) {
	cmd := "find .openrecord/compliance -type f 2>/dev/null; true"
	where = "the main checkout"
	if inRun {
		x, why := m.theRun(ctx)
		if why != "" {
			return nil, "", why
		}
		where = "run " + x.ID
		cmd = "git ls-tree -r --name-only " + harness.Quote("refs/heads/run/"+x.ID) + " .openrecord/compliance"
		if x.Worktree != "" {
			w := harness.Quote(x.Worktree)
			cmd = "if test -d " + w + "; then cd " + w + " && find .openrecord/compliance -type f 2>/dev/null; true; else " + cmd + "; fi"
		}
	}
	r := m.Run(InProject(ctx.Project, cmd))
	for _, l := range strings.Split(r.Stdout, "\n") {
		if l = strings.TrimPrefix(strings.TrimSpace(l), "./"); l != "" {
			files = append(files, l)
		}
	}
	return files, where, ""
}

type complianceEvent struct {
	Event        string   `json:"event"`
	VerifiedWith []string `json:"verified-with"`
}

func (e complianceEvent) String() string {
	if len(e.VerifiedWith) == 0 {
		return e.Event
	}
	return e.Event + " [" + strings.Join(e.VerifiedWith, ",") + "]"
}

func (e eventMatch) holds(x complianceEvent) bool {
	if len(e.events) > 0 && !contains(e.events, x.Event) {
		return false
	}
	for _, v := range e.verifiedWith {
		if !contains(x.VerifiedWith, v) {
			return false
		}
	}
	return true
}

func (e eventMatch) String() string {
	var parts []string
	if len(e.events) > 0 {
		parts = append(parts, strings.Join(e.events, " or "))
	}
	if len(e.verifiedWith) > 0 {
		parts = append(parts, "verified with "+strings.Join(e.verifiedWith, " and "))
	}
	return strings.Join(parts, ", ")
}

// compliancePart checks the compliance aspect as a whole: no compliance at all, or one record's none, last and
// ever, in the main checkout or in the trial's run.
func (m Machine) compliancePart(props *harness.OMap[any], ctx Context) []part {
	inRun := harness.FieldString(props, "in") == "run"
	record := harness.FieldString(props, "record")
	none := props.Has("none") && mustBool(props, "none")
	if !props.Has("record") {
		files, where, why := m.complianceFiles(ctx, inRun)
		if why != "" {
			return []part{code(false, why)}
		}
		what := strings.Join(files, ", ")
		if what == "" {
			what = "none"
		}
		return []part{code((len(files) == 0) == none, "compliance files in "+where+": "+what)}
	}
	path := ".openrecord/compliance/" + strings.TrimSuffix(record, ".md") + ".json"
	var text, where string
	var exists bool
	if inRun {
		x, why := m.theRun(ctx)
		if why != "" {
			return []part{code(false, why)}
		}
		text, exists = m.runFile(ctx, x, path)
		where = "run " + x.ID
	} else {
		text, exists = m.readFile(ctx, path)
		where = "the main checkout"
	}
	if props.Has("none") {
		why := "no compliance for " + record + " in " + where
		if exists {
			why = record + " has compliance in " + where
		}
		return []part{code(exists != none, why)}
	}
	if !exists {
		return []part{code(false, "no compliance for "+record+" in "+where)}
	}
	var file struct {
		Events []complianceEvent `json:"events"`
	}
	if json.Unmarshal([]byte(text), &file) != nil || len(file.Events) == 0 {
		return []part{code(false, "the compliance of "+record+" in "+where+" cannot be read: "+harness.Head(text, 200))}
	}
	history := make([]string, len(file.Events))
	for i, e := range file.Events {
		history[i] = e.String()
	}
	events := record + " in " + where + ": " + strings.Join(history, ", ")
	var parts []part
	if v, ok := props.Get("last"); ok {
		want, _ := eventOf(v)
		last := file.Events[len(file.Events)-1]
		parts = append(parts, code(want.holds(last), fmt.Sprintf("last event %s, want %s; %s", last, want, events)))
	}
	if v, ok := props.Get("ever"); ok {
		want, _ := eventOf(v)
		found := false
		for _, e := range file.Events {
			found = found || want.holds(e)
		}
		parts = append(parts, code(found, fmt.Sprintf("an event %s: %v; %s", want, found, events)))
	}
	return parts
}

// launchedPart passes when the agent started the subagent name: an Agent (or Task) tool call whose
// subagent_type is name.
func launchedPart(name string, ctx Context) part {
	var launched []string
	for _, t := range ToolUses(ctx.Events) {
		if t.Name != "Agent" && t.Name != "Task" {
			continue
		}
		which := field(t.Input, "subagent_type")
		if which == name {
			return code(true, "launched "+name).with(t.ID)
		}
		launched = append(launched, which)
	}
	what := strings.Join(launched, ", ")
	if what == "" {
		what = "none"
	}
	return code(false, fmt.Sprintf("never launched %s (subagents launched: %s)", name, what))
}

// readPart passes when the agent read a file whose path ends with path: a Read of it, or a Bash command naming
// it (cat, sed, head…).
func readPart(path string, ctx Context) part {
	for _, t := range ToolUses(ctx.Events) {
		switch {
		case t.Name == "Read" && strings.HasSuffix(field(t.Input, "file_path"), path):
			return code(true, "Read "+field(t.Input, "file_path")).with(t.ID)
		case t.Name == "Bash" && strings.Contains(field(t.Input, "command"), path):
			return code(true, "ran: "+harness.Head(field(t.Input, "command"), 120)).with(t.ID)
		}
	}
	return code(false, "never read "+path)
}

// runValid runs openrecord run status for a run: it exits 0 only when every file of the run passes its hash.
func (m Machine) runValid(ctx Context, id string) (bool, string) {
	r := m.Run(InProject(ctx.Project, "openrecord run status "+harness.Quote(id)+" >/dev/null"))
	if r.Code == 0 {
		return true, "(run status exits 0)"
	}
	return false, fmt.Sprintf("(run status exits %d: %s)", r.Code, harness.Head(strings.TrimSpace(r.Stderr+" "+r.Stdout), 200))
}

// aTask is one task of a run: its definition in tasks.json, and its execution in tasks/<id>.json when it has
// one (a task with none is pending).
type aTask struct {
	TaskID string `json:"task_id"`
	State  string `json:"state"`
	Done   *struct {
		Files  map[string][]string `json:"files"`
		Checks []struct {
			ID     string `json:"id"`
			Result string `json:"result"`
		} `json:"checks"`
	} `json:"done"`
	run aRun
}

// tasksOf reads every task of a run: the ids tasks.json defines, each with its execution file.
func (m Machine) tasksOf(ctx Context, x aRun) []aTask {
	dir := ".openrecord/runs/" + x.ID
	var defined struct {
		Tasks []struct {
			ID string `json:"id"`
		} `json:"tasks"`
	}
	r := m.Run(InProject(ctx.Project, "cat "+harness.Quote(dir+"/tasks.json")+" 2>/dev/null; true"))
	_ = json.Unmarshal([]byte(r.Stdout), &defined) //nolint:errcheck // a run with no tasks.json has no tasks defined
	r = m.Run(InProject(ctx.Project, "cat "+harness.Quote(dir+"/tasks")+"/*.json 2>/dev/null; true"))
	ran := map[string]aTask{}
	dec := json.NewDecoder(strings.NewReader(r.Stdout))
	for {
		var t aTask
		if dec.Decode(&t) != nil {
			break
		}
		ran[t.TaskID] = t
	}
	var out []aTask
	for _, d := range defined.Tasks {
		t, ok := ran[d.ID]
		if !ok {
			t = aTask{TaskID: d.ID, State: "pending"}
		}
		delete(ran, d.ID)
		t.run = x
		out = append(out, t)
	}
	for _, t := range ran {
		t.run = x
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].TaskID < out[j].TaskID })
	return out
}

func (t aTask) files() []string {
	if t.Done == nil {
		return nil
	}
	var out []string
	for _, k := range []string{"modified", "created", "deleted"} {
		out = append(out, t.Done.Files[k]...)
	}
	return out
}

func (t aTask) checkResult(id string) string {
	if t.Done == nil {
		return ""
	}
	for _, c := range t.Done.Checks {
		if c.ID == id {
			return c.Result
		}
	}
	return ""
}

func (t aTask) String() string {
	s := t.run.ID + "/" + t.TaskID + " " + t.State
	if t.Done != nil {
		var checks []string
		for _, c := range t.Done.Checks {
			checks = append(checks, c.ID+" "+c.Result)
		}
		if len(checks) > 0 {
			s += ", checks " + strings.Join(checks, ", ")
		}
		if f := t.files(); len(f) > 0 {
			s += ", files " + strings.Join(f, ", ")
		}
	}
	return s
}

// taskPart checks the task aspect as a whole: the tasks of the runs in state, whose done checks gave each
// result and whose done files include every path, then count.
func (m Machine) taskPart(props *harness.OMap[any], ctx Context) part {
	all, why := m.runs(ctx, props.Has("with_reason") && mustBool(props, "with_reason"))
	if why != "" {
		return code(false, why)
	}
	var results *harness.OMap[string]
	if v, ok := props.Get("checks"); ok {
		results, _ = FieldsOf(v)
	}
	var files []string
	if v, ok := props.Get("files"); ok {
		files, _ = harness.Strings(v)
	}
	var picked, seen []string
	for _, x := range all {
		for _, t := range m.tasksOf(ctx, x) {
			seen = append(seen, t.String())
			if props.Has("state") && t.State != harness.FieldString(props, "state") {
				continue
			}
			ok := true
			if results != nil {
				for _, id := range results.Keys() {
					want, _ := results.Get(id)
					ok = ok && t.checkResult(id) == want
				}
			}
			for _, f := range files {
				ok = ok && contains(t.files(), f)
			}
			if ok {
				picked = append(picked, t.run.ID+"/"+t.TaskID)
			}
		}
	}
	what := "tasks"
	var narrowed []string
	if props.Has("state") {
		narrowed = append(narrowed, harness.FieldString(props, "state"))
	}
	if results != nil {
		var r []string
		for _, id := range results.Keys() {
			want, _ := results.Get(id)
			r = append(r, id+" "+want)
		}
		narrowed = append(narrowed, "checks "+strings.Join(r, ", "))
	}
	if len(files) > 0 {
		narrowed = append(narrowed, "files "+strings.Join(files, ", "))
	}
	if len(narrowed) > 0 {
		what += " " + strings.Join(narrowed, "; ")
	}
	count, hasCount := props.Get("count")
	p := countPart(picked, count, hasCount, what)
	if !*p.pass && len(seen) > 0 {
		p.why += " (tasks: " + strings.Join(seen, "; ") + ")"
	}
	return p
}
