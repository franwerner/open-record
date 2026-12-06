package setup

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

type deployReport struct {
	Into    string `json:"into"`
	Changes []struct {
		Path   string `json:"path"`
		Action string `json:"action"`
		Note   string `json:"note"`
	} `json:"changes"`
	Counts map[string]int `json:"counts"`
}

type protectReport struct {
	Project string `json:"project"`
	Guard   struct {
		SettingsPath     string `json:"settings_path"`
		UserSettingsPath string `json:"user_settings_path"`
		Changes          []struct {
			Path   string `json:"path"`
			Action string `json:"action"`
		} `json:"changes"`
	} `json:"guard"`
}

const sharedPlaceholder = "{{OPENRECORD_SHARED}}"

// frontmatter reads the few fields a subagent file declares: `key: value`
// lines, and a `key:` line followed by `  - item` lines as a list.
func frontmatter(t *testing.T, raw string) map[string][]string {
	t.Helper()
	lines := strings.Split(raw, "\n")
	if len(lines) == 0 || lines[0] != "---" {
		t.Fatalf("no frontmatter:\n%s", raw)
	}
	fields := map[string][]string{}
	current := ""
	for _, line := range lines[1:] {
		if line == "---" {
			return fields
		}
		if strings.HasPrefix(line, "  - ") && current != "" {
			fields[current] = append(fields[current], strings.TrimPrefix(line, "  - "))
			continue
		}
		key, value, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		current = key
		if value = strings.TrimSpace(value); value != "" {
			fields[key] = []string{value}
		} else {
			fields[key] = nil
		}
	}
	t.Fatalf("frontmatter never closes:\n%s", raw)
	return nil
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestDeployInstallsSkillsAgentsAndShared(t *testing.T) {
	repo := harness.Project(t)
	into := filepath.Join(t.TempDir(), "claude")
	report := harness.Decode[deployReport](t, harness.MustRun(t, repo, "deploy", into))

	if report.Into != into {
		t.Errorf("into = %q, want %q", report.Into, into)
	}
	if report.Counts["created"] == 0 || report.Counts["created"] != len(report.Changes) {
		t.Errorf("a fresh deploy should only create: %+v", report.Counts)
	}
	for _, file := range []string{
		"skills/openrecord-consult/SKILL.md",
		"skills/openrecord-ask/SKILL.md",
		"skills/openrecord-setup-search/SKILL.md",
		"skills/openrecord-implement/SKILL.md",
		"_shared/design.md",
		"_shared/search.md",
	} {
		if _, err := os.Stat(filepath.Join(into, file)); err != nil {
			t.Errorf("%s was not deployed: %v", file, err)
		}
	}

	want := map[string]struct {
		model    string
		skills   []string
		readOnly bool
	}{
		"openrecord-explorer": {"haiku", []string{"openrecord-consult"}, true},
		"openrecord-designer": {"opus", nil, true},
		"openrecord-coder":    {"sonnet", []string{"openrecord-consult"}, false},
		"openrecord-verifier": {"sonnet", []string{"openrecord-audit", "openrecord-reconcile"}, true},
	}
	for name, expected := range want {
		raw := readFile(t, filepath.Join(into, "agents", name+".md"))
		fields := frontmatter(t, raw)
		if got := fields["name"]; len(got) != 1 || got[0] != name {
			t.Errorf("%s: name = %v", name, got)
		}
		if got := fields["model"]; len(got) != 1 || got[0] != expected.model {
			t.Errorf("%s: model = %v, want %s", name, got, expected.model)
		}
		if fmt.Sprint(fields["skills"]) != fmt.Sprint(expected.skills) {
			t.Errorf("%s: skills = %v, want %v", name, fields["skills"], expected.skills)
		}
		disallowed := strings.Join(fields["disallowedTools"], ",")
		if expected.readOnly {
			for _, tool := range []string{"Edit", "Write", "NotebookEdit"} {
				if !strings.Contains(disallowed, tool) {
					t.Errorf("%s: disallowedTools = %q, missing %s", name, disallowed, tool)
				}
			}
		} else if disallowed != "" {
			t.Errorf("%s edits code, but disallows %q", name, disallowed)
		}
		if !strings.Contains(strings.Join(fields["description"], " "), "openrecord-implement") {
			t.Errorf("%s: the description does not say openrecord-implement launches it", name)
		}
	}
}

// A skill or an agent names the shared files as {{OPENRECORD_SHARED}}/...:
// deploy turns that into wherever they actually landed.
func TestDeployReplacesTheSharedPlaceholderWithTheAbsolutePath(t *testing.T) {
	repo := harness.Project(t)
	into := filepath.Join(t.TempDir(), "claude")
	harness.MustRun(t, repo, "deploy", into)

	// The designer and the implement skill read the same design file (task 18).
	for _, file := range []string{"agents/openrecord-designer.md", "skills/openrecord-implement/SKILL.md"} {
		content := readFile(t, filepath.Join(into, filepath.FromSlash(file)))
		if want := filepath.Join(into, "_shared") + "/design.md"; !strings.Contains(content, want) {
			t.Errorf("%s does not name %s", file, want)
		}
	}
	err := filepath.WalkDir(into, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		if strings.Contains(readFile(t, path), sharedPlaceholder) {
			t.Errorf("%s still carries %s", path, sharedPlaceholder)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// A relative PATH still yields an absolute shared path.
func TestDeployResolvesARelativePath(t *testing.T) {
	repo := harness.Project(t)
	command := exec.Command(harness.Binary, "deploy", ".claude")
	command.Dir = repo
	var stdoutBuffer, stderrBuffer strings.Builder
	command.Stdout, command.Stderr = &stdoutBuffer, &stderrBuffer
	if err := command.Run(); err != nil {
		t.Fatalf("deploy .claude failed: %v: %s", err, stderrBuffer.String())
	}
	stdout := stdoutBuffer.String()
	into := filepath.Join(repo, ".claude")
	if report := harness.Decode[deployReport](t, stdout); report.Into != into {
		t.Errorf("into = %q, want %q", report.Into, into)
	}
	designer := readFile(t, filepath.Join(into, "agents", "openrecord-designer.md"))
	if !strings.Contains(designer, filepath.Join(into, "_shared")+"/design.md") {
		t.Errorf("the designer does not name the absolute shared path:\n%s", designer)
	}
}

func TestDeployTwiceIsByteIdentical(t *testing.T) {
	repo := harness.Project(t)
	into := filepath.Join(t.TempDir(), "claude")
	harness.MustRun(t, repo, "deploy", into)
	before := fingerprint(t, into)

	again := harness.Decode[deployReport](t, harness.MustRun(t, repo, "deploy", into))
	if again.Counts["unchanged"] != len(again.Changes) {
		t.Errorf("a second deploy reported work beyond unchanged: %+v", again.Counts)
	}
	if fingerprint(t, into) != before {
		t.Error("a second deploy changed the directory")
	}
}

// What a previous deploy wrote and this build no longer ships is removed,
// from any of the three directories.
func TestDeployRemovesAFileNoLongerShipped(t *testing.T) {
	repo := harness.Project(t)
	into := filepath.Join(t.TempDir(), "claude")
	harness.MustRun(t, repo, "deploy", into)

	stale := []byte("an agent an older build shipped")
	sum := sha256.Sum256(stale)
	if err := os.WriteFile(filepath.Join(into, "agents", "openrecord-retired.md"), stale, 0o644); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(into, ".openrecord-emitted.json")
	manifest := readFile(t, manifestPath)
	entry := fmt.Sprintf(`"entries": [
    {
      "path": "agents/openrecord-retired.md",
      "hash": %q
    },`, hex.EncodeToString(sum[:]))
	if !strings.Contains(manifest, `"entries": [`) {
		t.Fatalf("unexpected manifest shape:\n%s", manifest)
	}
	if err := os.WriteFile(manifestPath, []byte(strings.Replace(manifest, `"entries": [`, entry, 1)), 0o644); err != nil {
		t.Fatal(err)
	}

	report := harness.Decode[deployReport](t, harness.MustRun(t, repo, "deploy", into))
	removed := false
	for _, change := range report.Changes {
		if change.Path == "agents/openrecord-retired.md" && change.Action == "removed" {
			removed = true
		}
	}
	if !removed {
		t.Errorf("the retired agent was not reported removed: %+v", report.Changes)
	}
	if _, err := os.Stat(filepath.Join(into, "agents", "openrecord-retired.md")); !os.IsNotExist(err) {
		t.Error("the retired agent is still on disk")
	}
}

// With no PATH, deploy installs into the Claude Code configuration directory:
// $CLAUDE_CONFIG_DIR when set, ~/.claude otherwise.
func TestDeployDefaultsToTheClaudeConfigDir(t *testing.T) {
	repo := harness.Project(t)
	home := t.TempDir()
	config := filepath.Join(t.TempDir(), "config")
	environment := []string{"PATH=" + os.Getenv("PATH"), "HOME=" + home, "CLAUDE_CONFIG_DIR=" + config}
	code, stdout, stderr := harness.RunWith(t, repo, environment, "deploy")
	if code != harness.ExitOK {
		t.Fatalf("deploy exited %d: %s", code, stderr)
	}
	if report := harness.Decode[deployReport](t, stdout); report.Into != config {
		t.Errorf("into = %q, want %q", report.Into, config)
	}
	if _, err := os.Stat(filepath.Join(config, "agents", "openrecord-coder.md")); err != nil {
		t.Errorf("nothing was deployed into CLAUDE_CONFIG_DIR: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".claude")); !os.IsNotExist(err) {
		t.Error("deploy wrote ~/.claude although CLAUDE_CONFIG_DIR was set")
	}

	code, stdout, stderr = harness.RunWith(t, repo, []string{"PATH=" + os.Getenv("PATH"), "HOME=" + home}, "deploy")
	if code != harness.ExitOK {
		t.Fatalf("deploy exited %d: %s", code, stderr)
	}
	if report := harness.Decode[deployReport](t, stdout); report.Into != filepath.Join(home, ".claude") {
		t.Errorf("into = %q, want ~/.claude", report.Into)
	}
	if _, err := os.Stat(filepath.Join(home, ".claude", "_shared", "design.md")); err != nil {
		t.Errorf("nothing was deployed into ~/.claude: %v", err)
	}
}

func TestDeployAndProtectTakeNoFlags(t *testing.T) {
	repo := harness.Project(t)
	into := filepath.Join(t.TempDir(), "claude")
	for _, args := range [][]string{
		{"deploy", into, "--dry-run"},
		{"deploy", into, "--guard"},
		{"deploy", "--emit", into},
		{"deploy", into, "--with-qmd"},
		{"deploy", into, into},
		{"protect", "--dry-run"},
		{"protect", repo, "--guard"},
		{"protect", repo, repo},
	} {
		code, _, stderr := harness.Run(t, repo, args...)
		if code == harness.ExitOK {
			t.Errorf("%v was accepted", args)
			continue
		}
		if result := harness.Decode[harness.Finding](t, stderr); result.Code != "usage" {
			t.Errorf("%v: code = %q, want usage", args, result.Code)
		}
	}
	if _, err := os.Stat(into); !os.IsNotExist(err) {
		t.Error("a refused deploy wrote its target anyway")
	}
	if _, err := os.Stat(harness.SettingsPath(repo)); !os.IsNotExist(err) {
		t.Error("a refused protect wrote settings.json anyway")
	}
}

func TestSkillsIsGone(t *testing.T) {
	repo := harness.Project(t)
	into := filepath.Join(t.TempDir(), "skills")
	code, _, _ := harness.Run(t, repo, "skills", "--emit="+into, "--guard")
	if code != harness.ExitUsage {
		t.Errorf("skills exited %d, want %d", code, harness.ExitUsage)
	}
	if _, err := os.Stat(into); !os.IsNotExist(err) {
		t.Error("the retired skills command still wrote files")
	}
	if _, err := os.Stat(harness.SettingsPath(repo)); !os.IsNotExist(err) {
		t.Error("the retired skills command still wrote settings.json")
	}
}

// deploy installs files only: the project's guard is protect's job.
func TestDeployNeverTouchesTheProjectSettings(t *testing.T) {
	repo := harness.Project(t)
	harness.MustRun(t, repo, "deploy", filepath.Join(t.TempDir(), "claude"))
	if _, err := os.Stat(harness.SettingsPath(repo)); !os.IsNotExist(err) {
		t.Error("deploy wrote the project's settings.json")
	}
}

func TestProtectReportsTheGuard(t *testing.T) {
	repo := harness.Project(t)
	report := harness.Decode[protectReport](t, harness.MustRun(t, repo, "protect"))
	if report.Project != repo {
		t.Errorf("project = %q, want %q", report.Project, repo)
	}
	if report.Guard.SettingsPath != ".claude/settings.json" {
		t.Errorf("settings_path = %q", report.Guard.SettingsPath)
	}
	if report.Guard.UserSettingsPath != filepath.Join(harness.UserConfig, "settings.json") {
		t.Errorf("user_settings_path = %q, want it under CLAUDE_CONFIG_DIR", report.Guard.UserSettingsPath)
	}
	if len(report.Guard.Changes) == 0 {
		t.Error("protect reported no guard changes")
	}
	// Outside git the project itself stands in for the main checkout.
	if _, err := os.Stat(filepath.Join(filepath.Dir(repo), filepath.Base(repo)+"-worktrees")); err != nil {
		t.Errorf("protect did not create the worktrees directory: %v", err)
	}
}

// protect PATH protects that project, not the one the command runs in.
func TestProtectAPathProtectsThatProject(t *testing.T) {
	repo := harness.Project(t)
	other := harness.Project(t)
	report := harness.Decode[protectReport](t, harness.MustRun(t, repo, "protect", other))
	if report.Project != other {
		t.Errorf("project = %q, want %q", report.Project, other)
	}
	if _, err := os.Stat(harness.SettingsPath(other)); err != nil {
		t.Errorf("protect PATH did not write that project's settings: %v", err)
	}
	if _, err := os.Stat(harness.SettingsPath(repo)); !os.IsNotExist(err) {
		t.Error("protect PATH wrote the current project's settings too")
	}
}

func TestProtectRefusesAPathThatIsNotADirectory(t *testing.T) {
	repo := harness.Project(t)
	missing := filepath.Join(t.TempDir(), "nowhere")
	if code, _, _ := harness.Run(t, repo, "protect", missing); code == harness.ExitOK {
		t.Error("protect accepted a path that does not exist")
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Error("protect created the missing project")
	}
}
