package search

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

// Every scenario here scopes into the `api` component of e2e/fixture/project, whose
// records are real and checked in — so a literal match is a genuine one, not
// a fixture built just for this test.
const searchTerm = "rate limit"

const (
	gatewayTitle = "Rate limiting is applied at the gateway"
	quotasTitle  = "Whether a key can have its own quota"
)

// TestSearchServesAndStoresEndToEnd drives a full, successful search against
// the real fixture and checks every externally visible consequence: the
// output shape, the stored search file on disk, that it is a snapshot (a
// later edit to the file does not change it), and that it is invisible to
// git and to the other commands' own scope.
func TestSearchServesAndStoresEndToEnd(t *testing.T) {
	repo := harness.Project(t)
	embeddings := harness.StubEmbeddings(t, "rate limit")
	env := harness.MergeEnv(embeddings.Env, harness.StubJev(t, map[string]float64{
		gatewayTitle: 0.9,
		quotasTitle:  0.1,
	}, 0.05))

	code, stdout, stderr := harness.RunWith(t, repo, env, "search", "--for", "decisions/api",
		"--literal", searchTerm, "--semantic", "rate limiting policy",
		"--context", "adding a per-user rate limit")
	if code != harness.ExitOK {
		t.Fatalf("search failed: %d\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
	report := harness.Decode[harness.SearchOutput](t, stdout)
	if report.ID == "" || report.Model == "" {
		t.Fatalf("missing id or model: %+v", report)
	}

	var gateway *harness.SearchRecord
	for index := range report.Records {
		if report.Records[index].Path == "decisions/api/security/rate-limits/at-the-gateway.md" {
			gateway = &report.Records[index]
		}
	}
	if gateway == nil {
		t.Fatalf("the record both the literal term and the top score favour is missing: %+v", report.Records)
	}
	if gateway.Literal == nil || gateway.Literal.Hits == 0 {
		t.Errorf("the literal hit was not recorded: %+v", gateway)
	}
	// Its header — title and description — says "rate limit", like the
	// query, so it is the record's best chunk: line 1, the title.
	if gateway.Semantic == nil || gateway.Semantic.Line != 1 || gateway.Semantic.Text != gatewayTitle {
		t.Errorf("semantic = %+v, want line 1 and the title %q", gateway.Semantic, gatewayTitle)
	}
	texts := embeddings.Texts()
	if len(texts) == 0 || texts[len(texts)-1] != "rate limiting policy" {
		t.Errorf("the last text embedded is not the --semantic query: %q", texts)
	}
	for _, text := range texts {
		if strings.Contains(text, "body-hash") || strings.Contains(text, "status: ") {
			t.Errorf("frontmatter was embedded: %q", text)
		}
	}

	// The vectors are cached in the main checkout's store: the same search
	// again sends nothing to the embeddings endpoint.
	sent := embeddings.Requests()
	harness.MustRunWith(t, repo, env, "search", "--for", "decisions/api",
		"--literal", searchTerm, "--semantic", "rate limiting policy",
		"--context", "adding a per-user rate limit")
	if again := embeddings.Requests(); again != sent {
		t.Errorf("a second identical search sent %d more embeddings requests, want none", again-sent)
	}

	// The stored search exists, under the id the output named.
	storedPath := filepath.Join(repo, ".openrecord", ".searches", report.ID+".json")
	raw, err := os.ReadFile(storedPath)
	if err != nil {
		t.Fatalf("no stored search at %s: %v", storedPath, err)
	}
	var stored struct {
		Served []struct {
			Path    string `json:"path"`
			Content string `json:"content"`
		} `json:"served"`
	}
	if err := json.Unmarshal(raw, &stored); err != nil {
		t.Fatalf("stored search is not valid JSON: %v", err)
	}
	var servedGateway *struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	for index := range stored.Served {
		if stored.Served[index].Path == "decisions/api/security/rate-limits/at-the-gateway.md" {
			servedGateway = &stored.Served[index]
		}
	}
	if servedGateway == nil || servedGateway.Content == "" {
		t.Fatalf("the served record's full content was not stored: %+v", stored)
	}

	// A snapshot: editing the file after the search must not change what was
	// stored.
	live := filepath.Join(repo, ".openrecord", "decisions", "api", "security", "rate-limits", "at-the-gateway.md")
	if err := os.WriteFile(live, []byte(servedGateway.Content+"\nedited after the search\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	reread, err := os.ReadFile(storedPath)
	if err != nil {
		t.Fatal(err)
	}
	var restored struct {
		Served []struct {
			Path    string `json:"path"`
			Content string `json:"content"`
		} `json:"served"`
	}
	if err := json.Unmarshal(reread, &restored); err != nil {
		t.Fatal(err)
	}
	var rerereadGateway string
	for _, entry := range restored.Served {
		if entry.Path == "decisions/api/security/rate-limits/at-the-gateway.md" {
			rerereadGateway = entry.Content
		}
	}
	if rerereadGateway != servedGateway.Content || strings.Contains(rerereadGateway, "edited after the search") {
		t.Error("the stored snapshot changed after the live file was edited")
	}

	// git never sees it: --porcelain omits an ignored path by default, the
	// same view a plain `git status` gives a person.
	harness.GitInit(t, repo)
	status := harness.GitStatusPorcelain(t, repo)
	if strings.Contains(status, ".searches") || strings.Contains(status, ".embeddings") {
		t.Errorf("git status lists the stored search or the vector cache: %s", status)
	}
}

// TestSearchIsInvisibleToOtherCommands checks that validate, map and grep
// produce byte-identical output whether or not a stored search exists.
func TestSearchIsInvisibleToOtherCommands(t *testing.T) {
	repo := harness.Project(t)

	_, mapBefore, _ := harness.Run(t, repo, "map", "--for", "decisions/api")
	_, grepBefore, _ := harness.Run(t, repo, "grep", "rate limit", "--for", "decisions/api")
	_, validateBefore, _ := harness.Run(t, repo, "validate", "--for", "decisions/api")

	env := harness.MergeEnv(harness.StubEmbeddings(t).Env, harness.StubJev(t, nil, 0.5))
	code, _, stderr := harness.RunWith(t, repo, env, "search", "--for", "decisions/api",
		"--literal", searchTerm, "--semantic", "rate limiting", "--context", "a test")
	if code != harness.ExitOK {
		t.Fatalf("search failed: %s", stderr)
	}

	_, mapAfter, _ := harness.Run(t, repo, "map", "--for", "decisions/api")
	_, grepAfter, _ := harness.Run(t, repo, "grep", "rate limit", "--for", "decisions/api")
	_, validateAfter, _ := harness.Run(t, repo, "validate", "--for", "decisions/api")

	if mapBefore != mapAfter {
		t.Error("map's output changed after a stored search was created")
	}
	if grepBefore != grepAfter {
		t.Error("grep's output changed after a stored search was created")
	}
	if validateBefore != validateAfter {
		t.Error("validate's output changed after a stored search was created")
	}
}

// TestSearchFailsWhenKeyIsMissing checks the precondition order end to end:
// with no key set, neither the embeddings nor the Jev double sees a request,
// and the meaning pass, which runs first, names the fix.
func TestSearchFailsWhenKeyIsMissing(t *testing.T) {
	repo := harness.Project(t)
	var called bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer server.Close()
	embeddings := harness.StubEmbeddings(t)

	env := harness.MergeEnv(embeddings.Env,
		[]string{"OPENROUTER_API_KEY=", "OPENRECORD_JEV_ENDPOINT=" + server.URL})

	code, stdout, stderr := harness.RunWith(t, repo, env, "search", "--for", "decisions/api",
		"--literal", searchTerm, "--semantic", "rate limiting", "--context", "a test")
	if code == harness.ExitOK {
		t.Fatal("search ran with no key set")
	}
	if stdout != "" {
		t.Errorf("a failing search wrote to stdout: %s", stdout)
	}
	if called || embeddings.Requests() != 0 {
		t.Error("a request reached an endpoint despite no key being set")
	}
	result := harness.Decode[harness.Finding](t, stderr)
	if result.Code != "embeddings-unavailable" || !strings.Contains(result.Message, "openrecord embeddings status") {
		t.Errorf("stderr = %+v, want embeddings-unavailable naming `openrecord embeddings status`", result)
	}
}

// TestSearchFailsWhenEmbeddingsFail checks that a failing embeddings request
// fails the whole search before Jev is asked, with nothing stored.
func TestSearchFailsWhenEmbeddingsFail(t *testing.T) {
	repo := harness.Project(t)
	embeddings := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"unauthorised"}`, http.StatusUnauthorized)
	}))
	defer embeddings.Close()
	var jevCalled bool
	jevServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		jevCalled = true
	}))
	defer jevServer.Close()

	env := []string{
		"OPENROUTER_API_KEY=a-key",
		"OPENRECORD_EMBEDDINGS_ENDPOINT=" + embeddings.URL,
		"OPENRECORD_JEV_ENDPOINT=" + jevServer.URL,
	}
	code, stdout, stderr := harness.RunWith(t, repo, env, "search", "--for", "decisions/api",
		"--literal", searchTerm, "--semantic", "rate limiting", "--context", "a test")
	if code == harness.ExitOK {
		t.Fatal("search succeeded despite the embeddings request failing")
	}
	if stdout != "" {
		t.Errorf("a failing search wrote to stdout: %s", stdout)
	}
	if jevCalled {
		t.Error("Jev was asked after the meaning pass failed")
	}
	result := harness.Decode[harness.Finding](t, stderr)
	if result.Code != "embeddings-unavailable" || !strings.Contains(result.Message, "HTTP 401") {
		t.Errorf("stderr = %+v, want embeddings-unavailable naming the HTTP 401", result)
	}
	if entries, _ := os.ReadDir(filepath.Join(repo, ".openrecord", ".searches")); len(entries) != 0 {
		t.Errorf("a search was stored despite failing: %+v", entries)
	}
}

// TestSearchFailsWhenJevErrors checks that a failing Jev request fails the
// whole search, with nothing stored.
func TestSearchFailsWhenJevErrors(t *testing.T) {
	repo := harness.Project(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":{"code":"internal","message":"boom"}}`))
	}))
	defer server.Close()

	env := harness.MergeEnv(harness.StubEmbeddings(t).Env,
		[]string{"OPENROUTER_API_KEY=a-key", "OPENRECORD_JEV_ENDPOINT=" + server.URL})

	code, stdout, stderr := harness.RunWith(t, repo, env, "search", "--for", "decisions/api",
		"--literal", searchTerm, "--semantic", "rate limiting", "--context", "a test")
	if code == harness.ExitOK {
		t.Fatal("search succeeded despite every Jev request failing")
	}
	if stdout != "" {
		t.Errorf("a failing search wrote to stdout: %s", stdout)
	}
	result := harness.Decode[harness.Finding](t, stderr)
	if result.Code != "jev-unavailable" || !strings.Contains(result.Message, "jev status") {
		t.Errorf("stderr = %+v, want jev-unavailable naming `openrecord jev status`", result)
	}

	entries, _ := os.ReadDir(filepath.Join(repo, ".openrecord", ".searches"))
	if len(entries) != 0 {
		t.Errorf("a search was stored despite failing: %+v", entries)
	}
}

// TestSearchJevSeesOnlyTitlesAndDescriptions is the runtime check the
// published disclosure rests on: Jev receives the context plus only titles
// and descriptions — never a record's body — while the embeddings endpoint
// receives the record's own text, which is what it embeds.
func TestSearchJevSeesOnlyTitlesAndDescriptions(t *testing.T) {
	repo := harness.Project(t)
	embeddings := harness.StubEmbeddings(t)

	var capturedBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		capturedBody += string(raw)
		var body struct {
			Questions map[string]any `json:"questions"`
		}
		_ = json.Unmarshal(raw, &body)
		answers := make(map[string]map[string]float64, len(body.Questions))
		for name := range body.Questions {
			answers[name] = map[string]float64{"noul": 0.1}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"answers": answers})
	}))
	defer server.Close()
	jevEnv := []string{"OPENROUTER_API_KEY=a-key", "OPENRECORD_JEV_ENDPOINT=" + server.URL}

	context := "adding a per-user rate limit to the signup endpoint"
	code, stdout, stderr := harness.RunWith(t, repo, harness.MergeEnv(embeddings.Env, jevEnv), "search", "--for", "decisions/api",
		"--literal", searchTerm, "--semantic", "rate limiting", "--context", context)
	if code != harness.ExitOK {
		t.Fatalf("search failed: %d\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
	_ = harness.Decode[harness.SearchOutput](t, stdout)

	var sawBody bool
	for _, text := range embeddings.Texts() {
		if strings.HasPrefix(text, "## Context") {
			sawBody = true
		}
	}
	if !sawBody {
		t.Errorf("no record section was embedded: %q", embeddings.Texts())
	}

	if !strings.Contains(capturedBody, context) {
		t.Errorf("the Jev request does not carry the context: %s", capturedBody)
	}
	if strings.Contains(capturedBody, "Rejected:") || strings.Contains(capturedBody, "## Context") {
		t.Errorf("the Jev request carries record body text, which must never be sent: %s", capturedBody)
	}
}

// TestSearchReviewFlowEndToEnd exercises review open/mark/status against a
// search this test itself creates, and jev status against the same double.
func TestSearchReviewFlowEndToEnd(t *testing.T) {
	repo := harness.Project(t)
	env := harness.MergeEnv(harness.StubEmbeddings(t).Env, harness.StubJev(t, map[string]float64{
		gatewayTitle: 0.9,
	}, 0.5))

	stdout := harness.MustRunWith(t, repo, env, "search", "--for", "decisions/api",
		"--literal", searchTerm, "--semantic", "rate limiting", "--context", "a test")
	report := harness.Decode[harness.SearchOutput](t, stdout)
	if len(report.Records) == 0 {
		t.Fatal("nothing was served")
	}

	for _, record := range report.Records {
		harness.MustRunWith(t, repo, env, "review", "open", report.ID, record.Path)
	}
	for _, record := range report.Records {
		harness.MustRunWith(t, repo, env, "review", "mark", report.ID, record.Path, "--verdict", "unrelated")
	}
	code, statusOut, statusErr := harness.RunWith(t, repo, env, "review", "status", report.ID)
	if code != harness.ExitOK {
		t.Fatalf("review status failed once every served record was marked: %s", statusErr)
	}
	if !strings.Contains(statusOut, "completed_at") {
		t.Errorf("status does not report completed_at: %s", statusOut)
	}
}

// TestSearchReadsTheKeyFromDotenvWhenProcessEnvLacksIt is RS-1's "Key from
// .env" scenario, end to end: the key lives only in `.openrecord/.env`, the
// process environment genuinely never carries it (the environment below is
// the two endpoints and HOME only — no inherited key to fall back on), and
// both the embeddings and the Jev double must still receive it in the
// Authorization header.
func TestSearchReadsTheKeyFromDotenvWhenProcessEnvLacksIt(t *testing.T) {
	repo := harness.Project(t)

	var gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		var body struct {
			Questions map[string]any `json:"questions"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		answers := make(map[string]map[string]float64, len(body.Questions))
		for name := range body.Questions {
			answers[name] = map[string]float64{"noul": 0.5}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"answers": answers})
	}))
	defer server.Close()

	if err := os.WriteFile(filepath.Join(repo, ".openrecord", ".env"),
		[]byte("OPENROUTER_API_KEY=dotenv-only-key\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Deliberately no OPENROUTER_API_KEY entry here, so the subprocess the
	// binary runs in has no key at all except through the .env file just
	// written.
	embeddings := harness.StubEmbeddings(t)
	env := harness.MergeEnv(embeddings.Env, []string{"OPENRECORD_JEV_ENDPOINT=" + server.URL})

	code, stdout, stderr := harness.RunWith(t, repo, env, "search", "--for", "decisions/api",
		"--literal", searchTerm, "--semantic", "rate limiting", "--context", "a test")
	if code != harness.ExitOK {
		t.Fatalf("search failed: %d\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
	report := harness.Decode[harness.SearchOutput](t, stdout)
	if len(report.Records) == 0 {
		t.Fatal("nothing was served")
	}
	if gotAuth != "Bearer dotenv-only-key" {
		t.Errorf("authorization = %q, want the key declared only in .openrecord/.env", gotAuth)
	}
	for _, auth := range embeddings.Authorization() {
		if auth != "Bearer dotenv-only-key" {
			t.Errorf("embeddings authorization = %q, want the key declared only in .openrecord/.env", auth)
		}
	}
}

// TestJevStatusEndToEnd exercises `jev status` against a real double, for
// both a missing key and a healthy one.
func TestJevStatusEndToEnd(t *testing.T) {
	repo := harness.Project(t)

	code, stdout, _ := harness.RunWith(t, repo, []string{"OPENROUTER_API_KEY="}, "jev", "status")
	if code == harness.ExitOK {
		t.Error("jev status with no key exited 0")
	}
	var noKey struct {
		APIKey bool `json:"api_key"`
	}
	if err := json.Unmarshal([]byte(stdout), &noKey); err != nil || noKey.APIKey {
		t.Errorf("jev status with no key = %s", stdout)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Questions map[string]any `json:"questions"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		answers := make(map[string]map[string]float64, len(body.Questions))
		for name := range body.Questions {
			answers[name] = map[string]float64{"noul": 0.1}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"answers": answers})
	}))
	defer server.Close()

	code, stdout, stderr := harness.RunWith(t, repo, []string{"OPENROUTER_API_KEY=a-key", "OPENRECORD_JEV_ENDPOINT=" + server.URL}, "jev", "status")
	if code != harness.ExitOK {
		t.Fatalf("jev status healthy failed: %s", stderr)
	}
	var healthy struct {
		APIKey    bool `json:"api_key"`
		Reachable bool `json:"reachable"`
	}
	if err := json.Unmarshal([]byte(stdout), &healthy); err != nil || !healthy.APIKey || !healthy.Reachable {
		t.Errorf("jev status healthy = %s", stdout)
	}
}

// TestEmbeddingsStatusEndToEnd exercises `embeddings status` against a real
// double, for both a missing key and a healthy one, and its cache count after
// a search filled the cache.
func TestEmbeddingsStatusEndToEnd(t *testing.T) {
	repo := harness.Project(t)
	embeddings := harness.StubEmbeddings(t)

	type report struct {
		APIKey        bool   `json:"api_key"`
		Reachable     bool   `json:"reachable"`
		Model         string `json:"model"`
		Endpoint      string `json:"endpoint"`
		CacheDir      string `json:"cache_dir"`
		CachedVectors int    `json:"cached_vectors"`
		Sources       struct {
			Key      string `json:"key"`
			Endpoint string `json:"endpoint"`
		} `json:"sources"`
	}

	code, stdout, _ := harness.RunWith(t, repo, harness.MergeEnv(embeddings.Env, []string{"OPENROUTER_API_KEY="}), "embeddings", "status")
	if code == harness.ExitOK {
		t.Error("embeddings status with no key exited 0")
	}
	noKey := harness.Decode[report](t, stdout)
	if noKey.APIKey || noKey.Reachable || embeddings.Requests() != 0 {
		t.Errorf("embeddings status with no key = %s, %d requests", stdout, embeddings.Requests())
	}

	env := harness.MergeEnv(embeddings.Env, harness.StubJev(t, nil, 0.5))
	harness.MustRunWith(t, repo, env, "search", "--for", "decisions/api",
		"--literal", searchTerm, "--semantic", "rate limiting", "--context", "a test")

	code, stdout, stderr := harness.RunWith(t, repo, env, "embeddings", "status")
	if code != harness.ExitOK {
		t.Fatalf("embeddings status healthy failed: %s", stderr)
	}
	healthy := harness.Decode[report](t, stdout)
	if !healthy.APIKey || !healthy.Reachable || healthy.Model != "openai/text-embedding-3-small" {
		t.Errorf("embeddings status healthy = %s", stdout)
	}
	wantDir := filepath.Join(repo, ".openrecord", ".embeddings")
	if healthy.CacheDir != wantDir || healthy.CachedVectors == 0 {
		t.Errorf("cache = %q holding %d, want %q holding the search's vectors", healthy.CacheDir, healthy.CachedVectors, wantDir)
	}
	if healthy.Sources.Key != "env" || healthy.Sources.Endpoint != "env" || strings.Contains(stdout, "a-key") {
		t.Errorf("sources = %+v (and never the key): %s", healthy.Sources, stdout)
	}
}
