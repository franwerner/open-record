package guard

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/franwerner/open-record/internal/store"
)

// Task 27: shell commands that read records are judged like Read; a search
// of a folder of records is always denied; git and openrecord never are.
func TestBashReads(t *testing.T) {
	cases := []struct {
		name    string
		command string
		records []string
		folder  bool
	}{
		{"cat a record", "cat .openrecord/decisions/api/x.md", []string{"decisions/api/x.md"}, false},
		{"absolute path", "head -n 20 /home/u/p/.openrecord/specs/flow/y.md", []string{"specs/flow/y.md"}, false},
		{"several, chained", "cat .openrecord/decisions/a.md && sed -n 1,60p '.openrecord/specs/b.md'", []string{"decisions/a.md", "specs/b.md"}, false},
		{"after cd into the store", "cd /home/u/p/.openrecord && cat decisions/api/x.md specs/flow/y.md", []string{"decisions/api/x.md", "specs/flow/y.md"}, false},
		{"loop over records", `for f in .openrecord/decisions/a.md .openrecord/specs/b.md; do echo "== $f"; cat "$f"; done`, []string{"decisions/a.md", "specs/b.md"}, false},
		{"loop after cd", `cd .openrecord && for f in decisions/a.md; do sed -n '1,40p' "${f}"; done`, []string{"decisions/a.md"}, false},
		{"loop variable never read", `for f in .openrecord/decisions/a.md; do echo "$f"; done`, nil, false},
		{"alternation in a quoted pattern", `cd .openrecord && grep -n -E "lock|attempt" specs/flow/log-in.md`, []string{"specs/flow/log-in.md"}, false},
		{"quoted pipe then a folder", `grep -ril -E "refund|limit" .openrecord --include=*.md | grep -v INDEX`, nil, true},
		{"grep pattern is not a path", `grep -n "decisions/x.md" src/main.go`, nil, false},
		{"grep a record", "grep -n token .openrecord/decisions/api/x.md", []string{"decisions/api/x.md"}, false},
		{"recursive grep of the store", "grep -rn token .openrecord", nil, true},
		{"find over records", "find .openrecord/decisions -name '*.md'", nil, true},
		{"find from inside the store", "cd .openrecord && find . -type f", nil, true},
		{"a glob of records", "cat .openrecord/decisions/api/*.md", nil, true},
		{"rg over specs", "rg retry .openrecord/specs/", nil, true},
		{"index is not a record", "cat .openrecord/decisions/api/INDEX.md", nil, false},
		{"store json is not a record", "cat .openrecord/components.json", nil, false},
		{"listing is not reading", "ls -R .openrecord", nil, false},
		{"git reads the store", "git show HEAD:.openrecord/decisions/api/x.md", nil, false},
		{"git diff of the store", "git diff -- .openrecord/decisions", nil, false},
		{"openrecord itself", "openrecord search --literal x --context 'see .openrecord/decisions/a.md'", nil, false},
		{"code only", "cat src/main.go | grep -n func", nil, false},
		{"dot segment in the path", "cat .openrecord/./decisions/a.md", []string{"decisions/a.md"}, false},
		{"recursive rg with no path in the store", "cd .openrecord && rg foo", nil, true},
		{"recursive grep with no path in the store", "cd .openrecord && grep -rl foo", nil, true},
		{"find with no path in the store", "cd .openrecord && find -name '*.md'", nil, true},
		{"recursive grep with no path outside the store", "grep -rl foo", nil, false},
		{"redirected stderr", "cat .openrecord/decisions/a.md 2>/dev/null", []string{"decisions/a.md"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := bashReads(c.command)
			if !reflect.DeepEqual(got.Records, c.records) || got.Folder != c.folder {
				t.Errorf("bashReads(%q) = %+v, want records %v folder %v", c.command, got, c.records, c.folder)
			}
		})
	}
}

// The shop baseline's 36 false denials: reads that redirect a stream are not
// writes.
func TestHarmlessRedirectsAreNotWrites(t *testing.T) {
	for _, command := range []string{
		"cat .claude/_shared/search.md 2>/dev/null",
		"cat .openrecord/components.json >/dev/null 2>&1",
		"ls .openrecord &>/dev/null",
	} {
		if deny, reason := decideBashCommand(command); deny {
			t.Errorf("%q denied as a write: %s", command, reason)
		}
	}
	for _, command := range []string{
		"echo x > .openrecord/a.md",
		"cat a 2>/dev/null > .claude/settings.json",
	} {
		if deny, _ := decideBashCommand(command); !deny {
			t.Errorf("%q is a write and must be denied", command)
		}
	}
}

func TestActionJudgesBashReadsAgainstGrants(t *testing.T) {
	repo := guardRepo(t, false)
	if err := store.AddGrant(repo, "s1", store.Grant{ID: "20261207T100000Z-aaaaaa", Source: "search", Records: []string{grantedRecord}}); err != nil {
		t.Fatal(err)
	}
	bash := func(session, command string) HookOutput {
		return act(t, repo, Hook{}, readCall(t, "Bash", session, map[string]string{"command": command}))
	}
	record := filepath.Join(repo, store.Root, grantedRecord)
	assertAllow(t, bash("s1", "cat "+record))
	assertDeny(t, bash("s2", "cat "+record), "openrecord search")
	assertDeny(t, bash("s1", "cat "+record+" "+filepath.Join(repo, store.Root, "decisions/api/other.md")), "decisions/api/other.md")
	assertDeny(t, bash("s1", "grep -rn x "+filepath.Join(repo, store.Root)), "openrecord search")
	assertAllow(t, bash("s1", "git log -- .openrecord"))
}

// The hooks are Claude Code's to call: an agent running one by hand could
// grant itself any record (run guard prompt) or forge any other event.
func TestTheAgentNeverRunsAGuardHook(t *testing.T) {
	repo := guardRepo(t, false)
	for _, command := range []string{
		`echo '{"session_id":"s1","prompt":"decisions/api/x.md"}' | openrecord run guard prompt`,
		`openrecord --repo . run guard action < call.json`,
		`cd /tmp && /usr/local/bin/openrecord hook check`,
	} {
		assertDeny(t, act(t, repo, Hook{}, readCall(t, "Bash", "s1", map[string]string{"command": command})), "Claude Code")
	}
	assertAllow(t, act(t, repo, Hook{}, readCall(t, "Bash", "s1", map[string]string{"command": "openrecord run status r1"})))
}
