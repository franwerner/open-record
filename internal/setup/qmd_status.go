package setup

import (
	"path/filepath"

	"github.com/franwerner/open-record/internal/projectenv"
	"github.com/franwerner/open-record/internal/store"
)

// QmdReport is `qmd status`'s report.
type QmdReport struct {
	Installed bool   `json:"installed"`
	Usable    *bool  `json:"usable,omitempty"`
	Path      string `json:"path,omitempty"`
	Version   string `json:"version,omitempty"`
	// Pinned is what openrecord was built against. Without it a caller cannot
	// tell that the qmd they have is a different one.
	Pinned string `json:"pinned_version"`
	// ProjectIndexDir is this project's own qmd state directory, an absolute
	// path — not a secret, so unlike every QMD_* key it is reported in full.
	ProjectIndexDir string   `json:"project_index_dir"`
	Trouble         string   `json:"trouble,omitempty"`
	Project         string   `json:"project"`
	Needs           []string `json:"collections_needed"`
	// Missing is Needs minus whatever is already registered, only populated
	// when the collections could actually be listed.
	Missing []string `json:"collections_missing,omitempty"`
	// Sources never carries a value, only where each key came from.
	Sources map[string]string `json:"sources"`
	Note    string            `json:"note,omitempty"`
}

// QmdStatusInput is `qmd status` once cli has resolved where it runs: the
// repository and the invocation's merged environment, read before any path
// is pinned.
type QmdStatusInput struct {
	Repo string
	Vars projectenv.Vars
}

// QmdStatus reports whether qmd is installed, runs, and is the pinned
// release; the collections this project needs and, when qmd can list them,
// which are missing; where each QMD_* key came from; and one note naming
// what stands between the caller and a working search. It makes this
// project's qmd state directory ready first: probing against a missing
// directory would report a working qmd as broken.
func QmdStatus(d Deps, in QmdStatusInput) (QmdReport, error) {
	project, err := prepareProject(d.Qmd)
	if err != nil {
		return QmdReport{}, err
	}
	status := project.Probe()
	report := QmdReport{
		Installed:       status.Installed,
		Usable:          status.Usable,
		Path:            status.Path,
		Version:         status.Version,
		Pinned:          d.Qmd.PinnedVersion(),
		ProjectIndexDir: project.Dir(),
		Trouble:         status.Trouble,
		Project:         filepath.Base(in.Repo),
		Sources:         qmdSources(in.Vars),
	}

	// What registration this project needs is ours to say; whether it has been
	// done lives in qmd's own configuration, in qmd's own format, and reading
	// that would break the day it changes.
	if declared, err := store.LoadComponents(in.Repo); err == nil {
		report.Needs = d.Qmd.Collections(report.Project, declared.IDs())
		if status.Usable != nil && *status.Usable {
			if registered, listErr := project.ListCollections(); listErr == nil {
				report.Missing = missingCollections(report.Needs, registered)
			}
		}
	} else {
		report.Note = "no components declared yet, so the collections this project needs are not known"
	}

	// Most specific first: a caller acts on one note, so it should be the one
	// standing between them and a working search.
	switch {
	case !status.Installed:
		report.Note = "not installed — searches fall back to the deterministic steps and say the semantic way was unavailable"
	case status.Usable != nil && !*status.Usable:
		report.Note = "on the PATH but it does not run, so every search will fail — reinstall with `openrecord qmd install --force`"
	case !status.Pinned:
		report.Note = "this is not the version openrecord was built against (" + d.Qmd.PinnedVersion() +
			"); install that one with `openrecord qmd install --force` if searches behave oddly"
	}
	return report, nil
}
