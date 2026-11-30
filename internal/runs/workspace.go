package runs

import (
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// `openrecord workspace prepare add|remove`: the only way to write
// .openrecord/workspace.json, the commands `run start` runs inside a run's
// fresh worktree (issue 20, docs/reference/cli-run.md#workspace).

func loadWorkspaceForWrite(repo string) (store.Workspace, error) {
	w, err := store.LoadWorkspace(repo)
	if err != nil {
		if store.IsWorkspaceUndeclared(err) {
			return store.Workspace{}, nil
		}
		return store.Workspace{}, err
	}
	if findings := store.VerifyWorkspace(repo, w); len(findings) > 0 {
		return store.Workspace{}, findings[0]
	}
	return w, nil
}

// AddPrepare declares one more prepare command, after the ones already
// declared, and returns the whole list.
func AddPrepare(repo, command string) ([]string, error) {
	w, err := loadWorkspaceForWrite(repo)
	if err != nil {
		return nil, err
	}
	for _, existing := range w.Prepare {
		if existing == command {
			return nil, finding.Errorf(finding.CodeUsage, "%q is already declared", command)
		}
	}
	w.Prepare = append(w.Prepare, command)
	if err := w.Save(repo); err != nil {
		return nil, finding.Errorf(finding.CodeUsage, "write %s: %v", store.WorkspaceFile, err)
	}
	return w.Prepare, nil
}

// RemovePrepare removes one declared prepare command and returns what is
// left.
func RemovePrepare(repo, command string) ([]string, error) {
	w, err := loadWorkspaceForWrite(repo)
	if err != nil {
		return nil, err
	}
	kept := make([]string, 0, len(w.Prepare))
	found := false
	for _, existing := range w.Prepare {
		if existing == command {
			found = true
			continue
		}
		kept = append(kept, existing)
	}
	if !found {
		return nil, finding.Errorf(finding.CodeUsage, "%q is not declared", command)
	}
	w.Prepare = kept
	if err := w.Save(repo); err != nil {
		return nil, finding.Errorf(finding.CodeUsage, "write %s: %v", store.WorkspaceFile, err)
	}
	return w.Prepare, nil
}
