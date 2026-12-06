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
//	scripts/fixture.py build openrecord-docs --into /tmp/docs
//	go run ./tools/embedbench -store /tmp/docs/.openrecord -dry
//	go run ./tools/embedbench -store /tmp/docs/.openrecord -full -out report.md
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/franwerner/open-record/internal/infra/jev"
)

const semanticHits = 20

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "embedbench:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("embedbench", flag.ContinueOnError)
	here := filepath.Join("tools", "embedbench")
	storeDir := flags.String("store", "", "the .openrecord/ of a fixture project built with scripts/fixture.py (required)")
	queriesPath := flags.String("queries", filepath.Join(here, "queries.json"), "the labelled queries")
	model := flags.String("model", "openai/text-embedding-3-small", "the embedding model")
	endpoint := flags.String("endpoint", "https://openrouter.ai/api/v1/embeddings", "the embeddings endpoint")
	cacheDir := flags.String("cache", filepath.Join(os.TempDir(), "embedbench-cache"), "where vectors are cached")
	only := flags.String("variants", "", "comma-separated variants to run; all when empty")
	full := flags.Bool("full", false, "also run the whole search (literal pass and Jev) per variant")
	dry := flags.Bool("dry", false, "print the chunks each variant makes and stop, with no network")
	out := flags.String("out", "", "also write the report to this file")
	dump := flags.String("dump", "", "with -full, write every query's data to this JSON file: the records search served and why, Jev's score and the meaning-pass rank of every record")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *storeDir == "" {
		return errors.New("-store is required: build a fixture with `scripts/fixture.py build openrecord-docs --into DIR` and pass DIR/.openrecord")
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
	embed := &embedder{Endpoint: *endpoint, Key: key, Model: *model, CacheDir: *cacheDir}

	var searcher *fullSearch
	scorer := &memoScorer{client: jev.Client{Endpoint: jev.DefaultEndpoint, Key: key}}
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
		return os.WriteFile(*out, []byte(report), 0o644)
	}
	return nil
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
