// Package openrecord carries the files the binary ships with.
//
// The embed lives at the module root because go:embed cannot reach upwards: the
// catalogue, the skills, the subagents and the shared files are authored where
// they are read and reviewed, and this is the only place that can pick them all
// up without a copy that would drift.
package openrecord

import "embed"

// Assets holds the agent skills, the subagent definitions and the files they
// share, which `openrecord deploy` installs. The concerns and verification
// catalogues are not here: internal/catalogue and internal/verification each
// embed their own JSON.
//
// `_shared` is named on its own line: a directory pattern skips names that
// start with `_`, but a pattern naming one directly embeds it.
//
//go:embed skills
//go:embed agents
//go:embed _shared
var Assets embed.FS
