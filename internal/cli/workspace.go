package cli

import (
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// workspace.go implements `openrecord workspace prepare add|remove`: the
// only way to write .openrecord/workspace.json, the commands `run start`
// runs inside a run's fresh worktree (issue 20, docs/reference/cli-run.md#workspace).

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

// prepareCommand reads the one positional argument both subcommands take:
// the command itself, given as a single quoted argument.
func prepareCommand(name string, args []string) (string, error) {
	if len(args) != 1 {
		return "", Errorf(finding.CodeUsage, "%s takes exactly one command, quoted as one argument (e.g. \"npm ci\"), got %d", name, len(args))
	}
	command := strings.TrimSpace(args[0])
	if command == "" {
		return "", Errorf(finding.CodeUsage, "%s: the command is empty", name)
	}
	return command, nil
}

func runWorkspacePrepareAdd(env Env, args []string) error {
	command, err := prepareCommand("workspace prepare add", args)
	if err != nil {
		return err
	}
	w, err := loadWorkspaceForWrite(env.Repo)
	if err != nil {
		return err
	}
	for _, existing := range w.Prepare {
		if existing == command {
			return Errorf(finding.CodeUsage, "%q is already declared", command)
		}
	}
	w.Prepare = append(w.Prepare, command)
	if err := w.Save(env.Repo); err != nil {
		return Errorf(finding.CodeUsage, "write %s: %v", store.WorkspaceFile, err)
	}
	return env.WriteJSON(map[string]any{"prepare": w.Prepare})
}

func runWorkspacePrepareRemove(env Env, args []string) error {
	command, err := prepareCommand("workspace prepare remove", args)
	if err != nil {
		return err
	}
	w, err := loadWorkspaceForWrite(env.Repo)
	if err != nil {
		return err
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
		return Errorf(finding.CodeUsage, "%q is not declared", command)
	}
	w.Prepare = kept
	if err := w.Save(env.Repo); err != nil {
		return Errorf(finding.CodeUsage, "write %s: %v", store.WorkspaceFile, err)
	}
	return env.WriteJSON(map[string]any{"prepare": w.Prepare})
}
