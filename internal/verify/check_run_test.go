package verify

import (
	"testing"

	"github.com/franwerner/open-record/internal/finding"
)

func TestCheckRunRunsStandaloneChecksFirstAndSandboxChecksInsideOneCycle(t *testing.T) {
	repo := verifyStore(t)
	deps, f := newDeps("run-broken")

	output, passed, rejected, err := CheckRun(deps, repo, CheckRunInput{Files: []string{"src/api/it's.go"}})
	if err != nil || rejected != nil {
		t.Fatalf("CheckRun: rejected %v, err %v", rejected, err)
	}

	wantRan := "run-broken | run-lint 'src/api/it'\\''s.go' | run-unit | setup-db | start-app | run-e2e | stop-app"
	if got := joined(f.shell.ran); got != wantRan {
		t.Errorf("ran %s\nwant %s", got, wantRan)
	}
	if passed {
		t.Error("passed = true with run-broken failing")
	}

	var ids, results []string
	for _, item := range output.Checks {
		ids = append(ids, item.ID)
		results = append(results, item.Result)
	}
	if joined(ids) != "broken | e2e | lint | unit" || joined(results) != "failed | passed | passed | passed" {
		t.Errorf("checks = %v %v, want sorted by id with only broken failed", ids, results)
	}
	if len(output.Sandboxes) != 1 || output.Sandboxes[0].ID != sandboxID || len(output.Sandboxes[0].Steps) != 4 {
		t.Errorf("sandboxes = %+v, want app with setup, start, ready, stop", output.Sandboxes)
	}
	if owners := output.Files["src/api/it's.go"]; len(owners) != 1 || owners[0] != "api" {
		t.Errorf("files = %v, want the file owned by api", output.Files)
	}
}

func TestCheckRunPerChangeKeepsOnlyFilesChecks(t *testing.T) {
	repo := verifyStore(t)
	deps, f := newDeps()

	output, passed, _, err := CheckRun(deps, repo, CheckRunInput{Files: []string{"src/api/a.go"}, PerChange: true})
	if err != nil {
		t.Fatal(err)
	}
	if !passed || len(output.Checks) != 1 || output.Checks[0].ID != "lint" || joined(f.shell.ran) != "run-lint 'src/api/a.go'" {
		t.Errorf("per-change ran %v, checks %+v", f.shell.ran, output.Checks)
	}
}

func TestCheckRunByIDRefusesAFilesCheckWithoutFiles(t *testing.T) {
	repo := verifyStore(t)
	deps, f := newDeps()

	_, _, _, err := CheckRun(deps, repo, CheckRunInput{ID: "lint"})
	if got, ok := err.(finding.Finding); !ok || got.Code != finding.CodeUsage || got.Message != "lint needs --files" {
		t.Errorf("err = %v, want usage `lint needs --files`", err)
	}
	if _, _, _, err := CheckRun(deps, repo, CheckRunInput{ID: "nope"}); err == nil || err.Error() == "" {
		t.Errorf("an undeclared id was accepted")
	}
	if len(f.shell.ran) != 0 {
		t.Errorf("ran %v on a refused request", f.shell.ran)
	}
}

func TestCheckRunFailsEverySandboxCheckWhenItsSandboxNeverComesUp(t *testing.T) {
	repo := verifyStore(t)
	deps, f := newDeps("start-app")

	output, passed, _, err := CheckRun(deps, repo, CheckRunInput{ID: "e2e"})
	if err != nil {
		t.Fatal(err)
	}
	if passed || len(output.Checks) != 1 || output.Checks[0].Result != "failed" {
		t.Errorf("checks = %+v, passed %v; want e2e failed", output.Checks, passed)
	}
	// start failed: ready is skipped, e2e never runs, stop still does.
	if got := joined(f.shell.ran); got != "setup-db | start-app | stop-app" {
		t.Errorf("ran %s", got)
	}
	if f.http.probes != 0 {
		t.Errorf("probed ready %d times after start failed", f.http.probes)
	}
}
