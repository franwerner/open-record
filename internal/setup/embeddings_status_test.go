package setup

import (
	"errors"
	"testing"

	"github.com/franwerner/open-record/internal/projectenv"
)

func TestEmbeddingsStatusReportsTheCacheAndSourcesWithoutTheKey(t *testing.T) {
	embeddings := &fakeEmbeddings{state: EmbeddingsState{APIKey: true, Reachable: true, Model: "m"}, cached: 7}
	vars := projectenv.Merge([]string{"OPENROUTER_API_KEY=secret"}, map[string]string{"OPENRECORD_EMBEDDINGS_ENDPOINT": "http://127.0.0.1:1"})
	report, err := EmbeddingsStatus(Deps{Embeddings: embeddings}, EmbeddingsStatusInput{CacheDir: "/main/.openrecord/.embeddings", Vars: vars})
	if err != nil {
		t.Fatal(err)
	}
	if embeddings.probeKey != "secret" {
		t.Errorf("probed with key %q, want the merged key", embeddings.probeKey)
	}
	if embeddings.countedIn != "/main/.openrecord/.embeddings" {
		t.Errorf("counted vectors in %q, want the cache directory", embeddings.countedIn)
	}
	want := EmbeddingsReport{
		EmbeddingsState: EmbeddingsState{APIKey: true, Reachable: true, Model: "m", Endpoint: "http://127.0.0.1:1"},
		CacheDir:        "/main/.openrecord/.embeddings",
		CachedVectors:   7,
		Sources:         EmbeddingsSources{Key: "env", Endpoint: "dotenv"},
	}
	if report != want || !report.Ready() {
		t.Errorf("report = %+v, want %+v and ready", report, want)
	}
}

// Not ready is still a report: no key, or an endpoint that did not answer.
func TestEmbeddingsStatusIsNotReadyWithoutAKeyOrAnAnswer(t *testing.T) {
	embeddings := &fakeEmbeddings{}
	report, err := EmbeddingsStatus(Deps{Embeddings: embeddings}, EmbeddingsStatusInput{CacheDir: "/c", Vars: projectenv.Merge(nil, nil)})
	if err != nil {
		t.Fatal(err)
	}
	if embeddings.probeKey != "" || report.Ready() {
		t.Errorf("key %q, ready %v; want no key and not ready", embeddings.probeKey, report.Ready())
	}
	if report.Sources != (EmbeddingsSources{Key: "unset", Endpoint: "unset"}) {
		t.Errorf("sources = %+v", report.Sources)
	}

	unreachable := &fakeEmbeddings{state: EmbeddingsState{APIKey: true, Trouble: "timeout"}}
	report, _ = EmbeddingsStatus(Deps{Embeddings: unreachable}, EmbeddingsStatusInput{CacheDir: "/c", Vars: projectenv.Merge([]string{"OPENROUTER_API_KEY=k"}, nil)})
	if report.Ready() {
		t.Error("an endpoint that did not answer reported ready")
	}
}

func TestEmbeddingsStatusRefusesAnInvalidEndpointBeforeProbing(t *testing.T) {
	embeddings := &fakeEmbeddings{}
	_, err := EmbeddingsStatus(Deps{Embeddings: embeddings}, EmbeddingsStatusInput{CacheDir: "/c", Vars: projectenv.Merge([]string{"OPENRECORD_EMBEDDINGS_ENDPOINT=bad"}, nil)})
	wantUsage(t, err, "endpoint bad is not a URL")
	if embeddings.probed {
		t.Error("probed an endpoint that did not validate")
	}
}

func TestEmbeddingsStatusFailsWhenTheCacheCannotBeRead(t *testing.T) {
	embeddings := &fakeEmbeddings{cachedErr: errors.New("permission denied")}
	_, err := EmbeddingsStatus(Deps{Embeddings: embeddings}, EmbeddingsStatusInput{CacheDir: "/c", Vars: projectenv.Merge(nil, nil)})
	wantUsage(t, err, "reading /c: permission denied")
}
