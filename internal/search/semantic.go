package search

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// scanSemantic is the meaning pass: every scoped record is cut into chunks
// (Chunks), the chunks and the semantic query are embedded in one call —
// the query last — and the top SemanticHits records by their best chunk are
// the semantic hits, each with that chunk's line and first line. A failed
// embedding request is embeddings-unavailable, naming where to look. A
// scoped record whose frontmatter does not parse has no chunks and no hit.
func scanSemantic(embedder Embedder, repo string, scope []scopedFile, semantic string) (map[string]Semantic, error) {
	var chunks []Chunk
	for _, file := range scope {
		raw, err := os.ReadFile(filepath.Join(repo, store.Root, filepath.FromSlash(file.Path)))
		if err != nil {
			return nil, err
		}
		recordChunks, err := Chunks(file.Path, raw)
		if err != nil {
			// A record whose frontmatter does not parse is validate's to
			// report; search leaves it out of the meaning pass and answers.
			continue
		}
		chunks = append(chunks, recordChunks...)
	}
	if len(chunks) == 0 {
		return map[string]Semantic{}, nil
	}

	texts := make([]string, 0, len(chunks)+1)
	for _, chunk := range chunks {
		texts = append(texts, chunk.Text)
	}
	texts = append(texts, semantic)
	vectors, err := embedder.Embed(texts)
	if err != nil {
		return nil, finding.Errorf(finding.CodeEmbeddingsUnavailable, "%v; see `openrecord embeddings status`", err)
	}
	if len(vectors) != len(texts) {
		return nil, finding.Errorf(finding.CodeEmbeddingsUnavailable,
			"embeddings: %d vectors for %d texts; see `openrecord embeddings status`", len(vectors), len(texts))
	}

	ranked, err := RankRecords(chunks, vectors[:len(chunks)], vectors[len(chunks)], SemanticHits)
	if err != nil {
		return nil, finding.Errorf(finding.CodeEmbeddingsUnavailable, "embeddings: %v; see `openrecord embeddings status`", err)
	}
	hits := make(map[string]Semantic, len(ranked))
	for _, record := range ranked {
		hits[record.Path] = Semantic{Line: record.Line, Text: firstLine(record.Text)}
	}
	return hits, nil
}

// firstLine keeps the line an agent would read out of a multi-line chunk.
func firstLine(snippet string) string {
	if index := strings.IndexByte(snippet, '\n'); index >= 0 {
		snippet = snippet[:index]
	}
	return strings.TrimSpace(snippet)
}
