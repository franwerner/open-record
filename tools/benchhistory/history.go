// Package benchhistory records a measurement run of tools/embedbench,
// tools/reviewbench, tools/sessionbench or tools/impactbench as JSON in a flow folder of a fixture's benchmarks/ directory, with a
// row in its README.md (evals/fixtures/README.md, section Benchmarks).
package benchhistory

// This file is the same in tools/embedbench and tools/reviewbench: it writes
// a run into a flow folder of a fixture's benchmarks/ (evals/fixtures/README.md, section
// Benchmarks). Change both copies together.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/franwerner/open-record/internal/search"
)

// now is the clock that dates a recorded run; tests replace it.
var now = time.Now

// Record is what -record keeps of one run, as JSON: the source of truth
// for the run's numbers. Write fills the date, the git identity and the
// queries' fingerprint; the tool fills the rest.
type Record struct {
	Date     string            `json:"date"`
	Tool     string            `json:"tool"`
	Flags    []string          `json:"flags"`
	Version  string            `json:"version"`
	Commit   string            `json:"commit"`
	Dirty    bool              `json:"dirty"`
	Queries  Queries           `json:"queries"`
	Rule     Rule              `json:"rule"`
	Models   map[string]string `json:"models"`
	CostUSD  *float64          `json:"cost_usd"`
	Summary  any               `json:"summary"`
	PerQuery any               `json:"per_query"`
}

// Queries is the query set a run used.
type Queries struct {
	Path        string `json:"path"`
	Fingerprint string `json:"fingerprint"`
	Count       int    `json:"count"`
}

// Rule is the serving rule the product's search applied.
type Rule struct {
	SemanticHits int     `json:"semantic_hits"`
	JevThreshold float64 `json:"jev_threshold"`
	Literal      string  `json:"literal,omitempty"`
}

func (r Rule) String() string {
	text := fmt.Sprintf("%d hits, Jev > %g", r.SemanticHits, r.JevThreshold)
	if r.Literal != "" {
		text += "; literal: " + r.Literal
	}
	return text
}

// ReportedCost is the run's cost for the record: nil when no response
// reported one.
func ReportedCost(total float64) *float64 {
	if total <= 0 {
		return nil
	}
	return &total
}

// readmeHeader opens a benchmarks README that does not exist yet.
const readmeHeader = `# Benchmarks

One row per recorded run, newest last. A run's numbers compare only with runs that share its query set
fingerprint and its serving rule; the record of each run says both. Raw dumps are never kept here.

| Date | Tool | Version | Queries | Rule | Headline | Report |
| --- | --- | --- | --- | --- | --- | --- |
`

// Write writes the run to dir/<date>-<tool>.json, adding -2, -3… when
// that name is taken, and appends its row, with headline, to dir/README.md,
// creating the README with its header when it is missing. It returns the
// record's path.
func Write(dir string, r Record, headline string) (string, error) {
	fingerprint, err := Fingerprint(r.Queries.Path)
	if err != nil {
		return "", fmt.Errorf("fingerprinting %s: %w", r.Queries.Path, err)
	}
	r.Queries.Path = filepath.ToSlash(r.Queries.Path)
	r.Queries.Fingerprint = fingerprint
	stamp := now()
	r.Date = stamp.Format(time.RFC3339)
	r.Version, r.Commit, r.Dirty = GitIdentity()
	raw, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // G301: a folder of results, readable like any the user makes
		return "", err
	}
	date := stamp.Format("2006-01-02")
	recordPath, err := createRecord(dir, date+"-"+r.Tool, append(raw, '\n'))
	if err != nil {
		return "", err
	}
	tool := strings.Join(append([]string{r.Tool}, r.Flags...), " ")
	row := fmt.Sprintf("| %s | %s | %s | %s | %s | %s | [report](%s) |\n",
		date, tool, r.Version, fingerprint, r.Rule, headline, filepath.Base(recordPath))
	return recordPath, appendRow(filepath.Join(dir, "README.md"), row)
}

// createRecord writes content to dir/<base>.json, or to the first free
// <base>-N.json, never over an existing file.
func createRecord(dir, base string, content []byte) (string, error) {
	for n := 1; ; n++ {
		name := base + ".json"
		if n > 1 {
			name = fmt.Sprintf("%s-%d.json", base, n)
		}
		target := filepath.Join(dir, name)
		file, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644) //nolint:gosec // G302: a record, readable like any file the user writes
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if _, err := file.Write(content); err != nil {
			file.Close() //nolint:errcheck,gosec // already failing; the write error is the one reported
			return "", err
		}
		return target, file.Close()
	}
}

// appendRow adds row at the end of the README, which ends in its table,
// starting it with readmeHeader when it does not exist.
func appendRow(readme, row string) error {
	existing, err := os.ReadFile(readme) //nolint:gosec // G304: the README of the folder the user named
	switch {
	case errors.Is(err, fs.ErrNotExist):
		existing = []byte(readmeHeader)
	case err != nil:
		return err
	case len(existing) > 0 && existing[len(existing)-1] != '\n':
		existing = append(existing, '\n')
	}
	return os.WriteFile(readme, append(existing, row...), 0o644) //nolint:gosec // G306: a README, readable like any file the user writes
}

// Fingerprint is the first 12 hex characters of a sha256 over the
// query set: for a file, its bytes; for a directory, every file's path
// relative to it followed by its bytes, in sorted
// relative-path order, which is the order the fingerprints
// recorded before -record were taken in.
func Fingerprint(queries string) (string, error) {
	info, err := os.Stat(queries)
	if err != nil {
		return "", err
	}
	hash := sha256.New()
	if !info.IsDir() {
		raw, err := os.ReadFile(queries) //nolint:gosec // G304: the queries the user named
		if err != nil {
			return "", err
		}
		hash.Write(raw)
		return hex.EncodeToString(hash.Sum(nil))[:12], nil
	}
	var files []string
	err = filepath.WalkDir(queries, func(p string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, err := filepath.Rel(queries, p)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(relative))
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(files)
	for _, relative := range files {
		raw, err := os.ReadFile(filepath.Join(queries, filepath.FromSlash(relative))) //nolint:gosec // G304: a file under the queries the user named
		if err != nil {
			return "", err
		}
		hash.Write([]byte(relative))
		hash.Write(raw)
	}
	return hex.EncodeToString(hash.Sum(nil))[:12], nil
}

// ServingRule is the rule the product's search applies, from its own
// constants, with the literal terms when the tool chooses them.
func ServingRule(literal string) Rule {
	return Rule{SemanticHits: search.SemanticHits, JevThreshold: search.ServingThreshold, Literal: literal}
}

// GitIdentity is `git describe --tags --dirty` (or the short commit when
// there is no tag), the full HEAD, and whether describe found tracked
// changes; "unknown" outside a git checkout.
func GitIdentity() (version, commit string, dirty bool) {
	head, err := exec.Command("git", "rev-parse", "HEAD").Output()
	if err != nil {
		return "unknown", "unknown", false
	}
	commit = strings.TrimSpace(string(head))
	described, err := exec.Command("git", "describe", "--tags", "--always", "--dirty").Output()
	if err != nil {
		return commit, commit, false
	}
	version = strings.TrimSpace(string(described))
	return version, commit, strings.HasSuffix(version, "-dirty")
}

// Read loads a recorded run, and its top-level fields as raw JSON so a caller
// can check which keys are present.
func Read(path string) (Record, map[string]json.RawMessage, error) {
	raw, err := os.ReadFile(path) //nolint:gosec // G304: a record the caller names
	if err != nil {
		return Record{}, nil, err
	}
	var record Record
	if err := json.Unmarshal(raw, &record); err != nil {
		return Record{}, nil, fmt.Errorf("%s: %w", path, err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return Record{}, nil, err
	}
	return record, fields, nil
}
