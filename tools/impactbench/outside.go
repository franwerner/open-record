package main

import (
	"fmt"

	"github.com/franwerner/open-record/internal/search"
)

// outsideSearch is a second search per task over the store minus impact's
// scope (every scoped record passed as --omit), with what the product never
// outputs: the meaning pass's score and Jev's score of every record it
// scoped, and each record's best part, so serving rules other than the
// product's can be compared on it afterwards.
type outsideSearch struct {
	Served   []string           `json:"served"`
	Literal  []string           `json:"literal"`
	Semantic map[string]float64 `json:"semantic"`
	Jev      map[string]float64 `json:"jev"`
	Parts    map[string]string  `json:"parts"`
}

// semanticScores is the meaning pass over every record not in exclude: each
// record's best chunk against whichever question fits it, as search scores
// it, and that chunk's text.
func semanticScores(embedder search.Embedder, records map[string]record, exclude map[string]bool, questions []string) (map[string]float64, map[string]string, error) {
	var chunks []search.Chunk
	for path, r := range records {
		if exclude[path] {
			continue
		}
		recordChunks, err := search.Chunks(path, []byte(r.Raw))
		if err != nil {
			continue
		}
		chunks = append(chunks, recordChunks...)
	}
	scores, parts := map[string]float64{}, map[string]string{}
	if len(chunks) == 0 {
		return scores, parts, nil
	}
	texts := make([]string, 0, len(chunks)+len(questions))
	for _, chunk := range chunks {
		texts = append(texts, chunk.Text)
	}
	texts = append(texts, questions...)
	vectors, err := embedder.Embed(texts)
	if err != nil {
		return nil, nil, err
	}
	if len(vectors) != len(texts) {
		return nil, nil, fmt.Errorf("%d vectors for %d texts", len(vectors), len(texts))
	}
	ranked, err := search.RankRecords(chunks, vectors[:len(chunks)], vectors[len(chunks):], len(chunks))
	if err != nil {
		return nil, nil, err
	}
	for _, r := range ranked {
		scores[r.Path], parts[r.Path] = r.Score, r.Text
	}
	return scores, parts, nil
}

// measureOutside runs the product's search with impact's scope omitted, then
// scores every record it scoped.
func (b *bench) measureOutside(in params, scope []string, repo string) (outsideSearch, error) {
	coordinates, err := search.Coordinates(nil)
	if err != nil {
		return outsideSearch{}, err
	}
	if b.scorer != nil {
		b.scorer.scores = nil
	}
	out, err := search.Run(b.deps, search.Request{
		For: []string{}, Coordinates: coordinates, Omit: scope,
		Literal: in.Literal, Questions: in.Questions, Context: in.Context,
		Repo: repo, Main: repo,
	})
	if err != nil {
		return outsideSearch{}, err
	}
	o := outsideSearch{}
	if b.scorer != nil {
		o.Jev = b.scorer.scores
	}
	for _, r := range out.Records {
		o.Served = append(o.Served, r.Path)
		if r.Literal != nil {
			o.Literal = append(o.Literal, r.Path)
		}
	}
	o.Semantic, o.Parts, err = semanticScores(b.deps.Embedder, b.records, set(scope), in.Questions)
	return o, err
}
