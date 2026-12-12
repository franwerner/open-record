package main

import (
	"fmt"
	"sort"
)

// grade is one task's numbers against its labels. Inside governs are the
// records that govern the task and that impact's scope holds — the records
// `impact --files` names for its files, served or discarded by the ranking;
// outside governs are the rest, which only the search can reach.
type grade struct {
	Scope              int `json:"scope"`
	InsideGoverns      int `json:"inside_governs"`
	OutsideGoverns     int `json:"outside_governs"`
	ImpactServed       int `json:"impact_served"`
	ImpactInsideFound  int `json:"impact_inside_found"`
	ImpactNoise        int `json:"impact_noise"`
	SearchServed       int `json:"search_served"`
	SearchOutsideFound int `json:"search_outside_found"`
	SearchGovernsFound int `json:"search_governs_found"`
	UnionGovernsFound  int `json:"union_governs_found"`
	Handed             int `json:"handed"`
}

// gradeTask grades what the ranked impact and the search served for one
// task. Noise is what impact served that neither governs the task nor is in
// its also; handed is every record either served, counted once.
func gradeTask(t task, scope, impactServed, searchServed []string) grade {
	inScope, governs, also := set(scope), set(t.Governs), set(t.Also)
	byImpact, bySearch := set(impactServed), set(searchServed)
	g := grade{Scope: len(scope), ImpactServed: len(impactServed), SearchServed: len(searchServed)}
	for path := range governs {
		if inScope[path] {
			g.InsideGoverns++
			if byImpact[path] {
				g.ImpactInsideFound++
			}
		} else {
			g.OutsideGoverns++
			if bySearch[path] {
				g.SearchOutsideFound++
			}
		}
		if bySearch[path] {
			g.SearchGovernsFound++
		}
		if byImpact[path] || bySearch[path] {
			g.UnionGovernsFound++
		}
	}
	for path := range byImpact {
		if !governs[path] && !also[path] {
			g.ImpactNoise++
		}
	}
	handed := set(impactServed)
	for path := range bySearch {
		handed[path] = true
	}
	g.Handed = len(handed)
	return g
}

func set(paths []string) map[string]bool {
	s := make(map[string]bool, len(paths))
	for _, path := range paths {
		s[path] = true
	}
	return s
}

// gradeSummary is the grading over a set of tasks. Shares are pooled over
// every task's labels (found over labelled, not an average of per-task
// shares), so a task with no inside governs weighs nothing in impact's share;
// a share whose labelled count is 0 is 0, and the count says so. Per-task
// numbers are means.
type gradeSummary struct {
	Tasks               int     `json:"tasks"`
	InsideGoverns       int     `json:"inside_governs"`
	OutsideGoverns      int     `json:"outside_governs"`
	ImpactInsideServed  float64 `json:"impact_inside_served"`
	ImpactServed        float64 `json:"impact_served_per_task"`
	ImpactScope         float64 `json:"impact_scope_per_task"`
	ImpactNoise         float64 `json:"impact_noise_per_task"`
	SearchOutsideServed float64 `json:"search_outside_served"`
	SearchGovernsServed float64 `json:"search_governs_served"`
	SearchServed        float64 `json:"search_served_per_task"`
	UnionGovernsFound   float64 `json:"union_governs_found"`
	Handed              float64 `json:"handed_per_task"`
}

// summarize aggregates the tasks of one component, or every task when
// component is empty.
func summarize(results []taskResult, component string) gradeSummary {
	var s gradeSummary
	var sum grade
	for _, r := range results {
		if component != "" && r.Component != component {
			continue
		}
		g := r.Grade
		s.Tasks++
		sum.Scope += g.Scope
		sum.InsideGoverns += g.InsideGoverns
		sum.OutsideGoverns += g.OutsideGoverns
		sum.ImpactServed += g.ImpactServed
		sum.ImpactInsideFound += g.ImpactInsideFound
		sum.ImpactNoise += g.ImpactNoise
		sum.SearchServed += g.SearchServed
		sum.SearchOutsideFound += g.SearchOutsideFound
		sum.SearchGovernsFound += g.SearchGovernsFound
		sum.UnionGovernsFound += g.UnionGovernsFound
		sum.Handed += g.Handed
	}
	s.InsideGoverns, s.OutsideGoverns = sum.InsideGoverns, sum.OutsideGoverns
	allGoverns := sum.InsideGoverns + sum.OutsideGoverns
	s.ImpactInsideServed = share(sum.ImpactInsideFound, sum.InsideGoverns)
	s.SearchOutsideServed = share(sum.SearchOutsideFound, sum.OutsideGoverns)
	s.SearchGovernsServed = share(sum.SearchGovernsFound, allGoverns)
	s.UnionGovernsFound = share(sum.UnionGovernsFound, allGoverns)
	s.ImpactServed = share(sum.ImpactServed, s.Tasks)
	s.ImpactScope = share(sum.Scope, s.Tasks)
	s.ImpactNoise = share(sum.ImpactNoise, s.Tasks)
	s.SearchServed = share(sum.SearchServed, s.Tasks)
	s.Handed = share(sum.Handed, s.Tasks)
	return s
}

func share(part, whole int) float64 {
	if whole == 0 {
		return 0
	}
	return float64(part) / float64(whole)
}

// components are the components of the results, sorted, each once.
func components(results []taskResult) []string {
	seen := map[string]bool{}
	var ids []string
	for _, r := range results {
		if !seen[r.Component] {
			seen[r.Component] = true
			ids = append(ids, r.Component)
		}
	}
	sort.Strings(ids)
	return ids
}

// runSummary is what the record keeps of the grading: overall and by the
// component of each task's first file.
// Ask is how the params were written, and the tasks that got none.
type runSummary struct {
	Overall     gradeSummary            `json:"overall"`
	ByComponent map[string]gradeSummary `json:"by_component"`
	Ask         askInfo                 `json:"ask"`
}

func summarizeRun(results []taskResult, info askInfo) runSummary {
	s := runSummary{Overall: summarize(results, ""), ByComponent: map[string]gradeSummary{}, Ask: info}
	for _, id := range components(results) {
		s.ByComponent[id] = summarize(results, id)
	}
	return s
}

// taskRecord is one task's result, compactly: no task text, no params text,
// no record paths; only how many questions it was asked with.
type taskRecord struct {
	ID        string `json:"id"`
	Component string `json:"component"`
	Questions int    `json:"questions"`
	grade
}

func perTask(results []taskResult) []taskRecord {
	records := make([]taskRecord, len(results))
	for index, r := range results {
		records[index] = taskRecord{ID: r.ID, Component: r.Component, Questions: len(r.Params.Questions), grade: r.Grade}
	}
	return records
}

// headline is a run's key numbers on one line, after how its params were
// written and, when some tasks got none, how many.
func headline(results []taskResult, info askInfo) string {
	s := summarize(results, "")
	line := fmt.Sprintf("%s, %.1f questions per task", info.label(), info.QuestionsPerTask)
	if len(info.Failed) > 0 {
		line += fmt.Sprintf(", %d tasks without params", len(info.Failed))
	}
	return line + fmt.Sprintf(": impact served %s of inside governs (%.1f of %.1f records per task, %.1f noise); "+
		"search served %s of outside governs; together %s of governs, %.1f records per task",
		percent(s.ImpactInsideServed), s.ImpactServed, s.ImpactScope, s.ImpactNoise,
		percent(s.SearchOutsideServed), percent(s.UnionGovernsFound), s.Handed)
}

func percent(f float64) string { return fmt.Sprintf("%.0f%%", 100*f) }
