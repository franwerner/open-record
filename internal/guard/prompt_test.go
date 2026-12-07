package guard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/franwerner/open-record/internal/store"
)

func promptRepo(t *testing.T, records ...string) string {
	t.Helper()
	repo := t.TempDir()
	for _, record := range append(records, "decisions/api/"+store.IndexFile) {
		full := filepath.Join(repo, store.Root, filepath.FromSlash(record))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("---\ntitle: x\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return repo
}

func prompt(t *testing.T, repo, session, text string) map[string]bool {
	t.Helper()
	raw, err := json.Marshal(map[string]string{
		"hook_event_name": "UserPromptSubmit", "session_id": session, "prompt_id": "p-1", "prompt": text,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := Prompt(fakeDeps(newFakeConfig()), Hook{Repo: repo, RepoExplicit: true}, raw); err != nil {
		t.Fatal(err)
	}
	granted, err := store.GrantedRecords(repo, session)
	if err != nil {
		t.Fatal(err)
	}
	return granted
}

// Task 27: a record path the person writes is granted for the session, with
// or without @, the store prefix or .md, when the record exists.
func TestPromptGrantsTheRecordsThePersonNames(t *testing.T) {
	repo := promptRepo(t, "decisions/api/rate-limits.md", "specs/flow/sign-up.md", "specs/rule/refunds.md", "decisions/api/tokens.md")
	got := prompt(t, repo, "s1", "audit @.openrecord/decisions/api/rate-limits.md, then specs/flow/sign-up and "+
		"`/home/x/p/.openrecord/specs/rule/refunds.md`; also decisions/api/missing.md and decisions/api/INDEX.md "+
		"and decisions/api")
	want := map[string]bool{"decisions/api/rate-limits.md": true, "specs/flow/sign-up.md": true, "specs/rule/refunds.md": true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("granted %v, want %v", got, want)
	}
}

// A background task's result reaches the session as a prompt too; it is the
// agent's own text, never the person's, and grants nothing.
func TestPromptIgnoresTaskNotifications(t *testing.T) {
	repo := promptRepo(t, "decisions/api/rate-limits.md")
	got := prompt(t, repo, "s1", "<task-notification>\n<result>read decisions/api/rate-limits.md</result>\n</task-notification>")
	if len(got) != 0 {
		t.Errorf("a task notification granted %v", got)
	}
}

func TestPromptWithNoPathGrantsNothing(t *testing.T) {
	repo := promptRepo(t, "decisions/api/rate-limits.md")
	if got := prompt(t, repo, "s1", "how do we limit requests?"); len(got) != 0 {
		t.Errorf("granted %v", got)
	}
	if _, err := os.Stat(filepath.Join(repo, store.Root, store.GrantsDir)); !os.IsNotExist(err) {
		t.Errorf("an empty grant was written: %v", err)
	}
}
