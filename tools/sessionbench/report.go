package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

// stats are the measures of a group of sessions; failed sessions count as
// not found and are left out of the per-session averages.
type stats struct {
	Level    string  `json:"level"`
	Sessions int     `json:"sessions"`
	Failed   int     `json:"failed"`
	Found    float64 `json:"found"`
	Paths    float64 `json:"paths_per_session"`
	Extra    float64 `json:"extra_per_session"`
	Searches float64 `json:"searches_per_session"`
	NoSearch int     `json:"sessions_without_search"`
	Turns    float64 `json:"turns_per_session"`
	MedianS  float64 `json:"median_seconds"`
	CostUSD  float64 `json:"cost_usd"`
	// Commands is each openrecord subcommand's runs per session.
	Commands map[string]float64 `json:"commands_per_session,omitempty"`
	// StoreAccess is calls per session that touched .openrecord/ without an
	// openrecord command; WithStoreAccess, the sessions with at least one.
	StoreAccess     float64 `json:"store_accesses_per_session"`
	WithStoreAccess int     `json:"sessions_with_store_access"`
	SubagentCalls   float64 `json:"subagent_calls_per_session"`
	Denied          int     `json:"denied_calls"`
	// Skills is how many sessions loaded each skill.
	Skills map[string]int `json:"skills,omitempty"`
}

type summary struct {
	Model   string  `json:"model"`
	CostUSD float64 `json:"cost_usd"`
	All     stats   `json:"all"`
	Levels  []stats `json:"levels"`
	// Models is each model's use summed over every session, and All the
	// sum of them, with the cost the sessions reported.
	Models []modelTotal `json:"models,omitempty"`
}

// modelTotal is one model's use over a run, divided per call and per task
// done. A per-call or per-task figure is null when there is nothing to
// divide by.
type modelTotal struct {
	Model string `json:"model"`
	modelUse
	TasksDone     int      `json:"tasks_done"`
	RereadPerCall *float64 `json:"context_reread_per_call"`
	CostPerTask   *float64 `json:"cost_per_task_done_usd"`
}

// costByModel sums each model's use over the sessions, sorted by model,
// after an "all" row whose cost is what the sessions reported.
func costByModel(results []result) []modelTotal {
	all := modelTotal{Model: "all"}
	byModel := map[string]*modelTotal{}
	for _, r := range results {
		all.TasksDone += r.TasksDone
		all.CostUSD += r.CostUSD
		for m, u := range r.Models {
			t := byModel[m]
			if t == nil {
				t = &modelTotal{Model: m}
				byModel[m] = t
			}
			t.Calls += u.Calls
			t.InputTok += u.InputTok
			t.CacheReadTok += u.CacheReadTok
			t.OutputTok += u.OutputTok
			t.CostUSD += u.CostUSD
		}
	}
	names := make([]string, 0, len(byModel))
	for m, t := range byModel {
		names = append(names, m)
		all.Calls += t.Calls
		all.InputTok += t.InputTok
		all.CacheReadTok += t.CacheReadTok
		all.OutputTok += t.OutputTok
	}
	sort.Strings(names)
	totals := []modelTotal{all}
	for _, m := range names {
		t := *byModel[m]
		t.TasksDone = all.TasksDone
		totals = append(totals, t)
	}
	for i := range totals {
		t := &totals[i]
		if t.Calls > 0 {
			v := float64(t.CacheReadTok) / float64(t.Calls)
			t.RereadPerCall = &v
		}
		if t.TasksDone > 0 {
			v := t.CostUSD / float64(t.TasksDone)
			t.CostPerTask = &v
		}
	}
	return totals
}

func summarize(queries []query, results []result) summary {
	s := summary{All: measure("all", results), Models: costByModel(results)}
	s.CostUSD = s.All.CostUSD
	for _, r := range results {
		if r.Model != "" {
			s.Model = r.Model
			break
		}
	}
	for _, level := range levels {
		var group []result
		for _, r := range results {
			if r.Query.Level == level {
				group = append(group, r)
			}
		}
		if len(group) > 0 {
			s.Levels = append(s.Levels, measure(level, group))
		}
	}
	return s
}

func measure(level string, results []result) stats {
	st := stats{Level: level, Sessions: len(results), Commands: map[string]float64{}, Skills: map[string]int{}}
	var found, ok int
	var durations []float64
	for _, r := range results {
		st.CostUSD += r.CostUSD
		if r.Found {
			found++
		}
		if r.Error != "" {
			st.Failed++
			continue
		}
		ok++
		st.Paths += float64(len(r.Paths))
		st.Extra += float64(r.Extra)
		st.Searches += float64(len(r.Searches))
		if len(r.Searches) == 0 {
			st.NoSearch++
		}
		st.Turns += float64(r.Turns)
		for name, n := range r.Commands {
			st.Commands[name] += float64(n)
		}
		st.StoreAccess += float64(len(r.StoreAccess))
		if len(r.StoreAccess) > 0 {
			st.WithStoreAccess++
		}
		for tool, n := range r.Tools {
			if strings.Contains(tool, ": ") {
				st.SubagentCalls += float64(n)
			}
		}
		st.Denied += r.Denied
		for _, skill := range distinct(r.Skills) {
			st.Skills[skill]++
		}
		durations = append(durations, float64(r.DurationMS)/1000)
	}
	if st.Sessions > 0 {
		st.Found = float64(found) / float64(st.Sessions)
	}
	if ok > 0 {
		st.Paths /= float64(ok)
		st.Extra /= float64(ok)
		st.Searches /= float64(ok)
		st.Turns /= float64(ok)
		for name := range st.Commands {
			st.Commands[name] /= float64(ok)
		}
		st.StoreAccess /= float64(ok)
		st.SubagentCalls /= float64(ok)
		sort.Float64s(durations)
		st.MedianS = durations[len(durations)/2]
	}
	return st
}

func renderReport(queries []query, results []result) string {
	s := summarize(queries, results)
	var b strings.Builder
	fmt.Fprintf(&b, "# Session bench\n\n%d sessions of `%s`, one per prompt; total cost US$%.2f as the sessions report it.\n\n", len(results), s.Model, s.CostUSD)
	b.WriteString("Target found: the agent's answer named the query's target. Extra paths: named records that are neither the target nor in the query file's `also`. Searches: `openrecord search` commands the agent ran.\n\n")
	b.WriteString("| Level | Sessions | Failed | Target found | Paths per session | Extra paths | Searches per session | Sessions with no search | Turns | Median seconds | Cost (US$) |\n")
	b.WriteString("| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |\n")
	for _, st := range append([]stats{s.All}, s.Levels...) {
		fmt.Fprintf(&b, "| %s | %d | %d | %s | %.1f | %.1f | %.1f | %d | %.1f | %.0f | %.2f |\n",
			st.Level, st.Sessions, st.Failed, percent(st.Found), st.Paths, st.Extra, st.Searches, st.NoSearch, st.Turns, st.MedianS, st.CostUSD)
	}
	b.WriteString("\n## Tool use\n\nopenrecord commands: each subcommand the session ran, main agent and subagents together. Store accesses: calls that touched `.openrecord/` without an openrecord command (Read, Grep, Glob, or a shell command such as `cat` or `ls`). Denied calls: refused by the session's permissions.\n\n")
	b.WriteString("| Level | Sessions | openrecord commands per session | Store accesses per session | Sessions with a store access | Subagent calls per session | Denied calls | Skills |\n")
	b.WriteString("| --- | --- | --- | --- | --- | --- | --- | --- |\n")
	for _, st := range append([]stats{s.All}, s.Levels...) {
		fmt.Fprintf(&b, "| %s | %d | %s | %.1f | %d | %.1f | %d | %s |\n",
			st.Level, st.Sessions, perSession(st.Commands), st.StoreAccess, st.WithStoreAccess, st.SubagentCalls, st.Denied, counts(st.Skills))
	}
	b.WriteString("\n## Cost by model\n\nFrom each session's final `modelUsage`, main agent and subagents together. Calls: model responses in the stream. Input tokens include cache reads and writes; context re-read per call is the cache reads divided by the calls. Tasks done: `openrecord run task done` in shell calls that succeeded, over every session; a model's cost per task done is its share of the cost divided by them. The `all` row's cost is what the sessions reported.\n\n")
	b.WriteString("| Model | Calls | Input tokens | Context re-read per call | Output tokens | Cost (US$) | Tasks done | Cost per task done (US$) |\n")
	b.WriteString("| --- | --- | --- | --- | --- | --- | --- | --- |\n")
	for _, t := range s.Models {
		fmt.Fprintf(&b, "| %s | %d | %d | %s | %d | %.2f | %d | %s |\n",
			t.Model, t.Calls, t.InputTok, orDash(t.RereadPerCall, "%.0f"), t.OutputTok, t.CostUSD, t.TasksDone, orDash(t.CostPerTask, "%.2f"))
	}
	b.WriteString("\n## Per session\n\nThe target's rank in the answer (`-` when absent), the searches the agent ran, as it typed them, and its store accesses.\n\n")
	b.WriteString("| Query | Rank | Paths | Searches | Store accesses |\n| --- | --- | --- | --- | --- |\n")
	for _, r := range results {
		rank := "-"
		if r.Found {
			rank = fmt.Sprint(r.Rank)
		}
		if r.Error != "" {
			rank = "failed: " + r.Error
		}
		fmt.Fprintf(&b, "| %s | %s | %d | %s | %s |\n", r.Query.ID, rank, len(r.Paths), cells(r.Searches), cells(r.StoreAccess))
	}
	return b.String()
}

// orDash formats v, or "-" when there was nothing to divide by.
func orDash(v *float64, format string) string {
	if v == nil {
		return "-"
	}
	return fmt.Sprintf(format, *v)
}

// cells renders commands as code spans in one table cell.
func cells(commands []string) string {
	out := make([]string, len(commands))
	for i, c := range commands {
		out[i] = "`" + strings.ReplaceAll(strings.ReplaceAll(c, "|", `\|`), "\n", " ") + "`"
	}
	return strings.Join(out, "<br>")
}

// perSession renders per-session rates by name, sorted: "map 1.0, search 2.0".
func perSession(rates map[string]float64) string {
	return byName(rates, func(v float64) string { return fmt.Sprintf("%.1f", v) })
}

// counts renders counts by name, sorted: "openrecord-ask 3".
func counts(n map[string]int) string {
	return byName(n, func(v int) string { return fmt.Sprint(v) })
}

func byName[V any](values map[string]V, format func(V) string) string {
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	if len(names) == 0 {
		return "-"
	}
	sort.Strings(names)
	out := make([]string, len(names))
	for i, name := range names {
		out[i] = name + " " + format(values[name])
	}
	return strings.Join(out, ", ")
}

func distinct(items []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, it := range items {
		if !seen[it] {
			seen[it] = true
			out = append(out, it)
		}
	}
	return out
}

func percent(f float64) string {
	return fmt.Sprintf("%.0f%%", f*100)
}

func writeJSON(path string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644) //nolint:gosec // G306: a results file, readable like any the user writes
}
