package setup

import (
	"bytes"
	"io/fs"
	"path"
	"path/filepath"

	"github.com/franwerner/open-record/internal/finding"
)

// SharedPlaceholder is how a skill or a subagent names the shared files
// (`{{OPENRECORD_SHARED}}/design.md`): deploy replaces it with the absolute
// path of the target's `_shared` directory, so the name holds wherever the
// files were deployed.
const SharedPlaceholder = "{{OPENRECORD_SHARED}}"

// SharedDir is the directory, under a deploy target, that holds the shared
// files. Its name starts with `_` so Claude Code never reads it as a skill
// or an agent of its own.
const SharedDir = "_shared"

// DeployInput is `deploy` once its argument is resolved: Into is the target
// directory (made absolute here), Version the build that records itself in
// the target's manifest.
type DeployInput struct {
	Into    string
	Version string
}

// DeployReport is `deploy`'s report: the absolute target, what happened to
// each path, and how many paths took each action.
type DeployReport struct {
	Into    string         `json:"into"`
	Changes []Change       `json:"changes"`
	Counts  map[string]int `json:"counts"`
}

// Deploy installs the bundled skills, subagents and shared files into
// in.Into, each with the shared placeholder replaced by the target's
// absolute `_shared` directory. What a previous deploy wrote decides what
// this one removes: without it a renamed skill or agent stays on disk
// forever and Claude Code keeps loading it.
func Deploy(d Deps, in DeployInput) (DeployReport, error) {
	into, err := filepath.Abs(in.Into)
	if err != nil {
		return DeployReport{}, finding.Errorf(finding.CodeUsage, "deploy: %v", err)
	}
	files, err := bundledFiles(d.Bundle, filepath.Join(into, SharedDir))
	if err != nil {
		return DeployReport{}, err
	}
	changes := planDeploy(d.Target, into, files)
	if err := applyDeploy(d.Target, into, files, changes, "openrecord "+in.Version); err != nil {
		return DeployReport{}, finding.Errorf(finding.CodeUsage, "deploy into %s: %v", into, err)
	}
	counts := map[string]int{}
	for _, change := range changes {
		counts[change.Action]++
	}
	return DeployReport{Into: into, Changes: changes, Counts: counts}, nil
}

// bundledFiles is everything deploy installs, at its path under the target:
// skills/<name>/SKILL.md, agents/<name>.md and _shared/<file>, each with the
// shared placeholder replaced by shared, the absolute `_shared` directory.
func bundledFiles(bundle fs.FS, shared string) ([]File, error) {
	var files []File
	entries, err := fs.ReadDir(bundle, "skills")
	if err != nil {
		return nil, finding.Errorf(finding.CodeUsage, "read bundled skills: %v", err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			files = append(files, File{Path: path.Join("skills", entry.Name(), "SKILL.md")})
		}
	}
	for _, dir := range []string{"agents", SharedDir} {
		entries, err := fs.ReadDir(bundle, dir)
		if err != nil {
			return nil, finding.Errorf(finding.CodeUsage, "read bundled %s: %v", dir, err)
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				files = append(files, File{Path: path.Join(dir, entry.Name())})
			}
		}
	}
	replacement := []byte(filepath.ToSlash(shared))
	for index := range files {
		source, err := fs.ReadFile(bundle, files[index].Path)
		if err != nil {
			return nil, finding.Errorf(finding.CodeUsage, "read %s: %v", files[index].Path, err)
		}
		files[index].Contents = bytes.ReplaceAll(source, []byte(SharedPlaceholder), replacement)
	}
	return files, nil
}
