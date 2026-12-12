package governance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

// rankedImpact is the part of a ranked `impact --files` output these tests
// read.
type rankedImpact struct {
	Model  string `json:"model"`
	ID     string `json:"id"`
	Served []struct {
		Path string `json:"path"`
		Part *struct {
			Text string `json:"text"`
		} `json:"part"`
	} `json:"served"`
	Discarded []string `json:"discarded"`
}

// impactRecordSet is every record path an unranked `impact --files` names.
func impactRecordSet(t *testing.T, repo string, files ...string) []string {
	t.Helper()
	stdout := harness.MustRun(t, repo, append([]string{"impact", "--files"}, files...)...)
	var tree any
	if err := json.Unmarshal([]byte(stdout), &tree); err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	var walk func(any)
	walk = func(node any) {
		switch value := node.(type) {
		case map[string]any:
			if path, ok := value["path"].(string); ok && strings.HasSuffix(path, ".md") {
				found[path] = true
			}
			for _, child := range value {
				walk(child)
			}
		case []any:
			for _, child := range value {
				walk(child)
			}
		}
	}
	walk(tree)
	paths := make([]string, 0, len(found))
	for path := range found {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

// Task 28: given a task, impact --files ranks exactly the records it found —
// never one filed elsewhere — keeps its inventory, and stores the ranking as
// a search `review` can work through.
func TestImpactFilesRanksItsOwnRecordsAgainstTheTask(t *testing.T) {
	repo := impactFilesFixture(t)
	want := impactRecordSet(t, repo, "src/api/handlers/upload.go")

	embeddings := harness.StubEmbeddings(t, "50MB")
	env := harness.MergeEnv(embeddings.Env, harness.StubJev(t, map[string]float64{"Uploads are capped at 50MB": 0.9}, 0.1))
	stdout := harness.MustRunWith(t, repo, env, "impact", "--files", "src/api/handlers/upload.go",
		"--context", "raise the upload size limit", "--semantic", "how large an upload may be")

	var top map[string]json.RawMessage
	if err := json.Unmarshal([]byte(stdout), &top); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"files", "decisions", "specs", "model", "served", "discarded", "id"} {
		if _, ok := top[key]; !ok {
			t.Errorf("output lacks %q: %s", key, stdout)
		}
	}
	var out rankedImpact
	if err := json.Unmarshal([]byte(stdout), &out); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, record := range out.Served {
		got = append(got, record.Path)
		if record.Part == nil || record.Part.Text == "" {
			t.Errorf("served %s without its part", record.Path)
		}
	}
	got = append(got, out.Discarded...)
	sort.Strings(got)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("ranked %v, want exactly impact's records %v", got, want)
	}
	if len(out.Served) == 0 || out.Served[0].Path != "decisions/api/uploads/size-limit.md" {
		t.Errorf("served %v, want the size limit first", out.Served)
	}
	for _, text := range embeddings.Texts() {
		if strings.Contains(text, "disables itself") {
			t.Errorf("embedded a record impact never found: %q", text)
		}
	}

	// Unreviewed, status reports the search and exits 1 until every served
	// record is marked; what matters here is that review finds it.
	_, status, stderr := harness.Run(t, repo, "review", "status", out.ID)
	if !strings.Contains(status, `"id": "`+out.ID+`"`) || !strings.Contains(status, "decisions/api/uploads/size-limit.md") {
		t.Errorf("review status does not know the ranking %s: %s %s", out.ID, status, stderr)
	}
}

// Without a task, impact never reaches either model.
func TestImpactFilesWithoutATaskSendsNothing(t *testing.T) {
	repo := impactFilesFixture(t)
	embeddings := harness.StubEmbeddings(t)
	env := harness.MergeEnv(embeddings.Env, harness.StubJev(t, nil, 0.1))
	stdout := harness.MustRunWith(t, repo, env, "impact", "--files", "src/api/handlers/upload.go")
	if embeddings.Requests() != 0 {
		t.Errorf("embeddings called %d times without a task", embeddings.Requests())
	}
	for _, key := range []string{`"served"`, `"discarded"`, `"model"`} {
		if strings.Contains(stdout, key) {
			t.Errorf("unranked output carries %s: %s", key, stdout)
		}
	}
}

// Inside a session a ranked impact grants as a search does — never as an
// impact grant of every record it found.
func TestRankedImpactGrantsLikeASearch(t *testing.T) {
	repo := impactFilesFixture(t)
	embeddings := harness.StubEmbeddings(t)
	env := harness.MergeEnv(embeddings.Env, harness.StubJev(t, nil, 0.1), []string{"CLAUDE_CODE_SESSION_ID=session-28"})
	stdout := harness.MustRunWith(t, repo, env, "impact", "--files", "src/api/handlers/upload.go",
		"--context", "the task", "--semantic", "a query")
	var out rankedImpact
	if err := json.Unmarshal([]byte(stdout), &out); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(repo, ".openrecord", ".grants", "session-28")
	raw, err := os.ReadFile(filepath.Join(dir, "search-"+out.ID+".json"))
	if err != nil {
		t.Fatalf("no search grant for %s: %v", out.ID, err)
	}
	var grant struct {
		Records []string `json:"records"`
	}
	if err := json.Unmarshal(raw, &grant); err != nil {
		t.Fatal(err)
	}
	var served []string
	for _, record := range out.Served {
		served = append(served, record.Path)
	}
	sort.Strings(served)
	sort.Strings(grant.Records)
	if strings.Join(grant.Records, ",") != strings.Join(served, ",") {
		t.Errorf("granted %v, want exactly the served %v", grant.Records, served)
	}
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "impact-") {
			t.Errorf("a ranked impact wrote an impact grant: %s", entry.Name())
		}
	}
}

func TestImpactTaskFlagsUsage(t *testing.T) {
	repo := impactFilesFixture(t)
	embeddings := harness.StubEmbeddings(t)
	env := harness.MergeEnv(embeddings.Env, harness.StubJev(t, nil, 0.1))
	cases := map[string][]string{
		"context without semantic": {"impact", "--files", "src/api/handlers/upload.go", "--context", "the task"},
		"semantic without context": {"impact", "--files", "src/api/handlers/upload.go", "--semantic", "a query"},
		"literal alone":            {"impact", "--files", "src/api/handlers/upload.go", "--literal", "upload"},
		"empty task flags":         {"impact", "--files", "src/api/handlers/upload.go", "--context", "", "--semantic", ""},
		"record with context only": {"impact", "decisions/api/uploads/size-limit.md", "--context", "the task"},
		"task on a record":         {"impact", "decisions/api/uploads/size-limit.md", "--context", "the task", "--semantic", "a query"},
		"eleven literal terms": append([]string{"impact", "--files", "src/api/handlers/upload.go", "--context", "t", "--semantic", "q"},
			strings.Split("--literal a --literal b --literal c --literal d --literal e --literal f --literal g --literal h --literal i --literal j --literal k", " ")...),
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			code, stdout, stderr := harness.RunWith(t, repo, env, args...)
			if code != harness.ExitFailure || !strings.Contains(stderr, `"code": "usage"`) {
				t.Errorf("exit %d, want a usage finding: %s %s", code, stdout, stderr)
			}
		})
	}
	if embeddings.Requests() != 0 {
		t.Errorf("a usage error reached the embeddings endpoint %d times", embeddings.Requests())
	}
}
