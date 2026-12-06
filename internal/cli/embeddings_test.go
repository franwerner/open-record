package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/store"
)

type embeddingsStatusReport struct {
	APIKey        bool   `json:"api_key"`
	Reachable     bool   `json:"reachable"`
	Model         string `json:"model"`
	Endpoint      string `json:"endpoint"`
	Trouble       string `json:"trouble,omitempty"`
	CacheDir      string `json:"cache_dir"`
	CachedVectors int    `json:"cached_vectors"`
	Sources       struct {
		Key      string `json:"key"`
		Endpoint string `json:"endpoint"`
	} `json:"sources"`
}

func TestEmbeddingsStatusWithNoKeySendsNoRequest(t *testing.T) {
	repo := t.TempDir()
	var called bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer server.Close()
	unsetenv(t, "OPENROUTER_API_KEY")
	t.Setenv("OPENRECORD_EMBEDDINGS_ENDPOINT", server.URL)

	code, stdout, _ := runIn(t, repo, "embeddings", "status")
	if code == exitOK {
		t.Error("embeddings status with no key exited 0")
	}
	report := decode[embeddingsStatusReport](t, stdout)
	if report.APIKey || report.Reachable || called {
		t.Errorf("report = %+v, called = %v; want no key, not reachable, nothing sent", report, called)
	}
	if report.Endpoint != server.URL || report.Model != "openai/text-embedding-3-small" {
		t.Errorf("endpoint/model = %q/%q", report.Endpoint, report.Model)
	}
	if report.Sources.Key != "unset" || report.Sources.Endpoint != "env" {
		t.Errorf("sources = %+v, want key unset and endpoint env", report.Sources)
	}
}

func TestEmbeddingsStatusHealthyReportsTheCacheAndNeverTheKey(t *testing.T) {
	repo := t.TempDir()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"index": 0, "embedding": []float32{1}}}})
	}))
	defer server.Close()
	t.Setenv("OPENROUTER_API_KEY", "a-secret-key")
	t.Setenv("OPENRECORD_EMBEDDINGS_ENDPOINT", server.URL)
	cache := filepath.Join(repo, store.Root, ".embeddings")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.f32", "b.f32", ".gitignore"} {
		if err := os.WriteFile(filepath.Join(cache, name), []byte("1234"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	code, stdout, _ := runIn(t, repo, "embeddings", "status")
	if code != exitOK {
		t.Fatalf("exit %d, want 0: %s", code, stdout)
	}
	report := decode[embeddingsStatusReport](t, stdout)
	if !report.APIKey || !report.Reachable || report.Trouble != "" {
		t.Errorf("report = %+v, want a key, reachable and no trouble", report)
	}
	if report.CacheDir != cache || report.CachedVectors != 2 {
		t.Errorf("cache = %q holding %d, want %q holding 2", report.CacheDir, report.CachedVectors, cache)
	}
	if report.Sources.Key != "env" {
		t.Errorf("sources = %+v", report.Sources)
	}
	if strings.Contains(stdout, "a-secret-key") {
		t.Error("the key appears in the report")
	}
}
