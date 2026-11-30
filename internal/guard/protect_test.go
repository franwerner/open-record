package guard

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/emit"
)

func protectInput(project, user string) ProtectInput {
	return ProtectInput{Project: project, UserSettingsPath: func() (string, error) { return user, nil }}
}

func TestProtectTwiceWritesTheSameBytesAndReportsNothingNew(t *testing.T) {
	config := newFakeConfig()
	project := filepath.Join(t.TempDir(), "app")
	user := "/home/someone/.claude/settings.json"
	projectFile := filepath.Join(project, ".claude", "settings.json")
	config.files[projectFile] = []byte(`{"someOtherTool": {"flag": true}}`)

	first, err := Protect(fakeDeps(config), protectInput(project, user))
	if err != nil {
		t.Fatal(err)
	}
	projectBytes, userBytes := string(config.files[projectFile]), string(config.files[user])
	if !strings.Contains(projectBytes, `"someOtherTool"`) || !strings.HasSuffix(projectBytes, "}\n") {
		t.Errorf("project settings = %s; want the unrelated key kept and a trailing newline", projectBytes)
	}
	if !strings.Contains(userBytes, "Edit(//**/.openrecord/**)") || strings.Contains(userBytes, `"sandbox"`) {
		t.Errorf("user settings = %s; want the absolute Edit deny and no sandbox", userBytes)
	}
	// Outside git, the worktrees directory is <parent>/<project>-worktrees.
	worktrees := filepath.Join(filepath.Dir(project), "app-worktrees")
	if !config.dirs[worktrees] {
		t.Errorf("created %v, want %s", config.dirs, worktrees)
	}
	if first.Project != project || first.Guard.SettingsPath != ".claude/settings.json" || first.Guard.UserSettingsPath != user {
		t.Errorf("report = %+v", first)
	}

	second, err := Protect(fakeDeps(config), protectInput(project, user))
	if err != nil {
		t.Fatal(err)
	}
	if string(config.files[projectFile]) != projectBytes || string(config.files[user]) != userBytes {
		t.Error("a second protect changed the bytes of a settings file")
	}
	for _, change := range append(second.Guard.Changes, second.Guard.UserChanges...) {
		if change.Action != emit.Unchanged {
			t.Errorf("%s: %s on a second protect, want unchanged", change.Path, change.Action)
		}
	}
}

func TestProtectWritesNothingWhenTheProjectSettingsAreMalformed(t *testing.T) {
	config := newFakeConfig()
	project := t.TempDir()
	projectFile := filepath.Join(project, ".claude", "settings.json")
	config.files[projectFile] = []byte("{ not valid json")
	asked := false
	in := ProtectInput{Project: project, UserSettingsPath: func() (string, error) { asked = true; return "/u/settings.json", nil }}

	_, err := Protect(fakeDeps(config), in)
	if err == nil || !strings.Contains(err.Error(), ".claude/settings.json is not valid JSON") {
		t.Fatalf("err = %v, want the project settings named as invalid JSON", err)
	}
	if asked {
		t.Error("the user settings path was resolved before the project settings merged")
	}
	if len(config.files) != 1 || len(config.dirs) != 0 {
		t.Errorf("files %v, dirs %v: a refused protect wrote something", config.files, config.dirs)
	}
}

func TestProtectWritesNothingWhenTheUserSettingsAreMalformed(t *testing.T) {
	config := newFakeConfig()
	project := t.TempDir()
	config.files["/u/settings.json"] = []byte(`{"permissions": "not an object"}`)

	if _, err := Protect(fakeDeps(config), protectInput(project, "/u/settings.json")); err == nil {
		t.Fatal("a malformed user settings file was accepted")
	}
	if len(config.files) != 1 || len(config.dirs) != 0 {
		t.Errorf("files %v, dirs %v: the project was written although the user half failed", config.files, config.dirs)
	}
}
