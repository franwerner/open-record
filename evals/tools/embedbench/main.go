// Command embedbench compares ways of chunking openrecord's records for the
// meaning pass of `search` (implementar/26-embeddings-propios.md, step 0). It
// embeds a fixed store under every variant, ranks the records for every
// labelled query, and reports record-level recall and MRR and the recall of
// the records among the top 20 chunks; with -full it also runs the product's
// own search.Run once per query and reports what it serves.
//
// It is a development tool: it needs the network and OPENROUTER_API_KEY, so it
// is not part of scripts/check.sh. Vectors are cached on disk, so a second run
// sends nothing new.
//
//	evals/harness/fixture.py build openrecord-docs --into /tmp/docs
//	go run ./evals/tools/embedbench -store /tmp/docs/.openrecord -dry
//	go run ./evals/tools/embedbench -store /tmp/docs/.openrecord -full -out report.md
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/franwerner/open-record/evals/tools/benchhistory"

	"github.com/franwerner/open-record/internal/infra/jev"
)

const semanticHits = 20

// defaultModel is the embedding model a run uses unless -model names another.
const defaultModel = "openai/text-embedding-3-small"

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "embedbench:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("embedbench", flag.ContinueOnError)
	here := filepath.Join("evals", "tools", "embedbench")
	storeDir := flags.String("store", "", "the .openrecord/ of a fixture project built with evals/harness/fixture.py (required)")
	queriesPath := flags.String("queries", filepath.Join(here, "queries.json"), "the labelled queries")
	model := flags.String("model", defaultModel, "the embedding model")
	endpoint := flags.String("endpoint", "https://openrouter.ai/api/v1/embeddings", "the embeddings endpoint")
	cacheDir := flags.String("cache", filepath.Join(os.TempDir(), "embedbench-cache"), "where vectors are cached")
	only := flags.String("variants", "", "comma-separated variants to run; all when empty")
	full := flags.Bool("full", false, "also run the whole search (literal pass and Jev) per variant")
	dry := flags.Bool("dry", false, "print the chunks each variant makes and stop, with no network")
	out := flags.String("out", "", "also write the report to this file")
	dump := flags.String("dump", "", "with -full, write every query's data to this JSON file: the records search served and why, Jev's score and the meaning-pass rank of every record")
	record := flags.String("record", "", "after a real run, write the report to DIR/<date>-embedbench.md and add its row to DIR/README.md (e.g. evals/fixtures/shop/benchmarks/search)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *storeDir == "" {
		return errors.New("-store is required: build a fixture with `evals/harness/fixture.py build openrecord-docs --into DIR` and pass DIR/.openrecord")
	}
	if *dry && *record != "" {
		return errors.New("-record keeps a real run's report, and -dry sends nothing: drop -dry to record a run, or -record to count")
	}

	records, err := loadRecords(*storeDir)
	if err != nil {
		return fmt.Errorf("loading the store: %w", err)
	}
	queries, err := loadQueries(*queriesPath)
	if err != nil {
		return err
	}
	chosen, err := chooseVariants(*only)
	if err != nil {
		return err
	}

	if *dry {
		return dryRun(stdout, records, queries, chosen)
	}

	key := strings.TrimSpace(os.Getenv("OPENROUTER_API_KEY"))
	if key == "" {
		return errors.New("OPENROUTER_API_KEY is unset or empty")
	}
	costs := &costMeter{}
	embed := &embedder{
		Endpoint: *endpoint, Key: key, Model: *model, CacheDir: *cacheDir,
		Client: &http.Client{Transport: costs, Timeout: 2 * time.Minute},
	}

	var searcher *fullSearch
	scorer := &memoScorer{client: jev.Client{
		Endpoint: jev.DefaultEndpoint, Key: key,
		HTTP: &http.Client{Transport: costs, Timeout: 90 * time.Second},
	}}
	if *full {
		searcher, err = newFullSearch(*storeDir, records, embed, scorer)
		if err != nil {
			return err
		}
		defer searcher.Close()
	}

	results := map[string][]result{}
	dumps := newDumpSet(queries)
	for _, v := range chosen {
		var chunks []chunk
		for _, r := range records {
			chunks = append(chunks, v.Chunks(r)...)
		}
		texts := make([]string, len(chunks))
		for index, c := range chunks {
			texts[index] = c.Text
		}
		vectors, err := embed.Embed(texts)
		if err != nil {
			return fmt.Errorf("%s: embedding the store: %w", v.Name, err)
		}
		queryTexts := make([]string, len(queries))
		for index, q := range queries {
			queryTexts[index] = v.Query(q.Semantic)
		}
		queryVectors, err := embed.Embed(queryTexts)
		if err != nil {
			return fmt.Errorf("%s: embedding the queries: %w", v.Name, err)
		}
		for index, q := range queries {
			scored := scoreChunks(chunks, vectors, queryVectors[index])
			hits := topFragmentRecords(scored, semanticHits)
			ranking := rankRecords(scored)
			if v.Name == "parts" {
				dumps.rank(index, ranking)
			}
			outcome := evaluate(ranking, hits, q.Relevant)
			results[v.Name] = append(results[v.Name], outcome)
		}
	}

	var servedResults []served
	if searcher != nil {
		for index, q := range queries {
			records, err := searcher.ServeRecords(q)
			if err != nil {
				return err
			}
			servedResults = append(servedResults, breakdown(records, q.Relevant))
			dumps.serve(index, q, records, scorer.scores(q.Context))
		}
	}

	report := renderReport(*model, records, queries, chosen, results, servedResults, embed.Requests, scorer.Calls)
	if _, err := io.WriteString(stdout, report); err != nil {
		return err
	}
	if *dump != "" {
		if err := dumps.write(*dump); err != nil {
			return err
		}
	}
	if *out != "" {
		if err := os.WriteFile(*out, []byte(report), 0o644); err != nil { //nolint:gosec // G306: a report, readable like any file the user writes
			return err
		}
	}
	if *record != "" {
		flagsUsed := []string{}
		if *full {
			flagsUsed = append(flagsUsed, "-full")
		}
		if strings.TrimSpace(*only) != "" {
			flagsUsed = append(flagsUsed, "-variants", *only)
		}
		if *model != defaultModel {
			flagsUsed = append(flagsUsed, "-model", *model)
		}
		// A queries/ directory's literal terms are derived from each prompt;
		// a flat file gives them.
		literal := "given"
		if info, err := os.Stat(*queriesPath); err == nil && info.IsDir() {
			literal = "derived"
		}
		models := map[string]string{"embeddings": *model}
		if *full {
			models["jev"] = jev.Model
		}
		recorded, err := benchhistory.Write(*record, benchhistory.Record{
			Tool: "embedbench", Flags: flagsUsed,
			Queries: benchhistory.Queries{Path: *queriesPath, Count: len(queries)},
			Rule:    benchhistory.ServingRule(literal), Models: models, CostUSD: benchhistory.ReportedCost(costs.Total()),
			Summary:  summarizeRun(queries, chosen, results, servedResults),
			PerQuery: perQuery(queries, chosen, results, servedResults),
		}, embedHeadline(chosen, results, servedResults))
		if err != nil {
			return fmt.Errorf("-record: %w", err)
		}
		fmt.Fprintln(os.Stderr, "embedbench: recorded", recorded)
	}
	return nil
}

// variantSummary is one variant's ranking measures, averaged over queries.
type variantSummary struct {
	Queries      int     `json:"queries"`
	Recall3      float64 `json:"recall_at_3"`
	Recall5      float64 `json:"recall_at_5"`
	MRR          float64 `json:"mrr"`
	HitRecall    float64 `json:"hit_recall,omitempty"`
	HitsPerQuery float64 `json:"hits_per_query,omitempty"`
}

// servedSummary is what search served per query, by source.
type servedSummary struct {
	Queries      int     `json:"queries"`
	Recall       float64 `json:"served_recall"`
	Served       float64 `json:"served"`
	JevOnly      float64 `json:"jev_only"`
	LiteralOnly  float64 `json:"literal_only"`
	SemanticOnly float64 `json:"semantic_only"`
	Both         float64 `json:"literal_and_semantic"`
}

// runSummary is the report's aggregate numbers, for the record.
type runSummary struct {
	Variants map[string]variantSummary            `json:"variants"`
	ByLevel  map[string]map[string]variantSummary `json:"by_level,omitempty"`
	Served   map[string]servedSummary             `json:"served,omitempty"`
}

// averageVariant averages one variant's results over the queries of one
// level, or of every level when level is empty; hit measures only overall.
func averageVariant(queries []query, rs []result, level string) variantSummary {
	var v variantSummary
	for index, r := range rs {
		if level != "" && queries[index].Level != level {
			continue
		}
		v.Queries++
		v.Recall3 += r.Recall3
		v.Recall5 += r.Recall5
		v.MRR += r.RR
		if level == "" {
			v.HitRecall += r.HitRecall
			v.HitsPerQuery += float64(r.Hits)
		}
	}
	if v.Queries > 0 {
		n := float64(v.Queries)
		v.Recall3, v.Recall5, v.MRR, v.HitRecall, v.HitsPerQuery = v.Recall3/n, v.Recall5/n, v.MRR/n, v.HitRecall/n, v.HitsPerQuery/n
	}
	return v
}

// averageServed averages what search served over the queries of one level,
// or of every level when level is empty.
func averageServed(queries []query, servedResults []served, level string) servedSummary {
	var sum servedSummary
	for index, r := range servedResults {
		if level != "" && queries[index].Level != level {
			continue
		}
		sum.Queries++
		sum.Recall += r.Recall
		sum.Served += float64(r.Total)
		sum.JevOnly += float64(r.JevOnly)
		sum.LiteralOnly += float64(r.LiteralOnly)
		sum.SemanticOnly += float64(r.SemanticOnly)
		sum.Both += float64(r.Several)
	}
	if sum.Queries > 0 {
		n := float64(sum.Queries)
		sum.Recall, sum.Served, sum.JevOnly, sum.LiteralOnly, sum.SemanticOnly, sum.Both =
			sum.Recall/n, sum.Served/n, sum.JevOnly/n, sum.LiteralOnly/n, sum.SemanticOnly/n, sum.Both/n
	}
	return sum
}

func summarizeRun(queries []query, chosen []variant, results map[string][]result, servedResults []served) runSummary {
	s := runSummary{Variants: map[string]variantSummary{}}
	for _, v := range chosen {
		s.Variants[v.Name] = averageVariant(queries, results[v.Name], "")
		if !hasLevels(queries) {
			continue
		}
		if s.ByLevel == nil {
			s.ByLevel = map[string]map[string]variantSummary{}
		}
		s.ByLevel[v.Name] = map[string]variantSummary{}
		for _, level := range levels {
			if byLevel := averageVariant(queries, results[v.Name], level); byLevel.Queries > 0 {
				s.ByLevel[v.Name][level] = byLevel
			}
		}
	}
	if len(servedResults) > 0 {
		s.Served = map[string]servedSummary{}
		for _, level := range append([]string{""}, levels...) {
			sum := averageServed(queries, servedResults, level)
			if sum.Queries == 0 {
				continue
			}
			label := level
			if label == "" {
				label = "all"
			}
			s.Served[label] = sum
		}
	}
	return s
}

// queryRecord is one query's result, compactly: the rank of each relevant
// record per variant (0 is never ranked) and, with -full, what search
// served. No prompt, no record text.
type queryRecord struct {
	ID           string           `json:"id"`
	Level        string           `json:"level,omitempty"`
	Ranks        map[string][]int `json:"ranks"`
	Served       *int             `json:"served,omitempty"`
	ServedRecall *float64         `json:"served_recall,omitempty"`
}

func perQuery(queries []query, chosen []variant, results map[string][]result, servedResults []served) []queryRecord {
	records := make([]queryRecord, len(queries))
	for index, q := range queries {
		r := queryRecord{ID: q.ID, Level: q.Level, Ranks: map[string][]int{}}
		for _, v := range chosen {
			r.Ranks[v.Name] = results[v.Name][index].Ranks
		}
		if index < len(servedResults) {
			total, recall := servedResults[index].Total, servedResults[index].Recall
			r.Served, r.ServedRecall = &total, &recall
		}
		records[index] = r
	}
	return records
}

// embedHeadline is a run's key numbers on one line: recall@3 and MRR per
// variant, and with -full how many records search served per query.
func embedHeadline(chosen []variant, results map[string][]result, servedResults []served) string {
	parts := make([]string, 0, len(chosen)+1)
	for _, v := range chosen {
		var r3, rr float64
		for _, r := range results[v.Name] {
			r3 += r.Recall3
			rr += r.RR
		}
		n := float64(max(len(results[v.Name]), 1))
		parts = append(parts, fmt.Sprintf("%s R@3 %.2f MRR %.2f", v.Name, r3/n, rr/n))
	}
	if len(servedResults) > 0 {
		total := 0
		for _, s := range servedResults {
			total += s.Total
		}
		parts = append(parts, fmt.Sprintf("%.1f served per query", float64(total)/float64(len(servedResults))))
	}
	return strings.Join(parts, "; ")
}

func chooseVariants(only string) ([]variant, error) {
	if strings.TrimSpace(only) == "" {
		return variants, nil
	}
	byName := map[string]variant{}
	for _, v := range variants {
		byName[v.Name] = v
	}
	var chosen []variant
	for _, name := range strings.Split(only, ",") {
		v, ok := byName[strings.TrimSpace(name)]
		if !ok {
			return nil, fmt.Errorf("no variant %q", name)
		}
		chosen = append(chosen, v)
	}
	return chosen, nil
}

// dryRun prints, per variant, how many chunks it makes and how much text it
// would send, which is what a real run costs the first time.
func dryRun(w io.Writer, records []record, queries []query, chosen []variant) error {
	fmt.Fprintf(w, "%d records, %d queries\n\n", len(records), len(queries))
	fmt.Fprintln(w, "| Variant | Chunks | Characters | ~Tokens |")
	fmt.Fprintln(w, "| --- | --- | --- | --- |")
	for _, v := range chosen {
		count, characters := 0, 0
		for _, r := range records {
			for _, c := range v.Chunks(r) {
				count++
				characters += len(c.Text)
			}
		}
		for _, q := range queries {
			characters += len(v.Query(q.Semantic))
		}
		fmt.Fprintf(w, "| %s | %d | %d | %d |\n", v.Name, count, characters, characters/4)
	}
	return nil
}

func renderReport(model string, records []record, queries []query, chosen []variant,
	results map[string][]result, servedResults []served, embedded, jevCalls int,
) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Embedding bench\n\nModel `%s`; %d records; %d queries; %d texts embedded this run (the rest from the cache); %d Jev calls.\n\n",
		model, len(records), len(queries), embedded, jevCalls)

	b.WriteString("## Variants\n\n")
	for _, v := range chosen {
		fmt.Fprintf(&b, "- **%s** — %s.\n", v.Name, v.About)
	}

	b.WriteString("\n## Summary\n\n")
	b.WriteString("Ranking records by their best chunk: recall@3, recall@5 and MRR. Semantic hits: the records among the top " +
		strconv.Itoa(semanticHits) + " chunks.\n\n")
	b.WriteString("| Variant | Recall@3 | Recall@5 | MRR | Hit recall | Hits per query |\n")
	b.WriteString("| --- | --- | --- | --- | --- | --- |\n")
	for _, v := range chosen {
		rs := results[v.Name]
		var r3, r5, rr, hr, hits float64
		for _, r := range rs {
			r3 += r.Recall3
			r5 += r.Recall5
			rr += r.RR
			hr += r.HitRecall
			hits += float64(r.Hits)
		}
		n := float64(len(rs))
		fmt.Fprintf(&b, "| %s | %.2f | %.2f | %.2f | %.2f | %.1f |\n", v.Name, r3/n, r5/n, rr/n, hr/n, hits/n)
	}

	if len(servedResults) > 0 {
		renderServed(&b, queries, servedResults)
	}

	if hasLevels(queries) {
		renderByLevel(&b, queries, chosen, results)
	}

	if len(chosen) > 1 {
		b.WriteString("\n## Head to head\n\nPer query, on reciprocal rank: wins, losses and ties of the row against the column.\n\n")
		b.WriteString("| | " + joinNames(chosen) + " |\n|" + strings.Repeat(" --- |", len(chosen)+1) + "\n")
		for _, row := range chosen {
			fmt.Fprintf(&b, "| %s |", row.Name)
			for _, column := range chosen {
				if row.Name == column.Name {
					b.WriteString(" |")
					continue
				}
				wins, losses, ties := 0, 0, 0
				for index := range queries {
					a, c := results[row.Name][index].RR, results[column.Name][index].RR
					switch {
					case a > c:
						wins++
					case a < c:
						losses++
					default:
						ties++
					}
				}
				fmt.Fprintf(&b, " %d/%d/%d |", wins, losses, ties)
			}
			b.WriteString("\n")
		}
	}

	b.WriteString("\n## Per query\n\nThe rank of each relevant record, in the order the query lists them; `-` is never ranked.\n\n")
	b.WriteString("| Query | Source | " + joinNames(chosen) + " |\n|" + strings.Repeat(" --- |", len(chosen)+2) + "\n")
	order := make([]int, len(queries))
	for index := range order {
		order[index] = index
	}
	sort.SliceStable(order, func(i, j int) bool { return queries[order[i]].ID < queries[order[j]].ID })
	for _, index := range order {
		q := queries[index]
		fmt.Fprintf(&b, "| %s | %s |", q.ID, q.Source)
		for _, v := range chosen {
			fmt.Fprintf(&b, " %s |", formatRanks(results[v.Name][index].Ranks))
		}
		b.WriteString("\n")
	}
	return b.String()
}

func joinNames(chosen []variant) string {
	names := make([]string, len(chosen))
	for index, v := range chosen {
		names[index] = v.Name
	}
	return strings.Join(names, " | ")
}

func hasLevels(queries []query) bool {
	for _, q := range queries {
		if q.Level != "" {
			return true
		}
	}
	return false
}

// renderByLevel writes each measure for each level of query alone.
func renderByLevel(b *strings.Builder, queries []query, chosen []variant, results map[string][]result) {
	b.WriteString("\n## By level\n\nThe same measures for each level of query alone: a drop from concrete to ambiguous is the cost of a vaguer question.\n\n")
	b.WriteString("| Variant | Level | Queries | Recall@3 | Recall@5 | MRR |\n| --- | --- | --- | --- | --- | --- |\n")
	for _, v := range chosen {
		for _, level := range levels {
			var r3, r5, rr float64
			n := 0
			for index, q := range queries {
				if q.Level != level {
					continue
				}
				r := results[v.Name][index]
				n++
				r3, r5, rr = r3+r.Recall3, r5+r.Recall5, rr+r.RR
			}
			if n == 0 {
				continue
			}
			fmt.Fprintf(b, "| %s | %s | %d | %.2f | %.2f | %.2f |\n", v.Name, level, n,
				r3/float64(n), r5/float64(n), rr/float64(n))
		}
	}
}

// renderServed writes what the product's search served, overall and by
// level: the share of relevant records among it, how many records it served,
// and which source put them there.
func renderServed(b *strings.Builder, queries []query, results []served) {
	b.WriteString("\n## What search serves\n\nThe real `search.Run` once per query — the product's chunking and meaning pass, the literal pass with the query's literal terms, Jev and the serving rule. The last four columns split the records served per query by what put them there: Jev's score alone (top 3 or above the threshold), the literal pass alone, the meaning pass alone, or both passes.\n\n")
	b.WriteString("| Queries | Level | Served recall | Served | Jev only | Literal only | Semantic only | Literal and semantic |\n| --- | --- | --- | --- | --- | --- | --- | --- |\n")
	for _, level := range append([]string{""}, levels...) {
		var sum served
		n := 0
		for index, q := range queries {
			if level != "" && q.Level != level {
				continue
			}
			r := results[index]
			n++
			sum.Recall += r.Recall
			sum.Total += r.Total
			sum.JevOnly += r.JevOnly
			sum.LiteralOnly += r.LiteralOnly
			sum.SemanticOnly += r.SemanticOnly
			sum.Several += r.Several
		}
		if n == 0 {
			continue
		}
		label := level
		if label == "" {
			label = "all"
		}
		f := float64(n)
		fmt.Fprintf(b, "| %d | %s | %.2f | %.1f | %.1f | %.1f | %.1f | %.1f |\n", n, label, sum.Recall/f,
			float64(sum.Total)/f, float64(sum.JevOnly)/f, float64(sum.LiteralOnly)/f,
			float64(sum.SemanticOnly)/f, float64(sum.Several)/f)
	}
}
