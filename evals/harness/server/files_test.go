package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/evals/harness/server"
)

const validCase = "description: \"a-case: says hi\"\nkind: regression\nworld: {fixture: shop}\nsteps:\n  - say: hi\n    expect:\n      - must: {process: {ran: openrecord}}\n"

// evalsDir is an evals/ folder with one case file, in a git repository with it committed.
func evalsDir(t *testing.T) (http.Handler, string) {
	t.Helper()
	repo := t.TempDir()
	evals := filepath.Join(repo, "evals")
	file := filepath.Join(evals, "cases", "worker", "a-case.yaml")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(validCase), 0o644); err != nil { //nolint:gosec // a test file
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "c"}} {
		if out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	s := server.Server{Cases: filepath.Join(evals, "cases"), Evals: evals, Repo: repo}
	return s.Handler(), evals
}

func call(t *testing.T, h http.Handler, method, path string, body any) (int, map[string]any) {
	t.Helper()
	var r *http.Request
	if body == nil {
		r = httptest.NewRequest(method, "http://127.0.0.1:4319"+path, nil)
	} else {
		b, _ := json.Marshal(body)
		r = httptest.NewRequest(method, "http://127.0.0.1:4319"+path, strings.NewReader(string(b)))
		r.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}

func TestAFileIsSavedOnlyWhenLintAcceptsItAndNobodyChangedIt(t *testing.T) {
	h, evals := evalsDir(t)
	const path = "cases/worker/a-case.yaml"
	code, f := call(t, h, http.MethodGet, "/api/file?path="+path, nil)
	if code != http.StatusOK || f["content"] != validCase {
		t.Fatalf("read: %d %v", code, f)
	}
	base := f["hash"].(string)
	broken := strings.Replace(validCase, "ran:", "rann:", 1)
	if code, out := call(t, h, http.MethodPost, "/api/file/save", map[string]string{"path": path, "content": broken, "base": base}); code != http.StatusUnprocessableEntity || len(out["problems"].([]any)) == 0 {
		t.Errorf("a broken file: %d %v", code, out)
	}
	if b, _ := os.ReadFile(filepath.Join(evals, path)); string(b) != validCase {
		t.Errorf("a file lint refused was written")
	}
	if code, _ := call(t, h, http.MethodPost, "/api/file/save", map[string]string{"path": path, "content": validCase, "base": "stale"}); code != http.StatusConflict {
		t.Errorf("a save of a version that changed: %d", code)
	}
	changed := strings.Replace(validCase, "say: hi", "say: hello", 1)
	if code, out := call(t, h, http.MethodPost, "/api/file/save", map[string]string{"path": path, "content": changed, "base": base}); code != http.StatusOK {
		t.Fatalf("a good save: %d %v", code, out)
	}
	if b, _ := os.ReadFile(filepath.Join(evals, path)); string(b) != changed {
		t.Errorf("the good save was not written")
	}
	if code, out := call(t, h, http.MethodGet, "/api/git/status", nil); code != http.StatusOK || !strings.Contains(toJSON(out), `"evals/cases/worker/a-case.yaml"`) {
		t.Errorf("git status: %d %v", code, out)
	}
	if code, out := call(t, h, http.MethodGet, "/api/git/diff?path=evals/"+path, nil); code != http.StatusOK || !strings.Contains(out["diff"].(string), "+  - say: hello") {
		t.Errorf("git diff: %d %v", code, out)
	}
}

func TestACaseIsCopiedUnderItsNewName(t *testing.T) {
	h, evals := evalsDir(t)
	req := map[string]string{"from": "cases/worker/a-case.yaml", "path": "cases/worker/b-case.yaml"}
	if code, out := call(t, h, http.MethodPost, "/api/file/copy", req); code != http.StatusOK {
		t.Fatalf("copy: %d %v", code, out)
	}
	b, _ := os.ReadFile(filepath.Join(evals, "cases/worker/b-case.yaml"))
	if !strings.HasPrefix(string(b), `description: "b-case: says hi"`) {
		t.Errorf("copy: %s", b)
	}
	if code, _ := call(t, h, http.MethodPost, "/api/file/copy", req); code != http.StatusConflict {
		t.Errorf("a copy onto a file that exists: %d", code)
	}
}

func TestOnlyCaseAndPeopleFilesAreReachable(t *testing.T) {
	h, _ := evalsDir(t)
	for _, p := range []string{"../go.mod", "cases/../../x.yaml", "harness/server/server.go", "cases/worker/a-case.yml"} {
		if code, _ := call(t, h, http.MethodGet, "/api/file?path="+p, nil); code != http.StatusBadRequest {
			t.Errorf("%s: %d", p, code)
		}
	}
}

func toJSON(v any) string { b, _ := json.Marshal(v); return string(b) }
