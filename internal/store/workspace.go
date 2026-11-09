package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
)

// WorkspaceFile declares what a fresh worktree needs before anything in it
// can run (issue 20): the commands `run start` runs, in order, inside a
// run's newly created worktree — installing dependencies, generating
// files. A worktree carries only what git versions, so whatever the
// project's checks need that git ignores has to be rebuilt there. Written
// only by `openrecord workspace prepare add|remove`.
const WorkspaceFile = Root + "/workspace.json"

// Workspace is workspace.json.
type Workspace struct {
	Version string `json:"version"`
	// Prepare runs in this exact order: a later command may depend on an
	// earlier one (generate after install), so it is never sorted.
	Prepare []string `json:"prepare"`
	// Hash is the integrity stamp; last field on purpose, like every
	// other JSON file under .openrecord/.
	Hash string `json:"hash,omitempty"`
}

// StoredHash implements HashCarrier.
func (w Workspace) StoredHash() string { return w.Hash }

// WithHash implements HashCarrier.
func (w Workspace) WithHash(hash string) any {
	w.Hash = hash
	return w
}

// LoadWorkspace reads the declaration. Absence is benign: a project that
// needs no preparation never declares one.
func LoadWorkspace(repo string) (Workspace, error) {
	raw, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(WorkspaceFile)))
	if err != nil {
		if os.IsNotExist(err) {
			return Workspace{}, finding.Errorf(finding.CodeWorkspaceUndeclared,
				"no %s: nothing prepares a new worktree", WorkspaceFile).At(WorkspaceFile)
		}
		return Workspace{}, finding.Errorf(finding.CodeWorkspaceUnreadable, "read %s: %v", WorkspaceFile, err).At(WorkspaceFile)
	}
	var w Workspace
	if err := json.Unmarshal(raw, &w); err != nil {
		return Workspace{}, finding.Errorf(finding.CodeWorkspaceUnreadable, "parse %s: %v", WorkspaceFile, err).At(WorkspaceFile)
	}
	if w.Version != Format {
		return Workspace{}, finding.Errorf(finding.CodeStoreFormatUnknown,
			"%s declares format %q; this build understands %q", WorkspaceFile, w.Version, Format).At(WorkspaceFile)
	}
	return w, nil
}

// IsWorkspaceUndeclared reports that no workspace.json exists yet.
func IsWorkspaceUndeclared(err error) bool {
	item, ok := err.(finding.Finding)
	return ok && item.Code == finding.CodeWorkspaceUndeclared
}

// VerifyWorkspace runs VerifyHash over workspace.json as it sits on disk.
func VerifyWorkspace(repo string, w Workspace) []finding.Finding {
	raw, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(WorkspaceFile)))
	if err != nil {
		return nil
	}
	return VerifyHash(WorkspaceFile, raw, w)
}

// Validate reports an empty or duplicated command.
func (w Workspace) Validate() []finding.Finding {
	var findings []finding.Finding
	seen := map[string]bool{}
	for _, command := range w.Prepare {
		trimmed := strings.TrimSpace(command)
		if trimmed == "" {
			findings = append(findings, finding.Errorf(finding.CodeWorkspaceCommandEmpty,
				"an empty prepare command").At(WorkspaceFile))
			continue
		}
		if seen[trimmed] {
			findings = append(findings, finding.Errorf(finding.CodeWorkspaceCommandDuplicate,
				"%q is declared more than once", trimmed).At(WorkspaceFile))
		}
		seen[trimmed] = true
	}
	return findings
}

// Save writes the declaration, stamping the format and the hash.
func (w Workspace) Save(repo string) error {
	w.Version = Format
	if w.Prepare == nil {
		w.Prepare = []string{}
	}
	hash, err := StampHash(w)
	if err != nil {
		return err
	}
	w.Hash = hash
	raw, err := json.MarshalIndent(w, "", "  ")
	if err != nil {
		return err
	}
	target := filepath.Join(repo, filepath.FromSlash(WorkspaceFile))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, append(raw, '\n'), 0o644)
}
