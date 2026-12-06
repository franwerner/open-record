package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// reviewSummary is the review over a set of queries: the share where the
// reviewer named the target, the share where search served it at all (the
// ceiling), the paths the reviewer returned and the extra ones per query, its
// input and output tokens per query, its total cost and its failed or
// unparseable answers.
type reviewSummary struct {
	Queries      int     `json:"queries"`
	Found        float64 `json:"target_found"`
	Served       float64 `json:"target_served"`
	Extra        float64 `json:"extra_paths_per_query"`
	Paths        float64 `json:"paths_per_query"`
	InputTokens  float64 `json:"reviewer_input_tokens_per_query"`
	OutputTokens float64 `json:"reviewer_output_tokens_per_query"`
	Cost         float64 `json:"reviewer_cost_usd"`
	Errors       int     `json:"failed_answers"`
}

// summarize aggregates the review over the queries of one level, or of every
// level when level is empty.
func summarize(results []queryResult, level string) reviewSummary {
	var s reviewSummary
	for _, q := range results {
		if level != "" && q.Level != level {
			continue
		}
		r := q.Review
		s.Queries++
		if r.Found {
			s.Found++
		}
		if q.TargetServed {
			s.Served++
		}
		s.Extra += float64(r.Extra)
		s.Paths += float64(r.Returned)
		s.InputTokens += float64(r.Usage.Prompt)
		s.OutputTokens += float64(r.Usage.Completion)
		s.Cost += r.Usage.Cost
		if r.Error != "" {
			s.Errors++
		}
	}
	if s.Queries > 0 {
		n := float64(s.Queries)
		s.Found /= n
		s.Served /= n
		s.Extra /= n
		s.Paths /= n
		s.InputTokens /= n
		s.OutputTokens /= n
	}
	return s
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

func percent(f float64) string { return fmt.Sprintf("%.0f%%", 100*f) }

func renderReport(o options, records int, results []queryResult, totals []callTotals) string {
	var b strings.Builder
	servedTotal, targetServed := 0, 0
	for _, q := range results {
		servedTotal += len(q.Served)
		if q.TargetServed {
			targetServed++
		}
	}
	n := max(len(results), 1)
	fmt.Fprintf(&b, "# Review bench\n\n%d records; %d queries; search served %d records in all, %.1f per query, and the target in %s of them. "+
		"Every served record shows the reviewer its path, title, description and its chunk closest to the query by cosine, whole; "+
		"the reviewer is `%s` at temperature 0.\n\n",
		records, len(results), servedTotal, float64(servedTotal)/float64(n),
		percent(float64(targetServed)/float64(n)), o.reviewModel)

	b.WriteString("## Review\n\nTarget found: the reviewer named the query's target among the records that govern or contradict the task; " +
		"target served is its ceiling. Extra paths: named records that are neither the target nor in the query file's `also`.\n\n")
	b.WriteString("| Target found | Target served | Extra paths per query | Paths per query | Reviewer input tokens per query | Reviewer cost (US$) | Cost per query (US$) | Failed answers |\n")
	b.WriteString("| --- | --- | --- | --- | --- | --- | --- | --- |\n")
	s := summarize(results, "")
	fmt.Fprintf(&b, "| %s | %s | %.2f | %.2f | %.0f | %.4f | %.5f | %d |\n", percent(s.Found), percent(s.Served),
		s.Extra, s.Paths, s.InputTokens, s.Cost, s.Cost/float64(n), s.Errors)

	b.WriteString("\n## By level\n\n| Level | Queries | Target found | Extra paths per query | Reviewer input tokens per query |\n| --- | --- | --- | --- | --- |\n")
	for _, level := range levels {
		s := summarize(results, level)
		if s.Queries == 0 {
			continue
		}
		fmt.Fprintf(&b, "| %s | %d | %s | %.2f | %.0f |\n", level, s.Queries, percent(s.Found), s.Extra, s.InputTokens)
	}

	renderCost(&b, results, totals)
	return b.String()
}

func renderCost(b *strings.Builder, results []queryResult, totals []callTotals) {
	b.WriteString("\n## Cost and time of a search\n\nWall time per query, in seconds. The embeddings time includes the first search embedding the whole store; " +
		"later searches send only what the cache lacks.\n\n")
	b.WriteString("| Step | Median | p90 |\n| --- | --- | --- |\n")
	series := []struct {
		name  string
		value func(queryResult) float64
	}{
		{"Embeddings", func(q queryResult) float64 { return q.Search.EmbedMS }},
		{"Jev", func(q queryResult) float64 { return q.Search.JevMS }},
		{"Whole search", func(q queryResult) float64 { return q.Search.TotalMS }},
	}
	for _, s := range series {
		values := make([]float64, len(results))
		for index, q := range results {
			values[index] = s.value(q) / 1000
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
