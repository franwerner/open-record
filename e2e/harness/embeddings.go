package harness

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// Embeddings is a local embeddings double: it answers every text with
// {0, 1}, or {1, 0} when the text contains one of near (case-insensitive), so
// a test decides which chunks rank first by what they say. It records every
// request's texts and Authorization header.
type Embeddings struct {
	// Env points the binary at the double and gives it a HOME of its own;
	// combine it with StubJev's, which carries the key, through MergeEnv.
	Env []string

	mu       sync.Mutex
	requests int
	texts    []string
	auth     []string
}

// StubEmbeddings starts an Embeddings double for the running test.
func StubEmbeddings(t *testing.T, near ...string) *Embeddings {
	t.Helper()
	double := &Embeddings{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Input []string `json:"input"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		double.mu.Lock()
		double.requests++
		double.texts = append(double.texts, body.Input...)
		double.auth = append(double.auth, r.Header.Get("Authorization"))
		double.mu.Unlock()
		data := make([]map[string]any, len(body.Input))
		for index, text := range body.Input {
			vector := []float32{0, 1}
			for _, marker := range near {
				if strings.Contains(strings.ToLower(text), strings.ToLower(marker)) {
					vector = []float32{1, 0}
				}
			}
			data[index] = map[string]any{"index": index, "embedding": vector}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
	t.Cleanup(server.Close)
	double.Env = []string{"OPENRECORD_EMBEDDINGS_ENDPOINT=" + server.URL, "HOME=" + t.TempDir()}
	return double
}

// Requests is how many requests the double has answered.
func (e *Embeddings) Requests() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.requests
}

// Texts is every text the double was sent, in order.
func (e *Embeddings) Texts() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]string(nil), e.texts...)
}

// Authorization is the Authorization header of every request, in order.
func (e *Embeddings) Authorization() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]string(nil), e.auth...)
}
