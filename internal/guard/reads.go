package guard

import (
	"encoding/json"
	pathpkg "path"
	"path/filepath"
	"strings"

	"github.com/franwerner/open-record/internal/runs"
	"github.com/franwerner/open-record/internal/store"
)

// Task 27: every read of a record's body comes from something openrecord
// handed out — a served record a review marked governs or contradicts, an
// open run's plan, or a path the person wrote — so every read traces back to
// a query or to the person. `impact` only lists; it hands nothing out.
// The hand-outs are store grants, kept per Claude Code session.

// recordRead is what a read-only tool call aims at in the store: one
// record (Record, store-relative like "decisions/api/x.md"), or a whole
// folder of records (Folder).
type recordRead struct {
	Record string
	Folder string
}

// readTarget is the record or record folder a Read or Grep call reads, if
// any. Glob only lists names and is not a read (navigating the store is task
// 29's question); a Grep with no path searches the project, not the store.
func readTarget(tool string, raw json.RawMessage) (recordRead, bool) {
	var fields struct {
		FilePath string `json:"file_path"`
		Path     string `json:"path"`
	}
	if err := json.Unmarshal(raw, &fields); err != nil {
		return recordRead{}, false
	}
	var path string
	switch tool {
	case "Read":
		path = fields.FilePath
	case "Grep":
		path = fields.Path
	default:
		return recordRead{}, false
	}
	if path == "" {
		return recordRead{}, false
	}
	return classifyStorePath(path)
}

// classifyStorePath tells a record file from a folder that holds records.
// An INDEX.md, and every file of the store that is not a record
// (components.json, a run, a stored search), is not a record read.
func classifyStorePath(path string) (recordRead, bool) {
	// The trailing slash lets the store's own folder (".../.openrecord")
	// match like anything under it.
	// Cleaned first, so a "." or ".." segment, or a doubled slash, never
	// hides which record a path names.
	rel, inside := storeRelativePath(strings.TrimSuffix(pathpkg.Clean(filepath.ToSlash(path)), "/") + "/")
	rel = strings.TrimSuffix(rel, "/")
	if !inside || !strings.HasPrefix(rel, store.Root) {
		return recordRead{}, false
	}
	within := strings.TrimPrefix(strings.TrimPrefix(rel, store.Root), "/")
	if within == "" {
		return recordRead{Folder: rel}, true
	}
	top := strings.SplitN(within, "/", 2)[0]
	if top != string(store.Decisions) && top != string(store.Specs) {
		return recordRead{}, false
	}
	if !strings.HasSuffix(within, ".md") {
		return recordRead{Folder: rel}, true
	}
	if filepath.Base(within) == store.IndexFile {
		return recordRead{}, false
	}
	return recordRead{Record: within}, true
}

// readReason is the denial for a record read nothing enabled.
func readReason(target recordRead) string {
	if target.Folder != "" {
		return "`" + target.Folder + "` holds records: find them with `openrecord search` instead of searching the folder yourself, then read the ones you mark governs or contradicts with `openrecord review mark`."
	}
	return "`" + store.Root + "/" + target.Record + "` is a record nothing has handed to this session yet: for a task, `openrecord impact --files ... --for-review` hands over what matters to it; otherwise find it with `openrecord search` or a ranked `openrecord impact --files` (a served record may be read once `openrecord review mark` marks it governs or contradicts), or an open run's plan (`openrecord run status`), or ask the person to name it in a message."
}

// decideRecordRead is the pure decision: a folder of records is never read
// directly; a record is read when granted.
func decideRecordRead(target recordRead, granted map[string]bool) (bool, string) {
	if target.Folder != "" {
		return true, readReason(target)
	}
	if granted[target.Record] {
		return false, ""
	}
	return true, readReason(target)
}

// grantedTo gathers what session may read in the repository the file
// belongs to: the session's grants and the open runs' plans, both kept in
// the main checkout. An unreadable grant fails closed: it grants nothing.
func grantedTo(d Deps, repo, session string) map[string]bool {
	main := runs.MainCheckout(d.Runs.Git, repo)
	granted := runs.OpenRunRecords(main)
	if !store.ValidID(session) {
		return granted
	}
	own, err := store.GrantedRecords(main, session)
	if err != nil {
		return granted
	}
	for record := range own {
		granted[record] = true
	}
	return granted
}
