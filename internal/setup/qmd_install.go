package setup

import "github.com/franwerner/open-record/internal/finding"

// QmdInstallInput is `qmd install` once its flags are parsed: whether
// --force was given.
type QmdInstallInput struct {
	Force bool
}

// QmdInstall installs the pinned qmd with npm unless a usable one is already
// on the PATH and Force is false. Presence is not the question: a qmd that
// is on the PATH and does not run would otherwise leave a caller with no way
// forward. Absent or broken installs without being asked, because that is
// what the command is for; usable stops — replacing something that works is
// the caller's call, not ours. The report is what is there afterwards, never
// what the probe found before the install ran. This project's qmd state
// directory is made ready first, so the probe against it does not report a
// working qmd as broken.
func QmdInstall(d Deps, in QmdInstallInput) (map[string]any, error) {
	project, err := prepareProject(d.Qmd)
	if err != nil {
		return nil, err
	}
	status := project.Probe()
	usable := status.Installed && status.Usable != nil && *status.Usable
	if usable && !in.Force {
		note := "already installed and it is the pinned version; nothing to do"
		if !status.Pinned {
			note = "this qmd works but is not the pinned version; nothing was changed — " +
				"re-run with --force to install " + d.Qmd.PinnedVersion()
		}
		return map[string]any{
			"installed":      true,
			"usable":         true,
			"path":           status.Path,
			"version":        status.Version,
			"pinned_version": d.Qmd.PinnedVersion(),
			"note":           note,
		}, nil
	}

	if !d.Qmd.NodeAvailable() {
		return nil, finding.Errorf(finding.CodeUsage,
			"npm is required to install %s and is not on the PATH", d.Qmd.InstallSource())
	}

	// Streamed rather than captured: the tarball is prebuilt but still pulls a
	// large dependency tree, and a silent minute reads as a hang. The install
	// sees the plain process environment, never a project's pinned paths or
	// its `.env` keys (QMD-2).
	if err := d.Qmd.Install(); err != nil {
		return nil, finding.Errorf(finding.CodeUsage, "installing %s failed: %v", d.Qmd.InstallSource(), err)
	}

	installed := project.Check()
	if !installed.Installed {
		return nil, finding.Errorf(finding.CodeUsage,
			"the install reported success but %s is not on the PATH; check where npm puts global binaries", d.Qmd.Binary())
	}
	return map[string]any{
		"installed":      true,
		"path":           installed.Path,
		"version":        installed.Version,
		"pinned_version": d.Qmd.PinnedVersion(),
		// Emitting is what reconciles: the skills on disk still describe a
		// smaller tool than the one now present, and nothing else notices.
		"next": "re-deploy the skills with `openrecord deploy`",
	}, nil
}
