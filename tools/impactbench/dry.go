package main

import (
	"fmt"
	"io"

	"github.com/franwerner/open-record/internal/search"
)

// flatEmbedder gives every text the same vector, so the meaning pass serves
// its 10 hits by path, without the network.
type flatEmbedder struct{}

func (flatEmbedder) Embed(texts []string) ([][]float32, error) {
	vectors := make([][]float32, len(texts))
	for index := range vectors {
		vectors[index] = []float32{1}
	}
	return vectors, nil
}

// zeroScorer scores nothing, so both calls serve only the literal and
// semantic hits and the top 3.
type zeroScorer struct{}

func (zeroScorer) Score(_ string, items []search.Item) (map[string]float64, error) {
	scores := make(map[string]float64, len(items))
	for _, item := range items {
		scores[item.Path] = 0
	}
	return scores, nil
}
func (zeroScorer) Model() string { return "none" }

// tokens is the rough estimate the dry run uses: four characters a token.
func tokens(characters int) int { return (characters + 3) / 4 }

// jevOverhead is what Jev's question adds around a record's path, title and
// description, as tools/reviewbench estimates it.
const jevOverhead = 120

// dryReport prints what a real run would send, from a run of the product's
// impact and search with a flat embedder and a scorer that scores nothing.
// The scope, and so the inside/outside split, is exact: it does not depend
// on the models. What each call served is a lower bound, since a real run
// also serves every record Jev scores above 0.5.
func dryReport(w io.Writer, records map[string]record, tasks []task, results []taskResult) error {
	chunkChars := map[string]int{}
	for path, r := range records {
		chunks, err := search.Chunks(path, []byte(r.Raw))
		if err != nil {
			continue
		}
		for _, c := range chunks {
			chunkChars[path] += len(c.Text)
		}
	}
	jevChars := func(path string) int {
		r := records[path]
		return len(r.Path) + len(r.Title) + len(r.Description) + jevOverhead
	}

	impactCalls, impactEmbed, impactJev := 0, 0, 0
	searchEmbed, searchJev := 0, 0
	embeddedByImpact := map[string]bool{}
	for path := range records {
		searchEmbed += chunkChars[path]
	}
	for index, r := range results {
		text := len(tasks[index].Task)
		searchEmbed += text
		searchJev += text
		for path := range records {
			searchJev += jevChars(path)
		}
		if len(r.Scope) == 0 {
			continue
		}
		impactCalls++
		impactEmbed += text
		impactJev += text
		for _, path := range r.Scope {
			if !embeddedByImpact[path] {
				embeddedByImpact[path] = true
				impactEmbed += chunkChars[path]
			}
			impactJev += jevChars(path)
		}
	}

	s := summarize(results, "")
	fmt.Fprintf(w, "%d tasks, %d records in the store; no network.\n\n", len(results), len(records))
	fmt.Fprintf(w, "Impact's scope holds %.1f records per task and %d of the %d governing records (inside); %d are outside it. "+
		"The scope is exact; what follows is served with nothing scored, a lower bound: a real run also serves what Jev scores above 0.5.\n\n",
		s.ImpactScope, s.InsideGoverns, s.InsideGoverns+s.OutsideGoverns, s.OutsideGoverns)
	renderGrading(w, results)

	fmt.Fprintln(w, "\n## Calls a real run makes")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "One embeddings and one Jev call per ranked search (each may take several requests); impact makes none for a task whose files name no record. "+
		"Embedding tokens are at most: the cache keeps every chunk embedded once, and the two calls share it.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| Call | Calls | ~Input tokens |")
	fmt.Fprintln(w, "| --- | --- | --- |")
	fmt.Fprintf(w, "| Impact embeddings | %d | %d |\n", impactCalls, tokens(impactEmbed))
	fmt.Fprintf(w, "| Impact Jev | %d | %d |\n", impactCalls, tokens(impactJev))
	fmt.Fprintf(w, "| Search embeddings | %d | %d |\n", len(results), tokens(searchEmbed))
	fmt.Fprintf(w, "| Search Jev | %d | %d |\n", len(results), tokens(searchJev))
	return nil
}
