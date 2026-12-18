package server_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/franwerner/open-record/evals/harness/server"
)

// fakeRunner stands in for the eval binary: script is a shell script; the args it was given are its $@.
func fakeRunner(script string) *server.Jobs {
	return &server.Jobs{Command: func(args []string) *exec.Cmd {
		return exec.Command("sh", append([]string{"-c", script, "eval"}, args...)...) //nolint:gosec // a test's script
	}}
}

const goodRun = `echo "a report"
echo '{"event":"start","trials":1}' >&2
echo 'refreshing orlab' >&2
echo '{"event":"trial","trial":1,"pass":true}' >&2
echo '{"event":"stored","run":7,"recorded":true}' >&2`

func wait(t *testing.T, j *server.Job, state string) server.JobView {
	t.Helper()
	for range 200 {
		if v := view(j); v.State == state {
			return v
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("job never became %s: %+v", state, view(j))
	return server.JobView{}
}

func view(j *server.Job) server.JobView { return j.View() }

func TestAJobKeepsTheRunnersProgressAndTheRunItStored(t *testing.T) {
	js := fakeRunner(goodRun)
	f := false
	j, err := js.Start("worker/a-case", server.RunRequest{Trials: 2, Effort: "high", Record: &f})
	if err != nil {
		t.Fatal(err)
	}
	v := wait(t, j, server.Done)
	if len(v.Events) != 3 || v.Run == nil || *v.Run != 7 {
		t.Errorf("events %s run %v", v.Events, v.Run)
	}
	if strings.Join(v.Log, "|") != "a report|refreshing orlab" && strings.Join(v.Log, "|") != "refreshing orlab|a report" {
		t.Errorf("log %v", v.Log)
	}
	want := "worker/a-case --progress jsonl --trials 2 --effort high --no-record"
	if strings.Join(v.Args, " ") != want {
		t.Errorf("args %q, want %q", strings.Join(v.Args, " "), want)
	}
}

func TestAJobCanBeStoppedAndStoresNothing(t *testing.T) {
	js := fakeRunner(`echo '{"event":"start","trials":1}' >&2; sleep 30`)
	j, err := js.Start("worker/a-case", server.RunRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := js.Start("worker/a-case", server.RunRequest{}); err == nil {
		t.Errorf("a second job of the same case was started")
	}
	if err := j.Stop(); err != nil {
		t.Fatal(err)
	}
	if v := wait(t, j, server.Stopped); v.Run != nil {
		t.Errorf("a stopped job stored run %v", *v.Run)
	}
}

func TestARunRequestIsChecked(t *testing.T) {
	if _, err := (server.RunRequest{Effort: "huge"}).Args("x/y"); err == nil {
		t.Errorf("an unknown effort was accepted")
	}
	if _, err := (server.RunRequest{Trials: -1}).Args("x/y"); err == nil {
		t.Errorf("negative trials were accepted")
	}
}

func TestTheRunRoutesStreamAJobAndRefuseOtherPages(t *testing.T) {
	h := setupWith(t, fakeRunner(goodRun))
	post := func(path, body, origin, ctype string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:4319"+path, strings.NewReader(body))
		if ctype != "" {
			r.Header.Set("Content-Type", ctype)
		}
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := post("/api/cases/worker/ran/run", "{}", "http://evil.example", "application/json"); w.Code != http.StatusForbidden {
		t.Errorf("another page's request: %d", w.Code)
	}
	if w := post("/api/cases/worker/ran/run", "{}", "", "text/plain"); w.Code != http.StatusUnsupportedMediaType {
		t.Errorf("a request that is not JSON: %d", w.Code)
	}
	if w := post("/api/cases/worker/nope/run", "{}", "http://127.0.0.1:4319", "application/json"); w.Code != http.StatusNotFound {
		t.Errorf("a case that does not exist: %d", w.Code)
	}
	if w := post("/api/cases/worker/ran/run", "{}", "http://127.0.0.1:4319", "application/json"); w.Code != http.StatusAccepted {
		t.Fatalf("start: %d %s", w.Code, w.Body)
	}
	srv := httptest.NewServer(h)
	defer srv.Close()
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/jobs/1/events", nil)
	req.Host = "127.0.0.1:4319"
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close() //nolint:errcheck // a test
	body, _ := io.ReadAll(res.Body)
	stream := string(body)
	for _, want := range []string{"event: progress\ndata: {\"event\":\"start\"", "event: log\ndata: \"refreshing orlab\"", "event: end\ndata: {", `"state":"done"`, `"run":7`} {
		if !strings.Contains(stream, want) {
			t.Errorf("the stream lacks %q:\n%s", want, stream)
		}
	}
}
