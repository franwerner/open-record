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

// zeroScorer scores nothing, so search serves only the literal and semantic
// hits and the top 3.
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

// dryRun counts what a real run would send. It runs the product's search with
// a flat embedder and a scorer that scores nothing, so the records it serves
// are a lower bound: a real run also serves every record Jev scores above
// 0.5. The review is estimated with each record's average chunk.
func dryRun(w io.Writer, repo *searchRepo, records map[string]record, queries []query) error {
	avgChunk := map[string]int{}
	chunkTexts := map[string]bool{}
	embedChars := 0
	for path, r := range records {
		chunks, err := search.Chunks(path, []byte(r.Raw))
		if err != nil || len(chunks) == 0 {
			continue
		}
		total := 0
		for _, c := range chunks {
			total += len(c.Text)
			if !chunkTexts[c.Text] {
				chunkTexts[c.Text] = true
				embedChars += len(c.Text)
			}
		}
		avgChunk[path] = total / len(chunks)
	}

	jevChars, servedCount, reviewChars := 0, 0, 0
	for _, q := range queries {
		embedChars += len(q.Prompt)
		jevChars += len(q.Prompt)
		for _, r := range records {
			// Jev's question: the path, and an instruction wrapping the title and description.
			jevChars += len(r.Path) + len(r.Title) + len(r.Description) + 120
		}
		output, err := repo.search(search.Deps{Embedder: flatEmbedder{}, Scorer: zeroScorer{}, Clock: systemClock{}}, q)
		if err != nil {
			return err
		}
		shown := make([]served, 0, len(output.Records))
		estimated := 0
		for _, hit := range output.Records {
			shown = append(shown, served{Record: records[hit.Path]})
			servedCount++
			estimated += avgChunk[hit.Path] + len("Excerpt:\n\n")
		}
		reviewChars += messagesLength(reviewMessages(q.Prompt, shown)) + estimated
	}

	fmt.Fprintf(w, "%d queries, %d records in the store; no network.\n\n", len(queries), len(records))
	fmt.Fprintf(w, "Search served at least %d records (%.1f per query): this run scores nothing, so a real one also serves what Jev scores above 0.5.\n\n",
		servedCount, float64(servedCount)/float64(max(len(queries), 1)))
	fmt.Fprintln(w, "| Call | Calls | ~Input tokens |")
	fmt.Fprintln(w, "| --- | --- | --- |")
	fmt.Fprintf(w, "| Embeddings | %d | %d (at most: the first search embeds the store, then only what the cache lacks) |\n", len(queries), tokens(embedChars))
	fmt.Fprintf(w, "| Jev | %d | %d |\n", len(queries), tokens(jevChars))
	fmt.Fprintf(w, "| Reviewer | %d | %d |\n", len(queries), tokens(reviewChars))
	return nil
}

func messagesLength(messages []message) int {
	total := 0
	for _, m := range messages {
		total += len(m.Content)
	}
	return total
}
