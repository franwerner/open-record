package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// modeSummary is one mode over a set of queries: the share where the
// reviewer named the target, the share where search served it at all (the
// ceiling), the paths the reviewer returned and the extra ones per query, its
// input and output tokens per query, its total cost and its failed or
// unparseable answers.
type modeSummary struct {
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

// summarize aggregates one mode over the queries of one level, or of every
// level when level is empty.
func summarize(results []queryResult, mode, level string) modeSummary {
	var s modeSummary
	for _, q := range results {
		if level != "" && q.Level != level {
			continue
		}
		r := q.Reviews[mode]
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
	var excerptCost float64
	for _, q := range results {
		servedTotal += len(q.Served)
		if q.TargetServed {
			targetServed++
		}
		excerptCost += q.Excerpts.Usage.Cost
	}
	n := max(len(results), 1)
	fmt.Fprintf(&b, "# Review bench\n\n%d records; %d queries; search served %d records in all, %.1f per query, and the target in %s of them. "+
		"Excerpts by `%s`; the reviewer is `%s` at temperature 0.\n\n",
		records, len(results), servedTotal, float64(servedTotal)/float64(n),
		percent(float64(targetServed)/float64(n)), o.excerptModel, o.reviewModel)

	b.WriteString("## Modes\n\nEvery served record always shows its path, title and description; the mode adds:\n\n")
	for _, m := range modes {
		fmt.Fprintf(&b, "- **%s** — %s.\n", m.Name, m.About)
	}

	b.WriteString("\n## By mode\n\nTarget found: the reviewer named the query's target among the records that govern or contradict the task; " +
		"target served is its ceiling. Extra paths: named records that are neither the target nor in the query file's `also`. " +
		"Cost per query adds, for `llm`, DeepSeek's excerpts of every served record.\n\n")
	b.WriteString("| Mode | Target found | Target served | Extra paths per query | Paths per query | Reviewer input tokens per query | Reviewer cost (US$) | Cost per query (US$) | Failed answers |\n")
	b.WriteString("| --- | --- | --- | --- | --- | --- | --- | --- | --- |\n")
	for _, m := range modes {
		s := summarize(results, m.Name, "")
		perQuery := s.Cost / float64(n)
		if m.Name == "llm" {
			perQuery += excerptCost / float64(n)
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %.2f | %.2f | %.0f | %.4f | %.5f | %d |\n", m.Name, percent(s.Found), percent(s.Served),
			s.Extra, s.Paths, s.InputTokens, s.Cost, perQuery, s.Errors)
	}

	b.WriteString("\n## By level\n\n| Mode | Level | Queries | Target found | Extra paths per query | Reviewer input tokens per query |\n| --- | --- | --- | --- | --- | --- |\n")
	for _, m := range modes {
		for _, level := range levels {
			s := summarize(results, m.Name, level)
			if s.Queries == 0 {
				continue
			}
			fmt.Fprintf(&b, "| %s | %s | %d | %s | %.2f | %.0f |\n", m.Name, level, s.Queries, percent(s.Found), s.Extra, s.InputTokens)
		}
	}

	renderExcerpts(&b, results)
	renderCost(&b, results, totals)
	return b.String()
}

func renderExcerpts(b *strings.Builder, results []queryResult) {
	var total excerptCost
	for _, q := range results {
		e := q.Excerpts
		total.Calls += e.Calls
		total.Usable += e.Usable
		total.Empty += e.Empty
		total.Errors += e.Errors
	}
	calls := max(total.Calls, 1)
	fmt.Fprintf(b, "\n## DeepSeek's excerpts\n\n%d calls: %s usable (a line range or nothing), %s of them naming nothing relevant, %d failed after retries; "+
		"an unusable answer shows no excerpt.\n", total.Calls, percent(float64(total.Usable)/float64(calls)),
		percent(float64(total.Empty)/float64(max(total.Usable, 1))), total.Errors)
}

func renderCost(b *strings.Builder, results []queryResult, totals []callTotals) {
	b.WriteString("\n## Cost and time of a search\n\nWall time per query, in seconds. The embeddings time includes the first search embedding the whole store; " +
		"later searches send only what the cache lacks. DeepSeek's excerpts are one call per served record: the sum is their time one after another, " +
		"the slowest their time all at once.\n\n")
	b.WriteString("| Step | Median | p90 |\n| --- | --- | --- |\n")
	series := []struct {
		name  string
		value func(queryResult) float64
	}{
		{"Embeddings", func(q queryResult) float64 { return q.Search.EmbedMS }},
		{"Jev", func(q queryResult) float64 { return q.Search.JevMS }},
		{"Whole search", func(q queryResult) float64 { return q.Search.TotalMS }},
		{"DeepSeek excerpts, sum", func(q queryResult) float64 { return q.Excerpts.SumMS }},
		{"DeepSeek excerpts, slowest", func(q queryResult) float64 { return q.Excerpts.MaxMS }},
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
