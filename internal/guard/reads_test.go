package guard

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/franwerner/open-record/internal/store"
)

// Task 27: a record's body is read only after an openrecord command handed
// the path to the session (a grant), or while an open run's plan holds it.

func readCall(t *testing.T, tool, session string, input map[string]string) []byte {
	t.Helper()
	call := map[string]any{"hook_event_name": "PreToolUse", "tool_name": tool, "tool_input": input}
	if session != "" {
		call["session_id"] = session
	}
	raw, err := json.Marshal(call)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func act(t *testing.T, repo string, h Hook, raw []byte) HookOutput {
	t.Helper()
	h.Repo, h.RepoExplicit = repo, true
	out, err := Action(fakeDeps(newFakeConfig()), h, raw)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

const grantedRecord = "decisions/api/security/throttling.md"

func TestReadingARecordNeedsAGrantOfThisSession(t *testing.T) {
	repo := guardRepo(t, false)
	path := filepath.Join(repo, store.Root, grantedRecord)

	assertDeny(t, act(t, repo, Hook{}, readCall(t, "Read", "s1", map[string]string{"file_path": path})),
		grantedRecord, "openrecord search")

	if err := store.AddGrant(repo, "s1", store.Grant{ID: "20261207T100000Z-aaaaaa", Source: "search", Records: []string{grantedRecord}}); err != nil {
		t.Fatal(err)
	}
	assertAllow(t, act(t, repo, Hook{}, readCall(t, "Read", "s1", map[string]string{"file_path": path})))
	assertDeny(t, act(t, repo, Hook{}, readCall(t, "Read", "s2", map[string]string{"file_path": path})), "openrecord search")

	// With no session_id on stdin, the session comes from the environment.
	assertAllow(t, act(t, repo, Hook{SessionEnv: "s1"}, readCall(t, "Read", "", map[string]string{"file_path": path})))
}

func TestAnOpenRunsPlanRecordsAreReadableInAnySession(t *testing.T) {
	repo := guardRepo(t, false)
	plan := store.Plan{Records: []store.PlanRecord{{Path: grantedRecord, Status: "accepted", Compliance: store.StateUnknown}}, OutsideScope: []store.OutsideScopeRecord{}}
	if err := plan.Save(repo, "run-1"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(repo, store.Root, grantedRecord)
	assertAllow(t, act(t, repo, Hook{}, readCall(t, "Read", "any-session", map[string]string{"file_path": path})))

	run, err := store.LoadRun(repo, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	run.State = store.RunStateClosed
	if err := run.Save(repo); err != nil {
		t.Fatal(err)
	}
	assertDeny(t, act(t, repo, Hook{}, readCall(t, "Read", "any-session", map[string]string{"file_path": path})), "openrecord search")
}

func TestReadsOutsideRecordBodiesAreAllowed(t *testing.T) {
	repo := guardRepo(t, false)
	for _, rel := range []string{
		store.Root + "/decisions/api/" + store.IndexFile,
		store.Root + "/components.json",
		"src/x.go",
		"docs/decisions/notes.md",
	} {
		assertAllow(t, act(t, repo, Hook{}, readCall(t, "Read", "s1", map[string]string{"file_path": filepath.Join(repo, rel)})))
	}
}

func TestGrepIntoTheRecordsIsJudgedLikeARead(t *testing.T) {
	repo := guardRepo(t, false)
	if err := store.AddGrant(repo, "s1", store.Grant{ID: "20261207T100000Z-aaaaaa", Source: "search", Records: []string{grantedRecord}}); err != nil {
		t.Fatal(err)
	}
	record := filepath.Join(repo, store.Root, grantedRecord)
	assertAllow(t, act(t, repo, Hook{}, readCall(t, "Grep", "s1", map[string]string{"pattern": "x", "path": record})))
	assertDeny(t, act(t, repo, Hook{}, readCall(t, "Grep", "s2", map[string]string{"pattern": "x", "path": record})), "openrecord search")

	// A folder of records is never searched directly, granted or not: that
	// is what `openrecord search` is for.
	for _, folder := range []string{store.Root, store.Root + "/decisions", store.Root + "/specs/flow"} {
		assertDeny(t, act(t, repo, Hook{}, readCall(t, "Grep", "s1", map[string]string{"pattern": "x", "path": filepath.Join(repo, folder)})),
			"openrecord search")
	}
	// A search of the code, or of the whole project, is not a record read.
	assertAllow(t, act(t, repo, Hook{}, readCall(t, "Grep", "s1", map[string]string{"pattern": "x", "path": filepath.Join(repo, "src")})))
	assertAllow(t, act(t, repo, Hook{}, readCall(t, "Grep", "s1", map[string]string{"pattern": "x"})))
}

// Glob lists names, never bodies: how the store is navigated is task 29's.
func TestGlobIsNotARecordRead(t *testing.T) {
	repo := guardRepo(t, false)
	assertAllow(t, act(t, repo, Hook{}, readCall(t, "Glob", "s1", map[string]string{"pattern": ".openrecord/**/*.md"})))
}

// A path is judged once cleaned: a "." or ".." segment never hides a record.
func TestUncleanPathsAreJudgedAsTheRecordTheyName(t *testing.T) {
	repo := guardRepo(t, false)
	for _, rel := range []string{"/./" + grantedRecord, "//" + grantedRecord, "/../" + store.Root + "/" + grantedRecord} {
		path := filepath.Join(repo, store.Root) + rel
		assertDeny(t, act(t, repo, Hook{}, readCall(t, "Read", "s1", map[string]string{"file_path": path})), "openrecord search")
	}
	assertDeny(t, act(t, repo, Hook{}, readCall(t, "Grep", "s1", map[string]string{"pattern": "x", "path": filepath.Join(repo, store.Root) + "/./decisions"})), "openrecord search")
}
