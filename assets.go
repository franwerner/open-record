// Package openrecord carries the files the binary ships with.
//
// The embed lives at the module root because go:embed cannot reach upwards: the
// skills, the subagents and the shared files are authored under deploy/, where
// they are read and reviewed, and this is the only place that can pick them all
// up without a copy that would drift.
package openrecord

import (
	"embed"
	"io/fs"
)

// embedded holds deploy/: the agent skills, the subagent definitions and the
// files they share — everything `openrecord deploy` installs, and nothing else.
// The concerns and verification catalogues are not here: internal/catalogue
// and internal/verification each embed their own JSON.
//
// `_shared` is named on its own line: a directory pattern skips names that
// start with `_`, but a pattern naming one directly embeds it.
//
//go:embed deploy/skills
//go:embed deploy/agents
//go:embed deploy/_shared
var embedded embed.FS

// BundleFS is what Bundle offers: reading a file and listing a directory.
type BundleFS interface {
	fs.ReadFileFS
	fs.ReadDirFS
}

// Bundle is deploy/ with that prefix stripped, so every path in it is the
// path the file is installed at under the target: skills/<name>/SKILL.md,
// agents/<name>.md, _shared/<file>.
var Bundle = mustSub(embedded, "deploy")

func mustSub(fsys embed.FS, dir string) BundleFS {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		panic(err)
	}
	return sub.(BundleFS)
}
