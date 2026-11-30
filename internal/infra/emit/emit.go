// Package emit is the adapter behind setup's Target port: it reads, writes and
// removes single files under a directory, and loads and saves the manifest
// that remembers what the last deploy wrote there (docs/ARCHITECTURE.md).
//
// It decides nothing. Which files are created, overwritten, removed or kept is
// internal/setup's rule; this package carries out what it is told. The
// manifest is the reason it exists: without it, a skill that is renamed or
// dropped in a later release stays on disk forever, because nothing knows it
// was ours.
package emit

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ManifestName is the record of the last emit, kept in the target directory
// because the directory is the unit: move it and its history moves with it.
const ManifestName = ".openrecord-emitted.json"

// manifestVersion guards the shape. A manifest this build does not understand
// is treated as absent rather than misread — the cost is a stale file left
// behind, against corrupting a directory we do not understand.
const manifestVersion = 1

// Entry is one file a previous emit wrote, and the hash of what it wrote.
type Entry struct {
	Path string `json:"path"`
	Hash string `json:"hash"`
}

// Manifest is what the last successful emit left behind. It holds no content —
// only enough to decide, later, whether a file is still ours to remove.
//
// A manifest written by an earlier build that still carries the retired
// `with_qmd` field decodes cleanly: encoding/json ignores an unknown field on
// read, and this build never writes it back.
type Manifest struct {
	Version int     `json:"version"`
	Emitter string  `json:"emitter"`
	Entries []Entry `json:"entries"`
}

// LoadManifest reads what a previous emit left. An absent or unreadable
// manifest reads as empty: the worst outcome is a stale file nobody removes,
// which is better than deleting from a record we cannot trust.
func LoadManifest(dir string) Manifest {
	raw, err := os.ReadFile(filepath.Join(dir, ManifestName))
	if err != nil {
		return Manifest{}
	}
	var manifest Manifest
	if err := json.Unmarshal(raw, &manifest); err != nil || manifest.Version != manifestVersion {
		return Manifest{}
	}
	return manifest
}

// SaveManifest records entries as what emitter wrote into dir, through a
// temporary file so an interrupted run leaves the old manifest intact rather
// than a truncated one that reads as empty.
func SaveManifest(dir string, entries []Entry, emitter string) error {
	manifest := Manifest{Version: manifestVersion, Emitter: emitter, Entries: entries}
	raw, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	temporary := filepath.Join(dir, ManifestName+".tmp")
	if err := os.WriteFile(temporary, append(raw, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(temporary, filepath.Join(dir, ManifestName))
}

// Read returns the contents of path under dir, and whether it could be read.
func Read(dir, path string) ([]byte, bool) {
	raw, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(path)))
	if err != nil {
		return nil, false
	}
	return raw, true
}

// errOutside refuses a path that is not under the directory: absolute,
// empty, or climbing out with `..`. The caller never asks for one; this is
// the last line, so a mistake upstream cannot write or delete elsewhere.
var errOutside = errors.New("not a path under the target")

func under(dir, path string) (string, error) {
	if !filepath.IsLocal(filepath.FromSlash(path)) {
		return "", fmt.Errorf("%s: %w", path, errOutside)
	}
	return filepath.Join(dir, filepath.FromSlash(path)), nil
}

// Write replaces path under dir with contents, creating its directories.
func Write(dir, path string, contents []byte) error {
	target, err := under(dir, path)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, contents, 0o644)
}

// Remove deletes path under dir — a file already gone is not an error — and
// then every directory the deletion left empty, stopping at dir, which is
// never removed because the caller named it.
func Remove(dir, path string) error {
	target, err := under(dir, path)
	if err != nil {
		return err
	}
	if err := os.Remove(target); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	pruneEmptyParents(dir, filepath.Dir(target))
	return nil
}

func pruneEmptyParents(root, dir string) {
	root = filepath.Clean(root)
	for dir = filepath.Clean(dir); strings.HasPrefix(dir, root) && dir != root; dir = filepath.Dir(dir) {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) > 0 {
			return
		}
		if err := os.Remove(dir); err != nil {
			return
		}
	}
}
