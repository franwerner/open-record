package governance

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

// forReview is `impact --files --for-review`'s output.
type forReview struct {
	Files   map[string][]string `json:"files"`
	Records []struct {
		Path        string `json:"path"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Group       string `json:"group"`
		Note        string `json:"note"`
	} `json:"records"`
	Discarded int    `json:"discarded"`
	Model     string `json:"model"`
	ID        string `json:"id"`
}

const reviewFile = "src/api/handlers/upload.go"

// The worker gets what the reviewer keeps of every record impact names for
// the files, each with its group and a note.
func TestImpactForReviewHandsOverWhatTheReviewerKeeps(t *testing.T) {
	repo := impactFilesFixture(t)
	scope := impactRecordSet(t, repo, reviewFile)
	argsFile := filepath.Join(t.TempDir(), "args")
	env := harness.StubReviewer(t, harness.Reviewer{Discard: []string{"Go is the implementation language"}, Args: argsFile})

	stdout := harness.MustRunWith(t, repo, env, "impact", "--files", reviewFile, "--for-review", "--context", "accept larger uploads")

	var raw map[string]any
	if err := json.Unmarshal([]byte(stdout), &raw); err != nil {
		t.Fatal(err)
	}
	keys := make([]string, 0, len(raw))
	for key := range raw {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	if strings.Join(keys, ",") != "discarded,files,id,model,records" {
		t.Errorf("keys = %v, want only discarded, files, id, model, records", keys)
	}
	out := harness.Decode[forReview](t, stdout)
	if len(out.Records) != len(scope)-1 || out.Discarded != 1 {
		t.Errorf("handed %d and discarded %d of a scope of %d; want all but the one discarded", len(out.Records), out.Discarded, len(scope))
	}
	for _, record := range out.Records {
		if !harness.Contains(scope, record.Path) || record.Title == "Go is the implementation language" {
			t.Errorf("%s should not be handed over", record.Path)
		}
		if record.Title == "" || record.Description == "" || record.Group != "governs" || record.Note != "follow it" {
			t.Errorf("incomplete record: %+v", record)
		}
	}
	if out.Model != "claude-sonnet-5-5" || out.ID == "" || !reflect.DeepEqual(out.Files[reviewFile], []string{"api", "root"}) {
		t.Errorf("model %q, id %q, files %v", out.Model, out.ID, out.Files)
	}

	// The session has nothing of its own: no tools, settings or history.
	args, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"--tools\n\n", "--setting-sources\n\n", "--strict-mcp-config\n", "--no-session-persistence\n"} {
		if !strings.Contains(string(args), want) {
			t.Errorf("claude was started without %q:\n%s", want, args)
		}
	}
}

// The review comes done: what it hands over is granted to the session that
// ran the command, what it leaves out is not, and nothing is left to mark.
func TestImpactForReviewGrantsWhatItHandsOver(t *testing.T) {
	repo := impactFilesFixture(t)
	all := harness.Decode[forReview](t, harness.MustRunWith(t, repo, harness.StubReviewer(t, harness.Reviewer{}), "impact", "--files", reviewFile, "--for-review", "--context", "c"))
	if _, err := os.Stat(filepath.Join(repo, ".openrecord", ".grants")); !os.IsNotExist(err) {
		t.Fatalf("granted outside a session: %v", err)
	}
	related, left := all.Records[0], all.Records[1]
	env := harness.MergeEnv(
		harness.StubReviewer(t, harness.Reviewer{Related: []string{related.Title}, No: []string{left.Title}}),
		[]string{"CLAUDE_CODE_SESSION_ID=session-review"},
	)
	out := harness.Decode[forReview](t, harness.MustRunWith(t, repo, env, "impact", "--files", reviewFile, "--for-review", "--context", "c"))

	raw, err := os.ReadFile(filepath.Join(repo, ".openrecord", ".grants", "session-review", "review-"+out.ID+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var grant struct {
		Records []string `json:"records"`
	}
	if err := json.Unmarshal(raw, &grant); err != nil {
		t.Fatal(err)
	}
	var handed []string
	for _, record := range out.Records {
		handed = append(handed, record.Path)
		if record.Path == related.Path && record.Group != "related" {
			t.Errorf("%s is %q, want related", record.Path, record.Group)
		}
	}
	if !reflect.DeepEqual(grant.Records, handed) || !harness.Contains(handed, related.Path) || harness.Contains(handed, left.Path) {
		t.Errorf("granted %v, handed over %v; want the same, with %s and without %s", grant.Records, handed, related.Path, left.Path)
	}
	// `review status` exits 0 only when no record lacks a verdict.
	if status := harness.MustRunWith(t, repo, env, "review", "status", out.ID); !strings.Contains(status, `"related"`) {
		t.Errorf("review status = %s, want the related verdict", status)
	}
}

// A reviewer that cannot run, or does not answer what it is asked, fails the
// command: nothing is handed over unreviewed and nothing is stored.
func TestImpactForReviewFailsWithoutAReviewer(t *testing.T) {
	for name, c := range map[string]struct {
		env  []string
		want string
	}{
		"invalid answer": {harness.StubReviewer(t, harness.Reviewer{Raw: "I would keep them all."}), "holds no JSON"},
		"failed session": {harness.StubReviewer(t, harness.Reviewer{Error: "OAuth session expired"}), "OAuth session expired"},
		"not installed":  {[]string{"PATH=" + gitOnlyPath(t)}, "no claude in PATH"},
	} {
		repo := impactFilesFixture(t)
		code, stdout, stderr := harness.RunWith(t, repo, c.env, "impact", "--files", reviewFile, "--for-review", "--context", "c")
		if code != harness.ExitFailure || !strings.Contains(stderr, `"reviewer-unavailable"`) || !strings.Contains(stderr, c.want) || stdout != "" {
			t.Errorf("%s: exit %d, stdout %q, stderr %s; want reviewer-unavailable saying %q and no output", name, code, stdout, stderr, c.want)
		}
		if _, err := os.Stat(filepath.Join(repo, ".openrecord", ".searches")); !os.IsNotExist(err) {
			t.Errorf("%s: a search was stored: %v", name, err)
		}
	}
}

// gitOnlyPath is a directory holding a link to git and nothing else.
func gitOnlyPath(t *testing.T) string {
	t.Helper()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no git")
	}
	dir := t.TempDir()
	if err := os.Symlink(git, filepath.Join(dir, "git")); err != nil {
		t.Skip("cannot link git:", err)
	}
	return dir
}

func TestImpactForReviewUsageErrors(t *testing.T) {
	repo := impactFilesFixture(t)
	env := harness.StubReviewer(t, harness.Reviewer{})
	for name, args := range map[string][]string{
		"no --context": {"--files", reviewFile, "--for-review"},
		"--literal":    {"--files", reviewFile, "--for-review", "--context", "c", "--literal", "upload"},
		"--only":       {"--files", reviewFile, "--for-review", "--context", "c", "--only", "specs"},
		"no --files":   {"decisions/root/structure/go.md", "--for-review", "--context", "c"},
	} {
		code, _, stderr := harness.RunWith(t, repo, env, append([]string{"impact"}, args...)...)
		if code != harness.ExitFailure || !strings.Contains(stderr, `"usage"`) {
			t.Errorf("%s: exit %d, %s; want a usage failure", name, code, stderr)
		}
	}
}
