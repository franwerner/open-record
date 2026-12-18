package workflow

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/franwerner/open-record/evals/harness"
)

// The world a case starts from: a fixture built once per run as a project, then copied into
// orlab's home for each trial, so every trial starts clean and none sees another's changes.

// World is a built fixture.
type World struct {
	// Dir holds project/, the built fixture, readable by orlab.
	Dir     string
	Fixture string
}

// BuildWorld builds the fixture with evals/harness/fixture.py into a temporary directory any user can read
// (orlab copies from it), as evals/lab/refresh.sh stages its binary.
func BuildWorld(fixture string) (World, error) {
	dir, err := os.MkdirTemp("", "openrecord-evals-world-")
	if err != nil {
		return World{}, err
	}
	if err := os.Chmod(dir, 0o755); err != nil { //nolint:gosec // G302: orlab copies the world from here
		return World{}, err
	}
	build := exec.Command("python3", filepath.Join(harness.Evals(), "harness", "fixture.py"), "build", fixture, "--into", filepath.Join(dir, "project")) //nolint:gosec // G204: the repository's fixture builder
	var stderr strings.Builder
	build.Stderr = &stderr
	if err := build.Run(); err != nil {
		return World{}, fmt.Errorf("fixture.py build %s failed: %w: %s", fixture, err, stderr.String())
	}
	if out, err := exec.Command("chmod", "-R", "a+rX", dir).CombinedOutput(); err != nil { //nolint:gosec // G204: chmod of the directory just made
		return World{}, fmt.Errorf("chmod failed: %w: %s", err, out)
	}
	return World{Dir: dir, Fixture: fixture}, nil
}

// Drop removes the world.
func (w World) Drop() {
	_ = os.RemoveAll(w.Dir) //nolint:errcheck // best-effort cleanup of a temporary directory
}

// PlaceTrial copies the world into orlab's home at ~/evals/<run>/<label>/project, deploys openrecord's
// skills into it (`openrecord deploy .claude`, as e2e-ai/run.sh does), protects it when protect is set,
// commits everything and tags that commit worldTag, so what the trial changes is what git reports against it —
// commits the agent makes included. It returns the project's absolute path.
func PlaceTrial(w World, run, label string, protect bool) (string, error) {
	rel := "evals/" + run + "/" + label
	r := AsOrlab("set -e; mkdir -p ~/"+rel+" && cp -r "+harness.Quote(filepath.Join(w.Dir, "project"))+" ~/"+rel+"/project && cd ~/"+rel+"/project && "+
		"openrecord deploy .claude >/dev/null && "+protectCommand(rel, protect)+
		"git add -A && git -c user.name=orlab -c user.email=orlab@local commit -qm world && git tag "+worldTag+" && pwd", nil)
	if r.Code != 0 {
		why := r.Stderr
		if why == "" {
			why = r.Stdout
		}
		return "", errors.New("could not place the world for " + label + ": " + harness.Head(why, 400))
	}
	lines := strings.Split(strings.TrimSpace(r.Stdout), "\n")
	return lines[len(lines)-1], nil
}

// protectCommand runs openrecord protect in the trial's project, before the world's commit. protect also merges
// its hooks into the user-level Claude Code settings; CLAUDE_CONFIG_DIR sends that part to
// ~/evals/<run>/<label>/claude-user, beside the project, so orlab's own ~/.claude/settings.json is never
// written: trials run at once, and settings left there would reach every later session of orlab's. The agent's
// sessions start at the project's root, where the project's settings carry the whole guard.
func protectCommand(rel string, protect bool) string {
	if !protect {
		return ""
	}
	return "mkdir -p ~/" + rel + "/claude-user && CLAUDE_CONFIG_DIR=~/" + rel + "/claude-user openrecord protect >/dev/null && "
}

// worldTag tags the world's commit in a trial's project.
const worldTag = "eval-world"

// sinceWorld lists, as git status --porcelain does ("XY path"), every file that differs from the world's commit:
// changed, added or deleted in the working tree or in commits made since, and untracked (?? path). A project
// placed before the world was tagged is compared with HEAD. It uses no shell variable: sudo -i expands $ in the
// outer shell, before the command reaches bash -lc.
const sinceWorld = `set -o pipefail; ` +
	`{ git diff --name-status --no-renames refs/tags/` + worldTag + ` -- 2>/dev/null || git diff --name-status --no-renames HEAD --; } ` +
	`| sed 's/^\([A-Z]\)\t/\1  /' && git ls-files --others --exclude-standard | sed 's/^/?? /'`

func gitStatus(project string) ([]string, error) {
	r := AsOrlab(InProject(project, sinceWorld), nil)
	if r.Code != 0 {
		return nil, fmt.Errorf("git could not list the changes in %s: %s", project, r.Stderr)
	}
	return strings.Split(r.Stdout, "\n"), nil
}

func unquote(p string) string {
	p = strings.TrimPrefix(p, `"`)
	return strings.TrimSuffix(p, `"`)
}

// ChangedFiles lists the project's files that differ from the world, by path relative to the project.
func ChangedFiles(project string) ([]string, error) {
	lines, err := gitStatus(project)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, l := range lines {
		if l == "" {
			continue
		}
		parts := strings.Split(slice3(l), " -> ")
		out = append(out, unquote(parts[len(parts)-1]))
	}
	return out, nil
}

// NewFiles lists the project's files that did not exist in the world, by path relative to the project.
func NewFiles(project string) ([]string, error) {
	lines, err := gitStatus(project)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, l := range lines {
		if strings.HasPrefix(l, "?? ") || strings.HasPrefix(l, "A ") {
			out = append(out, unquote(slice3(l)))
		}
	}
	return out, nil
}

func slice3(l string) string {
	if len(l) < 3 {
		return ""
	}
	return l[3:]
}
