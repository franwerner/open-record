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
// the semantic hits, each with that chunk's line and first line. Every
// scoped record's best chunk, whole, is also returned as its part, from the
// same vectors. A failed embedding request is embeddings-unavailable, naming
// where to look. A scoped record whose frontmatter does not parse has no
// chunks, no hit and no part.
func scanSemantic(embedder Embedder, repo string, scope []scopedFile, semantic string) (map[string]Semantic, map[string]Part, error) {
	var chunks []Chunk
	for _, file := range scope {
		raw, err := os.ReadFile(filepath.Join(repo, store.Root, filepath.FromSlash(file.Path)))
		if err != nil {
			return nil, nil, err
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
		return map[string]Semantic{}, map[string]Part{}, nil
	}

	texts := make([]string, 0, len(chunks)+1)
	for _, chunk := range chunks {
		texts = append(texts, chunk.Text)
	}
	texts = append(texts, semantic)
	vectors, err := embedder.Embed(texts)
	if err != nil {
		return nil, nil, finding.Errorf(finding.CodeEmbeddingsUnavailable, "%v; see `openrecord embeddings status`", err)
	}
	if len(vectors) != len(texts) {
		return nil, nil, finding.Errorf(finding.CodeEmbeddingsUnavailable,
			"embeddings: %d vectors for %d texts; see `openrecord embeddings status`", len(vectors), len(texts))
	}

	// Every record ranked, so each one's best chunk is known: the first
	// SemanticHits are the semantic hits, and every one gets its part.
	ranked, err := RankRecords(chunks, vectors[:len(chunks)], vectors[len(chunks)], len(chunks))
	if err != nil {
		return nil, nil, finding.Errorf(finding.CodeEmbeddingsUnavailable, "embeddings: %v; see `openrecord embeddings status`", err)
	}
	hits := make(map[string]Semantic, SemanticHits)
	parts := make(map[string]Part, len(ranked))
	for index, record := range ranked {
		if index < SemanticHits {
			hits[record.Path] = Semantic{Line: record.Line, Text: firstLine(record.Text)}
		}
		parts[record.Path] = Part{Line: record.Line, Text: record.Text}
	}
	return hits, parts, nil
}

// firstLine keeps the line an agent would read out of a multi-line chunk.
func firstLine(snippet string) string {
	if index := strings.IndexByte(snippet, '\n'); index >= 0 {
		snippet = snippet[:index]
	}
	return strings.TrimSpace(snippet)
}
