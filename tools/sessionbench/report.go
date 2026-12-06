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
}

type summary struct {
	Model   string  `json:"model"`
	CostUSD float64 `json:"cost_usd"`
	All     stats   `json:"all"`
	Levels  []stats `json:"levels"`
}

func summarize(queries []query, results []result) summary {
	s := summary{All: measure("all", results)}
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
	st := stats{Level: level, Sessions: len(results)}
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
	b.WriteString("\n## Per session\n\nThe target's rank in the answer (`-` when absent) and the searches the agent ran, as it typed them.\n\n")
	b.WriteString("| Query | Rank | Paths | Searches |\n| --- | --- | --- | --- |\n")
	for _, r := range results {
		rank := "-"
		if r.Found {
			rank = fmt.Sprint(r.Rank)
		}
		if r.Error != "" {
			rank = "failed: " + r.Error
		}
		searches := make([]string, len(r.Searches))
		for i, c := range r.Searches {
			searches[i] = "`" + strings.ReplaceAll(strings.ReplaceAll(c, "|", `\|`), "\n", " ") + "`"
		}
		fmt.Fprintf(&b, "| %s | %s | %d | %s |\n", r.Query.ID, rank, len(r.Paths), strings.Join(searches, "<br>"))
	}
	return b.String()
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
