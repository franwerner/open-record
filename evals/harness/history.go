package harness

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// The history of a case's runs: evals/history/<role>/<name>/, one JSON file per recorded run (the source of
// truth for its numbers) and a README.md with one row per run. Two runs compare cleanly when they share the
// fingerprint.

// RunSummary is a summary as the history keeps it.
type RunSummary struct {
	Headline string                `json:"headline"`
	Table    string                `json:"table"`
	Rows     []Row                 `json:"rows"`
	Errors   int                   `json:"errors"`
	Stats    *OMap[*OMap[float64]] `json:"stats,omitempty"`
}

// RunRecord is one recorded run.
type RunRecord struct {
	Date        string `json:"date"`
	Benchmark   string `json:"benchmark"`
	Version     string `json:"version"`
	Commit      string `json:"commit"`
	Dirty       bool   `json:"dirty"`
	Fingerprint string `json:"fingerprint"`
	// Promptfoo's version, on runs before the evals harness ran trials itself; Harness, on later ones.
	Promptfoo string     `json:"promptfoo,omitempty"`
	Harness   string     `json:"harness,omitempty"`
	Repeat    int        `json:"repeat"`
	Providers []string   `json:"providers"`
	Raw       string     `json:"raw"`
	Summary   RunSummary `json:"summary"`
	PerTest   []any      `json:"per_test"`
}

// Fingerprint is the first 12 hex characters of a sha256 over every file under the given paths (a file or
// a directory each) but history folders and tests: each path, then its bytes, in path order. A case's
// fingerprint covers what decides its numbers: its own file, its flow, the grader and the fixture records.
func Fingerprint(paths []string, root string) (string, error) {
	var files []string
	for _, p := range paths {
		if !Exists(p) {
			continue
		}
		if !isDir(p) {
			files = append(files, p)
			continue
		}
		err := filepath.WalkDir(p, func(f string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !isDir(f) {
				files = append(files, f)
			}
			return nil
		})
		if err != nil {
			return "", err
		}
	}
	var kept []string
	for _, f := range files {
		rel, err := filepath.Rel(root, f)
		if err != nil {
			return "", err
		}
		if contains(strings.Split(rel, string(filepath.Separator)), "history") || isTest(rel) {
			continue
		}
		kept = append(kept, rel)
	}
	sort.Strings(kept)
	h := sha256.New()
	for _, f := range kept {
		b, err := ReadFile(filepath.Join(root, f))
		if err != nil {
			return "", err
		}
		h.Write([]byte(f + "\n"))
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil))[:12], nil
}

func isTest(f string) bool {
	return strings.HasSuffix(f, "_test.go") || strings.HasSuffix(f, ".test.ts")
}

// GitIdentity is `git describe --tags --always --dirty`, the full HEAD, and whether tracked files changed.
func GitIdentity(repo string) (version, commit string, dirty bool) {
	git := func(args ...string) (string, error) {
		out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).Output() //nolint:gosec // G204: git, with the repository the harness found
		return strings.TrimSpace(string(out)), err
	}
	version, err := git("describe", "--tags", "--always", "--dirty")
	if err != nil {
		return "unknown", "unknown", false
	}
	commit, err = git("rev-parse", "HEAD")
	if err != nil {
		return "unknown", "unknown", false
	}
	return version, commit, strings.HasSuffix(version, "-dirty")
}

const historyReadme = `# History

One row per recorded run of this case; the JSON file is the source of truth for its numbers. Runs
compare cleanly only when they share the fingerprint (evals/README.md#history).

| Run | Date | Version | Repeat | Fingerprint | Headline |
| --- | --- | --- | --- | --- | --- |
`

// Record writes the run to dir/<date>.json, or the first free <date>-N.json, and appends its row to
// dir/README.md. It returns the file's path.
func Record(dir string, r RunRecord) (string, error) {
	day := r.Date[:min(10, len(r.Date))]
	name := day + ".json"
	for n := 2; Exists(filepath.Join(dir, name)); n++ {
		name = fmt.Sprintf("%s-%d.json", day, n)
	}
	body, err := MarshalIndent(r)
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, name)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644) //nolint:gosec // G302,G304: a run of the history, readable like any file of the repository
	if err != nil {
		return "", err
	}
	if _, err := f.Write(append(body, '\n')); err != nil {
		f.Close() //nolint:errcheck,gosec // already failing; the write error is the one reported
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	readme := filepath.Join(dir, "README.md")
	existing, err := ReadFile(readme)
	if err != nil {
		existing = []byte(historyReadme)
	}
	row := fmt.Sprintf("| [%s](%s) | %s | %s | %d | %s | %s |\n", name, name, r.Date, r.Version, r.Repeat, r.Fingerprint, r.Summary.Headline)
	if err := os.WriteFile(readme, append(existing, row...), 0o644); err != nil { //nolint:gosec // G306: the history's README, readable like any file of the repository
		return "", err
	}
	return path, nil
}

// Runs lists the recorded runs of dir, oldest first.
func Runs(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	type run struct{ path, date string }
	var out []run
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		p := filepath.Join(dir, e.Name())
		r, err := ReadRun(p)
		if err != nil {
			return nil, err
		}
		out = append(out, run{p, r.Date})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].date != out[j].date {
			return out[i].date < out[j].date
		}
		return out[i].path < out[j].path
	})
	paths := make([]string, len(out))
	for i, r := range out {
		paths[i] = r.path
	}
	return paths, nil
}

// ReadRun reads a recorded run.
func ReadRun(path string) (RunRecord, error) {
	var r RunRecord
	b, err := ReadFile(path)
	if err != nil {
		return r, err
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return r, fmt.Errorf("%s: %w", path, err)
	}
	return r, nil
}

// Compare renders two runs side by side, cell by cell, as "before → after" where they differ. Rows with
// the same cells share a table; rows with other cells (a variant's totals, a check's counts) get their own,
// so no row shows a column it does not have.
func Compare(before, after RunRecord) string {
	out := []string{fmt.Sprintf("Comparing %s (%s) → %s (%s)", before.Date, before.Version, after.Date, after.Version)}
	if before.Fingerprint != after.Fingerprint {
		out = append(out, fmt.Sprintf("warning: the fingerprints differ (%s → %s): the case file, its truth, its flow, the grader or the fixture changed", before.Fingerprint, after.Fingerprint))
	}
	var kinds []string
	byKind := map[string][]Row{}
	for _, row := range after.Summary.Rows {
		kind := strings.Join(row.Cells.Keys(), "\x00")
		if _, seen := byKind[kind]; !seen {
			kinds = append(kinds, kind)
		}
		byKind[kind] = append(byKind[kind], row)
	}
	for _, kind := range kinds {
		rows := byKind[kind]
		names := rows[0].Cells.Keys()
		out = append(out, "", "| | "+strings.Join(names, " | ")+" |", "| --- |"+strings.Repeat(" --- |", len(names)))
		for _, row := range rows {
			out = append(out, "| "+row.Label+" | "+strings.Join(compareCells(before, row, names), " | ")+" |")
		}
	}
	out = append(out, "", fmt.Sprintf("errors: %d → %d", before.Summary.Errors, after.Summary.Errors))
	return strings.Join(out, "\n") + "\n"
}

// compareCells is one row of after, cell by cell against the row of before with the same label.
func compareCells(before RunRecord, row Row, names []string) []string {
	var old *Row
	for i := range before.Summary.Rows {
		if before.Summary.Rows[i].Label == row.Label {
			old = &before.Summary.Rows[i]
			break
		}
	}
	cells := make([]string, len(names))
	for i, n := range names {
		b, _ := row.Cells.Get(n)
		var a Cell
		var had bool
		if old != nil {
			a, had = old.Cells.Get(n)
		}
		switch {
		case !had:
			cells[i] = b.String() + " (new)"
		case a.Got == b.Got && sameOf(a.Of, b.Of):
			cells[i] = b.String()
		default:
			cells[i] = a.String() + " → " + b.String()
		}
	}
	return cells
}

func sameOf(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}
