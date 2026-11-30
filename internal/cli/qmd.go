package cli

import (
	"flag"
	"path/filepath"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/qmd"
	"github.com/franwerner/open-record/internal/setup"
	"github.com/franwerner/open-record/internal/store"
)

// runtimeFor builds the Runtime for this project's qmd state without
// preparing it. `qmd index` controls exactly when the directory is created
// or destroyed (D9); every other qmd command goes through qmdRuntime, which
// prepares immediately.
func runtimeFor(env Env) (qmd.Runtime, error) {
	repo, err := filepath.Abs(env.Repo)
	if err != nil {
		return qmd.Runtime{}, Errorf(finding.CodeUsage, "resolving --repo: %v", err)
	}
	dir := filepath.Join(repo, filepath.FromSlash(store.Root), qmd.DirName)
	return qmd.Runtime{Dir: dir, Environ: env.Vars.With(qmd.Pinned(dir)).Environ()}, nil
}

// qmdRuntime is the Runtime every qmd call goes through except `qmd index`:
// this project's own state directory, made absolute, its pinned paths
// folded over the merged environment, made ready before anything runs
// against it. Probing against a missing directory would report a working
// qmd as broken, and `qmd install` would reinstall it for no reason.
func qmdRuntime(env Env) (qmd.Runtime, error) {
	rt, err := runtimeFor(env)
	if err != nil {
		return qmd.Runtime{}, err
	}
	if err := rt.Prepare(); err != nil {
		return qmd.Runtime{}, Errorf(finding.CodeUsage, "preparing %s: %v", rt.Dir, err)
	}
	return rt, nil
}

// qmdReport and qmdIndexReport are the JSON `qmd status` and `qmd index`
// write.
type (
	qmdReport      = setup.QmdReport
	qmdIndexReport = setup.QmdIndexReport
)

// runQmdStatus is `openrecord qmd status` (setup.QmdStatus).
func runQmdStatus(env Env, args []string) error {
	flags := flagSet("qmd status")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	rt, err := qmdRuntime(env)
	if err != nil {
		return err
	}
	report := setup.QmdStatus(setupDeps(env), setup.QmdStatusInput{Repo: env.Repo, Project: qmdProject{rt: rt}, Vars: env.Vars})
	return env.WriteJSON(report)
}

func qmdInstallFlags(flags *flag.FlagSet) *bool {
	return flags.Bool("force", false, "install even when a usable qmd is already on the PATH")
}

// runQmdInstall is `openrecord qmd install [--force]` (setup.QmdInstall).
func runQmdInstall(env Env, args []string) error {
	flags := flagSet("qmd install")
	force := qmdInstallFlags(flags)
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	rt, err := qmdRuntime(env)
	if err != nil {
		return err
	}
	report, err := setup.QmdInstall(setupDeps(env), setup.QmdInstallInput{Force: *force, Project: qmdProject{rt: rt}})
	if err != nil {
		return err
	}
	return env.WriteJSON(report)
}

func qmdIndexFlags(flags *flag.FlagSet) *bool {
	return flags.Bool("rebuild", false, "delete the project's qmd index entirely and build it from scratch")
}

// runQmdIndex is `openrecord qmd index [--rebuild]` (setup.QmdIndex): this
// project's own qmd index, filled from scratch or incrementally.
func runQmdIndex(env Env, args []string) error {
	flags := flagSet("qmd index")
	rebuild := qmdIndexFlags(flags)
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	if rest := flags.Args(); len(rest) > 0 {
		return Errorf(finding.CodeUsage, "qmd index takes no positional arguments, got %q", rest[0])
	}
	report, err := setup.QmdIndex(setupDeps(env), setup.QmdIndexInput{Repo: env.Repo, Rebuild: *rebuild})
	if err != nil {
		return err
	}
	return env.WriteJSON(report)
}
