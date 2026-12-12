package main

import (
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
)

// callTotals is one call kind's requests and usage across the run.
type callTotals struct {
	Kind     string `json:"kind"`
	Requests int    `json:"requests"`
	Usage    usage  `json:"usage"`
}

// callTotalsOf adds up every task's metered calls by kind: the embeddings
// and Jev requests of the ranked impact, and those of the search.
func callTotalsOf(results []taskResult) []callTotals {
	totals := []callTotals{{Kind: "Impact embeddings"}, {Kind: "Impact Jev"}, {Kind: "Search embeddings"}, {Kind: "Search Jev"}}
	for _, r := range results {
		for index, step := range []stepCost{r.Impact, r.Search} {
			embed, jevTotal := &totals[2*index], &totals[2*index+1]
			embed.Requests += step.EmbedRequests
			embed.Usage.add(step.Embed)
			jevTotal.Requests += step.JevRequests
			jevTotal.Usage.add(step.Jev)
		}
	}
	return totals
}

// runCost is the sum of every cost the run's responses reported.
func runCost(totals []callTotals) float64 {
	var cost float64
	for _, t := range totals {
		cost += t.Usage.Cost
	}
	return cost
}

// percentile is the nearest-rank percentile of values, 0 when there are none.
func percentile(values []float64, p float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	rank := int(math.Ceil(p / 100 * float64(len(sorted))))
	return sorted[min(max(rank, 1), len(sorted))-1]
}

// shareOf renders a pooled share, or "-" when nothing was labelled.
func shareOf(f float64, labelled int) string {
	if labelled == 0 {
		return "-"
	}
	return percent(f)
}

func renderReport(records int, results []taskResult, totals []callTotals) string {
	var b strings.Builder
	s := summarize(results, "")
	fmt.Fprintf(&b, "# Impact bench\n\n%d records; %d tasks, governed by %d records: %d inside impact's scope (the records `impact --files` names for the task's files), %d outside it. "+
		"Each task's text is both --context and the one --question of a ranked `impact --files` and of a `search` over the whole store, with literal terms derived from it.\n\n",
		records, s.Tasks, s.InsideGoverns+s.OutsideGoverns, s.InsideGoverns, s.OutsideGoverns)
	renderGrading(&b, results)
	renderCost(&b, results, totals)
	return b.String()
}

// renderGrading writes the three tables of the grading, overall and by
// component: the ranked impact, the search, and the two together.
func renderGrading(w io.Writer, results []taskResult) {
	s := summarize(results, "")
	fmt.Fprint(w, "## Ranked impact\n\nInside governs served: the share of the governing records in impact's scope that its ranking served. "+
		"Noise: served records that neither govern the task nor are in its `also`.\n\n")
	fmt.Fprintln(w, "| Inside governs served | Served per task | Scope per task | Noise per task |")
	fmt.Fprintln(w, "| --- | --- | --- | --- |")
	fmt.Fprintf(w, "| %s | %.1f | %.1f | %.1f |\n", shareOf(s.ImpactInsideServed, s.InsideGoverns), s.ImpactServed, s.ImpactScope, s.ImpactNoise)

	fmt.Fprint(w, "\n## Search over the whole store\n\n")
	fmt.Fprintln(w, "| Outside governs served | All governs served | Served per task |")
	fmt.Fprintln(w, "| --- | --- | --- |")
	fmt.Fprintf(w, "| %s | %s | %.1f |\n", shareOf(s.SearchOutsideServed, s.OutsideGoverns),
		shareOf(s.SearchGovernsServed, s.InsideGoverns+s.OutsideGoverns), s.SearchServed)

	fmt.Fprint(w, "\n## Both together\n\nWhat the agent is handed: every record either call served, once.\n\n")
	fmt.Fprintln(w, "| Governs found | Records handed per task |")
	fmt.Fprintln(w, "| --- | --- |")
	fmt.Fprintf(w, "| %s | %.1f |\n", shareOf(s.UnionGovernsFound, s.InsideGoverns+s.OutsideGoverns), s.Handed)

	fmt.Fprint(w, "\n## By component\n\nThe component that owns the task's first file.\n\n")
	fmt.Fprintln(w, "| Component | Tasks | Inside / outside governs | Impact inside served | Impact served per task | Search outside served | Governs found together | Handed per task |")
	fmt.Fprintln(w, "| --- | --- | --- | --- | --- | --- | --- | --- |")
	for _, id := range components(results) {
		c := summarize(results, id)
		fmt.Fprintf(w, "| %s | %d | %d / %d | %s | %.1f | %s | %s | %.1f |\n", id, c.Tasks, c.InsideGoverns, c.OutsideGoverns,
			shareOf(c.ImpactInsideServed, c.InsideGoverns), c.ImpactServed, shareOf(c.SearchOutsideServed, c.OutsideGoverns),
			shareOf(c.UnionGovernsFound, c.InsideGoverns+c.OutsideGoverns), c.Handed)
	}
}

func renderCost(b *strings.Builder, results []taskResult, totals []callTotals) {
	b.WriteString("\n## Cost and time\n\nWall time per task, in seconds. The embeddings time includes the first call embedding what it ranks; " +
		"later calls send only what the cache lacks.\n\n")
	b.WriteString("| Step | Median | p90 |\n| --- | --- | --- |\n")
	series := []struct {
		name  string
		value func(taskResult) float64
	}{
		{"Impact embeddings", func(r taskResult) float64 { return r.Impact.EmbedMS }},
		{"Impact Jev", func(r taskResult) float64 { return r.Impact.JevMS }},
		{"Whole impact", func(r taskResult) float64 { return r.Impact.TotalMS }},
		{"Search embeddings", func(r taskResult) float64 { return r.Search.EmbedMS }},
		{"Search Jev", func(r taskResult) float64 { return r.Search.JevMS }},
		{"Whole search", func(r taskResult) float64 { return r.Search.TotalMS }},
	}
	for _, s := range series {
		values := make([]float64, len(results))
		for index, r := range results {
			values[index] = s.value(r) / 1000
		}
		fmt.Fprintf(b, "| %s | %.2f | %.2f |\n", s.name, percentile(values, 50), percentile(values, 90))
	}
	b.WriteString("\nTokens and cost of every call kind across the run, as the responses report them (`-` when none reported any).\n\n")
	b.WriteString("| Call kind | Requests | Input tokens | Output tokens | Cost (US$) |\n| --- | --- | --- | --- | --- |\n")
	for _, t := range totals {
		cost := "-"
		if t.Usage.Cost > 0 {
			cost = fmt.Sprintf("%.4f", t.Usage.Cost)
		}
		fmt.Fprintf(b, "| %s | %d | %d | %d | %s |\n", t.Kind, t.Requests, t.Usage.Prompt, t.Usage.Completion, cost)
	}
}
