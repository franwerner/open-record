package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

// gitStatusPorcelainUntracked is gitStatusPorcelain with untracked
// directories expanded to their files, the view ENV-4 is stated against.
func gitStatusPorcelainUntracked(t *testing.T, repo string) string {
	t.Helper()
	cmd := exec.Command("git", "status", "--porcelain", "--untracked-files=all")
	cmd.Dir = repo
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git status failed: %v\n%s", err, out)
	}
	return string(out)
}

func nonEmptyLines(text string) []string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// TestProcessEnvBeatsDotenv is scenario (d): a key set by both layers
// resolves to the process value, and `embeddings status` says so.
func TestProcessEnvBeatsDotenv(t *testing.T) {
	repo := harness.Project(t)
	embeddings := harness.StubEmbeddings(t)
	if err := os.WriteFile(filepath.Join(repo, ".openrecord", ".env"),
		[]byte("OPENRECORD_EMBEDDINGS_ENDPOINT=http://127.0.0.1:1/from-dotenv\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, stdout, _ := harness.RunWith(t, repo, embeddings.Env, "embeddings", "status")
	var report struct {
		Endpoint string            `json:"endpoint"`
		Sources  map[string]string `json:"sources"`
	}
	if err := json.Unmarshal([]byte(stdout), &report); err != nil {
		t.Fatalf("status is not valid JSON: %v\n%s", err, stdout)
	}
	if strings.Contains(report.Endpoint, "from-dotenv") || report.Sources["endpoint"] != "env" {
		t.Errorf("endpoint = %q from %q, want the process value to win over .env", report.Endpoint, report.Sources["endpoint"])
	}
}

// TestMalformedEnvFailsAnyCommandWithExitTwo is scenario (h).
func TestMalformedEnvFailsAnyCommandWithExitTwo(t *testing.T) {
	repo := harness.Project(t)
	if err := os.WriteFile(filepath.Join(repo, ".openrecord", ".env"), []byte("export K=v\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := harness.Run(t, repo, "embeddings", "status")
	if code != harness.ExitUsage {
		t.Fatalf("exit = %d, want %d (stderr: %s)", code, harness.ExitUsage, stderr)
	}
	if stdout != "" {
		t.Errorf("a malformed .env produced stdout: %s", stdout)
	}
	result := harness.Decode[harness.Finding](t, stderr)
	if result.Code != "usage" {
		t.Errorf("code = %q, want usage", result.Code)
	}
	if !strings.Contains(result.Message, ".openrecord/.env:1") {
		t.Errorf("message = %q, want it to name the file and the line", result.Message)
	}
}

// TestEmbeddingsStatusReportsSourcesButNeverValues is scenario (i).
func TestEmbeddingsStatusReportsSourcesButNeverValues(t *testing.T) {
	repo := harness.Project(t)
	if err := os.WriteFile(filepath.Join(repo, ".openrecord", ".env"), []byte("OPENROUTER_API_KEY=s3cret\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	embeddings := harness.StubEmbeddings(t)

	stdout := harness.MustRunWith(t, repo, embeddings.Env, "embeddings", "status")
	var report struct {
		Sources map[string]string `json:"sources"`
	}
	if err := json.Unmarshal([]byte(stdout), &report); err != nil {
		t.Fatalf("status is not valid JSON: %v", err)
	}
	if report.Sources["key"] != "dotenv" || report.Sources["endpoint"] != "env" {
		t.Errorf("sources = %v, want key dotenv and endpoint env", report.Sources)
	}
	if strings.Contains(stdout, "s3cret") {
		t.Error("the key leaked into embeddings status")
	}
}

// TestNewRecordIsVisibleToGitWhileEnvAndTheSearchCachesNeverAre is scenario
// (j): once `.env` exists and a search has stored itself and cached its
// vectors, a genuinely new record is the only thing left for git to report.
func TestNewRecordIsVisibleToGitWhileEnvAndTheSearchCachesNeverAre(t *testing.T) {
	repo := harness.Project(t)
	harness.GitInit(t, repo)

	if err := os.WriteFile(filepath.Join(repo, ".openrecord", ".env"), []byte("SOME_KEY=v\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	env := harness.MergeEnv(harness.StubEmbeddings(t).Env, harness.StubJev(t, nil, 0.5))
	harness.MustRunWith(t, repo, env, "search", "--for", "decisions/api",
		"--literal", "rate limit", "--semantic", "rate limiting", "--context", "a test")
	if _, err := os.Stat(filepath.Join(repo, ".openrecord", ".embeddings")); err != nil {
		t.Fatalf("the search cached no vectors: %v", err)
	}

	harness.GitCommitAll(t, repo, "baseline")

	bodyFile := filepath.Join(t.TempDir(), "body.md")
	body := "## Context\n\nThis test needs a genuinely new, tracked file.\n\n" +
		"## Decision\n\nWrite one record just for this test.\n\n" +
		"## Alternatives\n\n- None considered; this record exists only to be new.\n\n" +
		"## Consequences\n\nNone beyond existing for this one test.\n"
	if err := os.WriteFile(bodyFile, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	harness.MustRun(t, repo, "record", "write", "decisions/api/security/new-for-env-test.md",
		"--title", "New", "--description", "d", "--status", "accepted", "--body-file", bodyFile)

	status := gitStatusPorcelainUntracked(t, repo)
	lines := nonEmptyLines(status)
	if len(lines) != 1 {
		t.Fatalf("git status = %q, want exactly one entry (the new record)", status)
	}
	if !strings.Contains(lines[0], "decisions/api/security/new-for-env-test.md") {
		t.Errorf("the one listed entry is %q, want the new record", lines[0])
	}
}
