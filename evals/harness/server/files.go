package server

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/franwerner/open-record/evals/harness/lint"
)

// The files the UI edits: case files and simulated people's files, by their path under evals/. Nothing is
// saved that eval lint refuses, and nothing is ever committed: the person reviews and commits.

var (
	caseFile   = regexp.MustCompile(`^cases/[a-z0-9-]+/[a-z0-9-]+\.yaml$`)
	personFile = regexp.MustCompile(`^fixtures/[a-z0-9-]+/people/[a-z0-9-]+\.md$`)
)

// editable is whether path, relative to evals/, is a file the UI may read and write.
func editable(path string) bool { return caseFile.MatchString(path) || personFile.MatchString(path) }

// Problem is one problem eval lint found, on its line.
type Problem struct {
	Line    int    `json:"line"`
	Message string `json:"message"`
}

// EvalsFile is an editable file: its path under evals/, its text, and the hash a save names to say which
// version it changes.
type EvalsFile struct {
	Path    string `json:"path"`
	Content string `json:"content,omitempty"`
	Hash    string `json:"hash"`
}

func hashOf(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// abs is path under evals/.
func (s Server) abs(path string) string { return filepath.Join(s.Evals, filepath.FromSlash(path)) }

// Lint checks text as if it were the file at path (relative to evals/), without writing it there: it is
// written to a scratch folder of the same shape and checked with eval lint.
func (s Server) Lint(path, text string) ([]Problem, error) {
	if !editable(path) {
		return nil, fmt.Errorf("not a case file or a person's file: %s", path)
	}
	dir, err := os.MkdirTemp("", "eval-ui-lint-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir) //nolint:errcheck // a scratch folder
	// The folder keeps the case's role (cases/<role>/<name>.yaml) or the person's fixture path; os.Root keeps
	// every write inside the scratch folder.
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close() //nolint:errcheck // nothing written through it is pending
	if err := root.MkdirAll(filepath.Dir(filepath.FromSlash(path)), 0o700); err != nil {
		return nil, err
	}
	if err := root.WriteFile(filepath.FromSlash(path), []byte(text), 0o600); err != nil {
		return nil, err
	}
	scratch := filepath.Join(dir, filepath.FromSlash(path))
	var found []lint.Problem
	if strings.HasSuffix(path, ".md") {
		found = lint.Person(scratch)
	} else {
		found = lint.File(scratch, s.Cases)
	}
	out := []Problem{}
	for _, p := range found {
		out = append(out, Problem{Line: p.Line, Message: p.Message})
	}
	return out, nil
}

func (s Server) listFiles(w http.ResponseWriter, _ *http.Request) {
	out := []EvalsFile{}
	_ = filepath.WalkDir(s.Evals, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil //nolint:nilerr // an unreadable entry is not an editable file; the walk goes on
		}
		if d.IsDir() && (d.Name() == ".data" || d.Name() == ".runs" || d.Name() == "node_modules" || d.Name() == "ui") {
			return filepath.SkipDir
		}
		rel, _ := filepath.Rel(s.Evals, p)
		rel = filepath.ToSlash(rel)
		if !d.IsDir() && editable(rel) {
			out = append(out, EvalsFile{Path: rel})
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	writeJSON(w, map[string]any{"files": out})
}

// pathParam is the query's path, when it names an editable file.
func pathParam(w http.ResponseWriter, r *http.Request) (string, bool) {
	p := r.URL.Query().Get("path")
	if !editable(p) {
		writeError(w, http.StatusBadRequest, "not a case file (cases/<role>/<name>.yaml) or a person's file (fixtures/<fixture>/people/<name>.md): "+p)
		return "", false
	}
	return p, true
}

func (s Server) readFile(w http.ResponseWriter, r *http.Request) {
	p, ok := pathParam(w, r)
	if !ok {
		return
	}
	b, err := os.ReadFile(s.abs(p))
	if err != nil {
		writeError(w, http.StatusNotFound, "no file "+p)
		return
	}
	writeJSON(w, EvalsFile{Path: p, Content: string(b), Hash: hashOf(b)})
}

// edit is a request to check or write a file: its path, its new text, and the hash of the version it changes
// (empty for a new file).
type edit struct {
	Path    string `json:"path"`
	Content string `json:"content"`
	Base    string `json:"base"`
	From    string `json:"from"`
}

func decodeEdit(w http.ResponseWriter, r *http.Request) (edit, bool) {
	var e edit
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&e); err != nil {
		writeError(w, http.StatusBadRequest, "the body must be JSON: "+err.Error())
		return e, false
	}
	if !editable(e.Path) {
		writeError(w, http.StatusBadRequest, "not a case file or a person's file: "+e.Path)
		return e, false
	}
	return e, true
}

func (s Server) lintFile(w http.ResponseWriter, r *http.Request) {
	e, ok := decodeEdit(w, r)
	if !ok {
		return
	}
	problems, err := s.Lint(e.Path, e.Content)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]any{"problems": problems})
}

// saveFile writes a file eval lint accepts, when it is still the version the UI read (base), or new.
func (s Server) saveFile(w http.ResponseWriter, r *http.Request) {
	e, ok := decodeEdit(w, r)
	if !ok {
		return
	}
	s.write(w, e.Path, e.Content, e.Base)
}

func (s Server) write(w http.ResponseWriter, path, text, base string) {
	target := s.abs(path)
	current, err := os.ReadFile(target)
	switch {
	case err != nil && !errors.Is(err, fs.ErrNotExist):
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	case err == nil && hashOf(current) != base:
		writeError(w, http.StatusConflict, path+" changed since it was read: read it again")
		return
	case err != nil && base != "":
		writeError(w, http.StatusConflict, path+" no longer exists")
		return
	}
	problems, err := s.Lint(path, text)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if len(problems) > 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "eval lint refuses it: nothing was saved", "problems": problems}) //nolint:errchkjson // as writeJSON
		return
	}
	if err := writeAtomically(target, []byte(text)); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, EvalsFile{Path: path, Hash: hashOf([]byte(text))})
}

// writeAtomically writes a file through a temporary file in its folder, so a reader never sees half of it.
func writeAtomically(target string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil { //nolint:gosec // G301: a folder of the repository
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(target), ".eval-ui-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) //nolint:errcheck // gone once renamed
	if _, err := tmp.Write(b); err != nil {
		tmp.Close() //nolint:errcheck,gosec // already failing
		return err
	}
	if err := tmp.Chmod(0o644); err != nil { //nolint:gosec // G302: a file of the repository, readable like the others
		tmp.Close() //nolint:errcheck,gosec // already failing
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), target)
}

// copyCase writes a new case file from an existing one (from), renaming it in its description's opening
// "<name>:". The new file must not exist.
func (s Server) copyCase(w http.ResponseWriter, r *http.Request) {
	e, ok := decodeEdit(w, r)
	if !ok {
		return
	}
	if !caseFile.MatchString(e.Path) || !caseFile.MatchString(e.From) {
		writeError(w, http.StatusBadRequest, "a case is copied from a case file to a case file")
		return
	}
	b, err := os.ReadFile(s.abs(e.From))
	if err != nil {
		writeError(w, http.StatusNotFound, "no file "+e.From)
		return
	}
	if _, err := os.Stat(s.abs(e.Path)); err == nil {
		writeError(w, http.StatusConflict, e.Path+" exists already")
		return
	}
	from, to := strings.TrimSuffix(filepath.Base(e.From), ".yaml"), strings.TrimSuffix(filepath.Base(e.Path), ".yaml")
	opening := regexp.MustCompile(`(?m)^(description:\s*["']?)` + regexp.QuoteMeta(from) + `:`)
	text := opening.ReplaceAllString(string(b), "${1}"+to+":")
	s.write(w, e.Path, text, "")
}

// Changed is one file of evals/ that differs from the last commit, as git status reports it.
type Changed struct {
	Path   string `json:"path"`
	Status string `json:"status"`
}

// git runs a read-only git command in the repository: status and diff only, never one that writes.
func (s Server) git(args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", s.Repo}, args...)...) //nolint:gosec // G204: git status and diff, with paths checked first
	out, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 && len(args) > 0 && args[0] == "diff" {
		return out, nil // git diff --no-index exits 1 when the files differ
	}
	return out, err
}

// changedFiles lists the files of evals/ that differ from the last commit, untracked ones included.
func (s Server) changedFiles() ([]Changed, error) {
	out, err := s.git("status", "--porcelain=v1", "--untracked-files=all", "--", "evals/")
	if err != nil {
		return nil, fmt.Errorf("git status: %w", err)
	}
	list := []Changed{}
	for _, line := range strings.Split(strings.TrimRight(string(out), "\n"), "\n") {
		if len(line) < 4 {
			continue
		}
		path := line[3:]
		if i := strings.Index(path, " -> "); i >= 0 {
			path = path[i+4:]
		}
		list = append(list, Changed{Path: strings.Trim(path, `"`), Status: strings.TrimSpace(line[:2])})
	}
	return list, nil
}

func (s Server) gitStatus(w http.ResponseWriter, _ *http.Request) {
	list, err := s.changedFiles()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]any{"changed": list})
}

// gitDiff is the diff of one changed file of evals/ (a path git status lists), against the last commit.
func (s Server) gitDiff(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Query().Get("path")
	list, err := s.changedFiles()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	for _, c := range list {
		if c.Path != p {
			continue
		}
		var out []byte
		if c.Status == "??" {
			out, err = s.git("diff", "--no-index", "--", "/dev/null", p)
		} else {
			out, err = s.git("diff", "HEAD", "--", p)
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, map[string]any{"path": p, "status": c.Status, "diff": string(out)})
		return
	}
	writeError(w, http.StatusNotFound, p+" has no change under evals/")
}
