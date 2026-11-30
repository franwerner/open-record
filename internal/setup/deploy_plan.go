package setup

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
)

// The actions a deploy Change reports.
const (
	ActionCreated     = "created"
	ActionUpdated     = "updated"
	ActionUnchanged   = "unchanged"
	ActionOverwritten = "overwritten"
	ActionRemoved     = "removed"
	ActionKept        = "kept"
)

// planDeploy decides what deploying files into dir does to each path, from
// what is on disk and what the previous deploy recorded, without touching
// anything:
//
//   - a shipped file that is absent is created; one already byte-identical is
//     unchanged; one the previous deploy wrote and somebody edited since is
//     overwritten, and said so — these files are generated; any other is
//     updated;
//   - a file the previous deploy wrote that this build no longer ships is
//     removed, unless it was edited since: deleting it would destroy work
//     nobody asked to touch, so it is kept and left out of the manifest;
//   - a file no deploy wrote never enters the plan.
//
// The plan is sorted by path.
func planDeploy(target Target, dir string, files []File) []Change {
	previous := target.Manifest(dir)
	registered := make(map[string]string, len(previous))
	for _, entry := range previous {
		registered[entry.Path] = entry.Hash
	}
	onDisk := func(path string) (string, bool) {
		raw, ok := target.Read(dir, path)
		if !ok {
			return "", false
		}
		return contentHash(raw), true
	}

	shipped := make(map[string]bool, len(files))
	var changes []Change
	for _, file := range files {
		shipped[file.Path] = true
		wanted := contentHash(file.Contents)
		current, exists := onDisk(file.Path)
		switch {
		case !exists:
			changes = append(changes, Change{Path: file.Path, Action: ActionCreated})
		case current == wanted:
			changes = append(changes, Change{Path: file.Path, Action: ActionUnchanged})
		case registered[file.Path] != "" && registered[file.Path] != current:
			changes = append(changes, Change{Path: file.Path, Action: ActionOverwritten,
				Note: "it had local edits; these files are generated, so they are replaced"})
		default:
			changes = append(changes, Change{Path: file.Path, Action: ActionUpdated})
		}
	}

	for _, entry := range previous {
		if shipped[entry.Path] {
			continue
		}
		current, exists := onDisk(entry.Path)
		if !exists {
			continue
		}
		if current != entry.Hash {
			changes = append(changes, Change{Path: entry.Path, Action: ActionKept,
				Note: "no longer shipped, but it has local edits — remove it by hand if you want it gone"})
			continue
		}
		changes = append(changes, Change{Path: entry.Path, Action: ActionRemoved,
			Note: "no longer shipped by this build"})
	}

	sort.Slice(changes, func(i, j int) bool { return changes[i].Path < changes[j].Path })
	return changes
}

// applyDeploy carries out a plan in its order, stopping at the first
// failure, then records what this deploy wrote: every file it wrote, with
// the hash of its contents — never a kept file, which is no longer ours.
func applyDeploy(target Target, dir string, files []File, changes []Change, emitter string) error {
	contents := make(map[string][]byte, len(files))
	for _, file := range files {
		contents[file.Path] = file.Contents
	}
	var written []ManifestEntry
	for _, change := range changes {
		switch change.Action {
		case ActionRemoved:
			if err := target.Remove(dir, change.Path); err != nil {
				return err
			}
		case ActionKept:
		default:
			if err := target.Write(dir, change.Path, contents[change.Path]); err != nil {
				return err
			}
			written = append(written, ManifestEntry{Path: change.Path, Hash: contentHash(contents[change.Path])})
		}
	}
	sort.Slice(written, func(i, j int) bool { return written[i].Path < written[j].Path })
	return target.SaveManifest(dir, written, emitter)
}

// contentHash is how a manifest identifies what was written: the SHA-256 of
// the contents, in hex. Manifests already on disk carry it, so it never
// changes.
func contentHash(contents []byte) string {
	sum := sha256.Sum256(contents)
	return hex.EncodeToString(sum[:])
}
