package embeddings

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// fakeServer answers like an OpenAI-compatible embeddings endpoint: one
// vector per input, [len(input), position], in order. answer, when set,
// replaces the whole response. Every request's inputs are recorded.
type fakeServer struct {
	mu       sync.Mutex
	requests [][]string
	auth     []string
	models   []string
	answer   func(w http.ResponseWriter, inputs []string)
}

func (f *fakeServer) start(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Model string   `json:"model"`
			Input []string `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		f.mu.Lock()
		f.requests = append(f.requests, body.Input)
		f.auth = append(f.auth, r.Header.Get("Authorization"))
		f.models = append(f.models, body.Model)
		f.mu.Unlock()
		if f.answer != nil {
			f.answer(w, body.Input)
			return
		}
		writeData(w, body.Input, func(index int, text string) []float32 {
			return []float32{float32(len(text)), float32(index)}
		})
	}))
	t.Cleanup(server.Close)
	return server
}

func (f *fakeServer) sent() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var all []string
	for _, request := range f.requests {
		all = append(all, request...)
	}
	return all
}

func writeData(w http.ResponseWriter, inputs []string, vector func(int, string) []float32) {
	type item struct {
		Index     int       `json:"index"`
		Embedding []float32 `json:"embedding"`
	}
	data := make([]item, len(inputs))
	// Reverse order on purpose: the client must place vectors by index.
	for i := range inputs {
		position := len(inputs) - 1 - i
		data[i] = item{Index: position, Embedding: vector(position, inputs[position])}
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
}

func newClient(t *testing.T, server *httptest.Server) Client {
	t.Helper()
	return Client{Endpoint: server.URL, Key: "sk-secret-key", CacheDir: filepath.Join(t.TempDir(), "embeddings")}
}

func TestEmbedReturnsOneVectorPerTextInOrderWithBearerAuth(t *testing.T) {
	fake := &fakeServer{}
	client := newClient(t, fake.start(t))
	vectors, err := client.Embed(context.Background(), []string{"a", "bbb", "cc"})
	if err != nil {
		t.Fatal(err)
	}
	want := [][]float32{{1, 0}, {3, 1}, {2, 2}}
	if len(vectors) != len(want) {
		t.Fatalf("got %d vectors, want %d", len(vectors), len(want))
	}
	for i := range want {
		if vectors[i][0] != want[i][0] || vectors[i][1] != want[i][1] {
			t.Errorf("vector %d = %v, want %v", i, vectors[i], want[i])
		}
	}
	if fake.auth[0] != "Bearer sk-secret-key" {
		t.Errorf("Authorization = %q", fake.auth[0])
	}
	if fake.models[0] != Model {
		t.Errorf("model = %q, want %q", fake.models[0], Model)
	}
}

func TestEmbedDoesNotResendCachedTexts(t *testing.T) {
	fake := &fakeServer{}
	client := newClient(t, fake.start(t))
	if _, err := client.Embed(context.Background(), []string{"one", "two"}); err != nil {
		t.Fatal(err)
	}
	vectors, err := client.Embed(context.Background(), []string{"two", "three", "one"})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(fake.sent(), ","); got != "one,two,three" {
		t.Errorf("texts sent = %q, want one,two,three", got)
	}
	if vectors[0][0] != 3 || vectors[2][0] != 3 || vectors[1][0] != 5 {
		t.Errorf("vectors = %v", vectors)
	}
}

func TestADifferentModelDoesNotReuseAnotherModelsVectors(t *testing.T) {
	fake := &fakeServer{}
	client := newClient(t, fake.start(t))
	if _, err := client.Embed(context.Background(), []string{"same"}); err != nil {
		t.Fatal(err)
	}
	other := client
	other.model = "another/model"
	if _, err := other.Embed(context.Background(), []string{"same"}); err != nil {
		t.Fatal(err)
	}
	if len(fake.requests) != 2 {
		t.Fatalf("requests = %d, want 2: the other model must not read this model's vector", len(fake.requests))
	}
	if fake.models[1] != "another/model" {
		t.Errorf("second request's model = %q", fake.models[1])
	}
}

func TestEmbedSplitsRequestsIntoBatches(t *testing.T) {
	fake := &fakeServer{}
	client := newClient(t, fake.start(t))
	client.Batch = 2
	vectors, err := client.Embed(context.Background(), []string{"a", "b", "c", "d", "e"})
	if err != nil {
		t.Fatal(err)
	}
	if len(vectors) != 5 {
		t.Fatalf("got %d vectors", len(vectors))
	}
	var sizes []int
	for _, request := range fake.requests {
		sizes = append(sizes, len(request))
	}
	if len(sizes) != 3 || sizes[0] != 2 || sizes[1] != 2 || sizes[2] != 1 {
		t.Errorf("batch sizes = %v, want [2 2 1]", sizes)
	}
}

func TestEmbedDefaultBatchIs64(t *testing.T) {
	fake := &fakeServer{}
	client := newClient(t, fake.start(t))
	texts := make([]string, 65)
	for i := range texts {
		texts[i] = strings.Repeat("x", i+1)
	}
	if _, err := client.Embed(context.Background(), texts); err != nil {
		t.Fatal(err)
	}
	if len(fake.requests) != 2 || len(fake.requests[0]) != 64 {
		t.Errorf("requests = %d, first holds %d texts; want 2 and 64", len(fake.requests), len(fake.requests[0]))
	}
}

func TestBadResponsesAreErrorsAndWriteNoCache(t *testing.T) {
	cases := map[string]struct {
		answer func(w http.ResponseWriter, inputs []string)
		want   string
	}{
		"wrong count": {
			answer: func(w http.ResponseWriter, inputs []string) {
				writeData(w, inputs[:len(inputs)-1], func(int, string) []float32 { return []float32{1} })
			},
			want: "returned 1 vectors for 2 inputs",
		},
		"bad index": {
			answer: func(w http.ResponseWriter, _ []string) {
				_, _ = w.Write([]byte(`{"data":[{"index":0,"embedding":[1]},{"index":7,"embedding":[1]}]}`))
			},
			want: "index 7",
		},
		"duplicate index": {
			answer: func(w http.ResponseWriter, _ []string) {
				_, _ = w.Write([]byte(`{"data":[{"index":0,"embedding":[1]},{"index":0,"embedding":[1]}]}`))
			},
			want: "index 0",
		},
		"empty vector": {
			answer: func(w http.ResponseWriter, _ []string) {
				_, _ = w.Write([]byte(`{"data":[{"index":0,"embedding":[1]},{"index":1,"embedding":[]}]}`))
			},
			want: "index 1",
		},
		"non-200": {
			answer: func(w http.ResponseWriter, _ []string) {
				http.Error(w, `{"error":{"message":"rate limited"}}`, http.StatusTooManyRequests)
			},
			want: "HTTP 429",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			fake := &fakeServer{answer: tc.answer}
			client := newClient(t, fake.start(t))
			_, err := client.Embed(context.Background(), []string{"first", "second"})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want one containing %q", err, tc.want)
			}
			if strings.Contains(err.Error(), client.Key) {
				t.Errorf("error exposes the key: %v", err)
			}
			count, countErr := CachedVectors(client.CacheDir)
			if countErr != nil {
				t.Fatal(countErr)
			}
			if count != 0 {
				t.Errorf("cached vectors after a failed batch = %d, want 0", count)
			}
		})
	}
}

func TestEmbedLeavesNoTemporaryFilesAndCreatesTheGitignore(t *testing.T) {
	fake := &fakeServer{}
	client := newClient(t, fake.start(t))
	if _, err := os.Stat(client.CacheDir); !os.IsNotExist(err) {
		t.Fatalf("cache directory exists before the first write: %v", err)
	}
	if _, err := client.Embed(context.Background(), []string{"a", "b", "c"}); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(client.CacheDir)
	if err != nil {
		t.Fatal(err)
	}
	var vectors int
	for _, entry := range entries {
		switch {
		case entry.Name() == ".gitignore":
		case strings.HasSuffix(entry.Name(), ".f32"):
			vectors++
		default:
			t.Errorf("unexpected file left in the cache: %s", entry.Name())
		}
	}
	if vectors != 3 {
		t.Errorf("vector files = %d, want 3", vectors)
	}
	ignore, err := os.ReadFile(filepath.Join(client.CacheDir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	if string(ignore) != "*\n" {
		t.Errorf(".gitignore = %q, want %q", ignore, "*\n")
	}
}

func TestCachedVectorsCounts(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent")
	if count, err := CachedVectors(missing); err != nil || count != 0 {
		t.Fatalf("CachedVectors(missing) = %d, %v; want 0, nil", count, err)
	}
	fake := &fakeServer{}
	client := newClient(t, fake.start(t))
	if _, err := client.Embed(context.Background(), []string{"a", "b", "a"}); err != nil {
		t.Fatal(err)
	}
	count, err := CachedVectors(client.CacheDir)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Errorf("CachedVectors = %d, want 2 (the .gitignore is not a vector; a repeated text is one vector)", count)
	}
}

func TestFromEnv(t *testing.T) {
	env := func(values map[string]string) func(string) string {
		return func(name string) string { return values[name] }
	}
	cache := t.TempDir()

	if _, err := FromEnv(env(map[string]string{"OPENROUTER_API_KEY": "  "}), cache); err == nil {
		t.Error("FromEnv accepted an empty key")
	}

	client, err := FromEnv(env(map[string]string{"OPENROUTER_API_KEY": "sk-k"}), cache)
	if err != nil {
		t.Fatal(err)
	}
	if client.Endpoint != DefaultEndpoint || client.Key != "sk-k" || client.CacheDir != cache {
		t.Errorf("client = %+v", client)
	}

	_, err = FromEnv(env(map[string]string{
		"OPENROUTER_API_KEY":             "sk-k",
		"OPENRECORD_EMBEDDINGS_ENDPOINT": "http://example.com/v1/embeddings",
	}), cache)
	if err == nil || !strings.Contains(err.Error(), "OPENRECORD_EMBEDDINGS_ENDPOINT") {
		t.Errorf("err = %v, want a refusal naming OPENRECORD_EMBEDDINGS_ENDPOINT", err)
	}

	for _, override := range []string{"http://127.0.0.1:9/v1/embeddings", "http://localhost:9/e", "https://example.com/e"} {
		client, err := FromEnv(env(map[string]string{"OPENROUTER_API_KEY": "sk-k", "OPENRECORD_EMBEDDINGS_ENDPOINT": override}), cache)
		if err != nil || client.Endpoint != override {
			t.Errorf("override %q: endpoint %q, err %v", override, client.Endpoint, err)
		}
	}
}

func TestProbeSendsNothingWithoutAKey(t *testing.T) {
	fake := &fakeServer{}
	client := newClient(t, fake.start(t))
	client.Key = ""
	status := client.Probe(context.Background())
	if len(fake.requests) != 0 {
		t.Errorf("Probe sent %d requests without a key", len(fake.requests))
	}
	if status.APIKey || status.Reachable {
		t.Errorf("status = %+v", status)
	}
	if status.Model != Model || status.Endpoint != client.Endpoint {
		t.Errorf("status = %+v", status)
	}
}

func TestProbeReportsReachableAndNeverTheKey(t *testing.T) {
	fake := &fakeServer{}
	client := newClient(t, fake.start(t))
	status := client.Probe(context.Background())
	if !status.APIKey || !status.Reachable || status.Trouble != "" {
		t.Errorf("status = %+v", status)
	}
	if len(fake.requests) != 1 || len(fake.requests[0]) != 1 {
		t.Errorf("requests = %v, want one minimal request", fake.requests)
	}
	if count, _ := CachedVectors(client.CacheDir); count != 0 {
		t.Errorf("Probe cached %d vectors, want 0", count)
	}

	failing := &fakeServer{answer: func(w http.ResponseWriter, _ []string) {
		http.Error(w, "bad key sk-secret-key", http.StatusUnauthorized)
	}}
	client = newClient(t, failing.start(t))
	status = client.Probe(context.Background())
	if status.Reachable || !strings.Contains(status.Trouble, "401") {
		t.Errorf("status = %+v", status)
	}
	encoded, err := json.Marshal(status)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), client.Key) {
		t.Errorf("status exposes the key: %s", encoded)
	}
}
