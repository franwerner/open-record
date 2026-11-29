package cli

import (
	"bytes"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	openrecord "github.com/franwerner/open-record"
	"github.com/franwerner/open-record/internal/emit"
	"github.com/franwerner/open-record/internal/finding"
)

// sharedPlaceholder is how a skill or a subagent names the shared files
// (`{{OPENRECORD_SHARED}}/design.md`): deploy replaces it with the absolute
// path of the target's `_shared` directory, so the name holds wherever the
// files were deployed.
const sharedPlaceholder = "{{OPENRECORD_SHARED}}"

// sharedDir is the directory, under a deploy target, that holds the shared
// files. Its name starts with `_` so Claude Code never reads it as a skill
// or an agent of its own.
const sharedDir = "_shared"

type deployReport struct {
	Into    string         `json:"into"`
	Changes []emit.Change  `json:"changes"`
	Counts  map[string]int `json:"counts"`
}

// runDeploy is `openrecord deploy [PATH]`: the bundled skills, subagents and
// shared files, installed into a Claude Code configuration directory. It takes
// no flags; PATH defaults to the user's Claude configuration directory.
func runDeploy(env Env, args []string) error {
	into, err := noFlagsOnePath("deploy", args)
	if err != nil {
		return err
	}
	if into == "" {
		if into, err = claudeConfigDir(); err != nil {
			return err
		}
	}
	if into, err = filepath.Abs(into); err != nil {
		return Errorf(finding.CodeUsage, "deploy: %v", err)
	}

	files, err := bundledFiles(filepath.Join(into, sharedDir))
	if err != nil {
		return err
	}

	// What a previous deploy wrote is what makes a file this build no longer
	// ships removable. Without it a renamed skill or agent stays on disk
	// forever and Claude Code keeps loading it.
	changes := emit.Plan(into, files, emit.LoadManifest(into))
	if err := emit.Apply(into, files, changes, emit.Meta{Emitter: "openrecord " + version}); err != nil {
		return Errorf(finding.CodeUsage, "deploy into %s: %v", into, err)
	}
	counts := map[string]int{}
	for action, total := range emit.Counts(changes) {
		counts[string(action)] = total
	}
	return env.WriteJSON(deployReport{Into: into, Changes: changes, Counts: counts})
}

// noFlagsOnePath reads the arguments of a command that takes at most one
// path and no flag at all: any flag is a usage error, never ignored.
func noFlagsOnePath(name string, args []string) (string, error) {
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") {
			return "", Errorf(finding.CodeUsage, "%s takes no flags, got %s", name, arg)
		}
	}
	switch len(args) {
	case 0:
		return "", nil
	case 1:
		return args[0], nil
	default:
		return "", Errorf(finding.CodeUsage, "%s takes at most one path, got %d: %s",
			name, len(args), strings.Join(args, " "))
	}
}

// claudeConfigDir is the user's Claude Code configuration directory:
// $CLAUDE_CONFIG_DIR, or ~/.claude.
func claudeConfigDir() (string, error) {
	if dir := strings.TrimSpace(os.Getenv("CLAUDE_CONFIG_DIR")); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", Errorf(finding.CodeUsage, "cannot find the home directory for the Claude Code configuration: %v", err)
	}
	return filepath.Join(home, ".claude"), nil
}

// bundledFiles is everything deploy installs, at its path under the target:
// skills/<name>/SKILL.md, agents/<name>.md and _shared/<file>, each with the
// shared placeholder replaced by shared, the absolute `_shared` directory.
func bundledFiles(shared string) ([]emit.File, error) {
	var files []emit.File
	entries, err := fs.ReadDir(openrecord.Assets, "skills")
	if err != nil {
		return nil, Errorf(finding.CodeUsage, "read bundled skills: %v", err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			files = append(files, emit.File{Path: path.Join("skills", entry.Name(), "SKILL.md")})
		}
	}
	for _, dir := range []string{"agents", sharedDir} {
		entries, err := fs.ReadDir(openrecord.Assets, dir)
		if err != nil {
			return nil, Errorf(finding.CodeUsage, "read bundled %s: %v", dir, err)
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				files = append(files, emit.File{Path: path.Join(dir, entry.Name())})
			}
		}
	}
	replacement := []byte(filepath.ToSlash(shared))
	for index := range files {
		source, err := openrecord.Assets.ReadFile(files[index].Path)
		if err != nil {
			return nil, Errorf(finding.CodeUsage, "read %s: %v", files[index].Path, err)
		}
		files[index].Contents = bytes.ReplaceAll(source, []byte(sharedPlaceholder), replacement)
	}
	return files, nil
}
