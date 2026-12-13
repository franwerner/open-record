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
		"--context", "raise the upload size limit", "--question", "how large an upload may be", "--question", "who checks the file type")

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
	texts := embeddings.Texts()
	for _, text := range texts {
		if strings.Contains(text, "disables itself") {
			t.Errorf("embedded a record impact never found: %q", text)
		}
	}
	// Both questions are asked in the one embeddings request, after the
	// records' chunks and in order, and stored with the ranking.
	if embeddings.Requests() != 1 || len(texts) < 2 ||
		strings.Join(texts[len(texts)-2:], "|") != "how large an upload may be|who checks the file type" {
		t.Errorf("embedded in %d requests, ending %q; want one request ending with both questions", embeddings.Requests(), texts)
	}
	raw, err := os.ReadFile(filepath.Join(repo, ".openrecord", ".searches", out.ID+".json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"questions": [
      "how large an upload may be",
      "who checks the file type"
    ]`) {
		t.Errorf("the stored ranking does not keep both questions:\n%s", raw)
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

// Task 28 S16: inside a session a ranked impact grants nothing when it runs —
// neither as a search nor as an impact grant of every record it found. Its
// review grants: a served record marked governs is granted to the session
// under the ranking's id.
func TestRankedImpactGrantsOnlyWhatTheReviewMarks(t *testing.T) {
	repo := impactFilesFixture(t)
	embeddings := harness.StubEmbeddings(t)
	env := harness.MergeEnv(embeddings.Env, harness.StubJev(t, nil, 0.1), []string{"CLAUDE_CODE_SESSION_ID=session-28"})
	stdout := harness.MustRunWith(t, repo, env, "impact", "--files", "src/api/handlers/upload.go",
		"--context", "the task", "--question", "a query")
	var out rankedImpact
	if err := json.Unmarshal([]byte(stdout), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Served) == 0 {
		t.Fatal("the fixture must serve something for this test to mean anything")
	}
	grants := filepath.Join(repo, ".openrecord", ".grants")
	if _, err := os.Stat(grants); !os.IsNotExist(err) {
		t.Fatalf("a ranked impact wrote grants before any review: %v", err)
	}

	governs := out.Served[0].Path
	harness.MustRunWith(t, repo, env, "review", "mark", out.ID, governs, "--verdict", "governs", "--reason", "marked governs by the test")
	entries, err := os.ReadDir(filepath.Join(grants, "session-28"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "review-"+out.ID+".json" {
		t.Fatalf("grants after the review: %v, want only review-%s.json", entries, out.ID)
	}
	raw, err := os.ReadFile(filepath.Join(grants, "session-28", entries[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	var grant struct {
		Records []string `json:"records"`
	}
	if err := json.Unmarshal(raw, &grant); err != nil {
		t.Fatal(err)
	}
	if strings.Join(grant.Records, ",") != governs {
		t.Errorf("granted %v, want only the record marked governs %s", grant.Records, governs)
	}
}

// Task 28 S18: a ranked impact is reviewed with the same command, so its
// marks need a one-line reason too, and review status shows it.
func TestRankedImpactReviewNeedsAReason(t *testing.T) {
	repo := impactFilesFixture(t)
	env := harness.MergeEnv(harness.StubEmbeddings(t).Env, harness.StubJev(t, nil, 0.1))
	stdout := harness.MustRunWith(t, repo, env, "impact", "--files", "src/api/handlers/upload.go",
		"--context", "the task", "--question", "a query")
	var out rankedImpact
	if err := json.Unmarshal([]byte(stdout), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Served) == 0 {
		t.Fatal("the fixture must serve something for this test to mean anything")
	}
	path := out.Served[0].Path

	if code, _, stderr := harness.RunWith(t, repo, env, "review", "mark", out.ID, path, "--verdict", "unrelated"); code != harness.ExitFailure || !strings.Contains(stderr, `"usage"`) {
		t.Errorf("a mark without --reason: exit %d, %s; want a usage failure", code, stderr)
	}
	harness.MustRunWith(t, repo, env, "review", "mark", out.ID, path, "--verdict", "unrelated", "--reason", "about downloads, not uploads")
	_, status, _ := harness.RunWith(t, repo, env, "review", "status", out.ID)
	var report struct {
		Served map[string]struct {
			Verdict string `json:"verdict"`
			Reason  string `json:"reason"`
		} `json:"served"`
	}
	if err := json.Unmarshal([]byte(status), &report); err != nil {
		t.Fatal(err)
	}
	if got := report.Served[path]; got.Verdict != "unrelated" || got.Reason != "about downloads, not uploads" {
		t.Errorf("status of %s = %+v, want the verdict and its reason", path, got)
	}
}

// usageMessages are the exact messages of the task-flag usage errors that
// name a rule of their own.
var usageMessages = map[string]string{
	"context without question": "impact needs --question to rank its records",
	"blank question":           "impact needs --question to rank its records",
	"question without context": "impact needs --context to rank its records",
	"removed semantic":         "flag provided but not defined: -semantic",
	"eleven questions":         "impact allows at most 10 --question values, got 11",
}

func TestImpactTaskFlagsUsage(t *testing.T) {
	repo := impactFilesFixture(t)
	embeddings := harness.StubEmbeddings(t)
	env := harness.MergeEnv(embeddings.Env, harness.StubJev(t, nil, 0.1))
	cases := map[string][]string{
		"context without question": {"impact", "--files", "src/api/handlers/upload.go", "--context", "the task"},
		"question without context": {"impact", "--files", "src/api/handlers/upload.go", "--question", "a query"},
		"blank question":           {"impact", "--files", "src/api/handlers/upload.go", "--context", "the task", "--question", ""},
		"literal alone":            {"impact", "--files", "src/api/handlers/upload.go", "--literal", "upload"},
		"empty task flags":         {"impact", "--files", "src/api/handlers/upload.go", "--context", "", "--question", ""},
		"record with context only": {"impact", "decisions/api/uploads/size-limit.md", "--context", "the task"},
		"task on a record":         {"impact", "decisions/api/uploads/size-limit.md", "--context", "the task", "--question", "a query"},
		"removed semantic":         {"impact", "--files", "src/api/handlers/upload.go", "--context", "the task", "--semantic", "a query"},
		"eleven literal terms": append([]string{"impact", "--files", "src/api/handlers/upload.go", "--context", "t", "--question", "q"},
			strings.Split("--literal a --literal b --literal c --literal d --literal e --literal f --literal g --literal h --literal i --literal j --literal k", " ")...),
		"eleven questions": append([]string{"impact", "--files", "src/api/handlers/upload.go", "--context", "t"},
			strings.Split("--question a --question b --question c --question d --question e --question f --question g --question h --question i --question j --question k", " ")...),
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			code, stdout, stderr := harness.RunWith(t, repo, env, args...)
			if code != harness.ExitFailure || !strings.Contains(stderr, `"code": "usage"`) {
				t.Errorf("exit %d, want a usage finding: %s %s", code, stdout, stderr)
			}
			if want, ok := usageMessages[name]; ok && !strings.Contains(stderr, want) {
				t.Errorf("stderr = %s, want it to say %q", stderr, want)
			}
		})
	}
	if embeddings.Requests() != 0 {
		t.Errorf("a usage error reached the embeddings endpoint %d times", embeddings.Requests())
	}
}
