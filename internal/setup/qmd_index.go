package setup

import (
	"os"
	"path/filepath"
	"sort"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/projectenv"
	"github.com/franwerner/open-record/internal/store"
)

// QmdIndexSkip is one derived collection this run did not register, and why.
type QmdIndexSkip struct {
	Collection string `json:"collection"`
	Reason     string `json:"reason"`
}

// QmdIndexReport is `qmd index`'s report.
type QmdIndexReport struct {
	Project         string         `json:"project"`
	ProjectIndexDir string         `json:"project_index_dir"`
	Rebuilt         bool           `json:"rebuilt"`
	Added           []string       `json:"added"`
	Kept            []string       `json:"kept"`
	Skipped         []QmdIndexSkip `json:"skipped"`
	Unmanaged       []string       `json:"unmanaged"`
	Embedded        bool           `json:"embedded"`
}

// QmdIndexInput is `qmd index` once its flags are parsed: the repository
// and whether --rebuild was given.
type QmdIndexInput struct {
	Repo    string
	Rebuild bool
}

// QmdIndex fills this project's own qmd index from scratch (Rebuild) or
// incrementally. The order below is D9, exactly: nothing is written until
// the components file is confirmed to exist and qmd is confirmed present.
func QmdIndex(d Deps, in QmdIndexInput) (QmdIndexReport, error) {
	// (1) The store must be declared before anything is written at all.
	declared, err := store.LoadComponents(in.Repo)
	if err != nil {
		return QmdIndexReport{}, finding.Errorf(finding.CodeUsage, "%v", err)
	}

	// (2) qmd has to be on the PATH before anything is written.
	if !d.Qmd.Installed() {
		return QmdIndexReport{}, finding.Errorf(finding.CodeUsage, "qmd is not installed; install it with `openrecord qmd install`")
	}

	project, err := d.Qmd.Project()
	if err != nil {
		return QmdIndexReport{}, err
	}

	// (3) Hard, unconditional: the project's `.env` is protected the moment
	// this command touches a declared store, regardless of what follows.
	if err := projectenv.EnsureIgnored(in.Repo); err != nil {
		return QmdIndexReport{}, finding.Errorf(finding.CodeUsage, "protecting %s: %v", projectenv.EnvFile, err)
	}

	// (4) Rebuild destroys first; either way the directory exists next.
	if in.Rebuild {
		if err := project.Reset(); err != nil {
			return QmdIndexReport{}, finding.Errorf(finding.CodeUsage, "removing %s: %v", project.Dir(), err)
		}
	}
	if err := project.Prepare(); err != nil {
		return QmdIndexReport{}, finding.Errorf(finding.CodeUsage, "preparing %s: %v", project.Dir(), err)
	}

	// (5) qmd must actually run, or nothing below can be trusted.
	status := project.Probe()
	if !status.Installed || status.Usable == nil || !*status.Usable {
		return QmdIndexReport{}, finding.Errorf(finding.CodeUsage, "qmd is on the PATH but does not run; reinstall it with `openrecord qmd install --force`")
	}

	repoAbs, err := filepath.Abs(in.Repo)
	if err != nil {
		return QmdIndexReport{}, finding.Errorf(finding.CodeUsage, "resolving --repo: %v", err)
	}
	name := filepath.Base(in.Repo)
	derived := d.Qmd.Collections(name, declared.IDs())
	dirs := collectionDirs(d.Qmd, repoAbs, name, declared.IDs())

	// (6) List, then register exactly what is missing.
	registered, err := project.ListCollections()
	if err != nil {
		return QmdIndexReport{}, finding.Errorf(finding.CodeUsage, "listing qmd collections: %v", err)
	}
	have := make(map[string]bool, len(registered))
	for _, collection := range registered {
		have[collection] = true
	}
	wanted := make(map[string]bool, len(derived))
	for _, collection := range derived {
		wanted[collection] = true
	}

	report := QmdIndexReport{
		Project: name, ProjectIndexDir: project.Dir(), Rebuilt: in.Rebuild,
		Added: []string{}, Kept: []string{}, Skipped: []QmdIndexSkip{}, Unmanaged: []string{},
	}
	keptAny := false
	for _, collection := range derived {
		if have[collection] {
			report.Kept = append(report.Kept, collection)
			keptAny = true
			continue
		}
		dir := dirs[collection]
		if _, statErr := os.Stat(dir); statErr != nil {
			report.Skipped = append(report.Skipped, QmdIndexSkip{Collection: collection, Reason: "the source directory does not exist"})
			continue
		}
		if err := project.AddCollection(collection, dir); err != nil {
			return QmdIndexReport{}, finding.Errorf(finding.CodeUsage, "registering %s: %v", collection, err)
		}
		report.Added = append(report.Added, collection)
	}
	for _, collection := range registered {
		if !wanted[collection] {
			report.Unmanaged = append(report.Unmanaged, collection)
		}
	}
	sort.Strings(report.Unmanaged)

	// (7) Kept collections pick up new or changed records.
	if keptAny {
		if err := project.Update(); err != nil {
			return QmdIndexReport{}, finding.Errorf(finding.CodeUsage, "updating qmd collections: %v", err)
		}
	}

	// (8) Always last.
	if err := project.Embed(); err != nil {
		return QmdIndexReport{}, finding.Errorf(finding.CodeUsage, "embedding: %v", err)
	}
	report.Embedded = true
	return report, nil
}
