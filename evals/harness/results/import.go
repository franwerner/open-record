package results

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/franwerner/open-record/evals/harness"
)

// Imported counts what Import added.
type Imported struct {
	Recorded int `json:"recorded"`
	Kept     int `json:"kept"`
}

// Import adds to the database what is not in it yet: every recorded run of a history folder laid out as
// history/<role>/<case>/<date>.json (the history evals/history/ kept before the database), with its raw
// results when its raw file still exists, then every raw results file under runs (evals/.runs/<role>/<case>/
// <time>/trials.json) that no stored run names, as a run kept only. repo is the root raw paths are relative
// to. Importing twice adds nothing the second time.
func (d *DB) Import(history, runs, repo string) (Imported, error) {
	var n Imported
	records, err := historyFiles(history)
	if err != nil {
		return n, err
	}
	for _, f := range records {
		rec, err := harness.ReadRun(f)
		if err != nil {
			return n, err
		}
		seen, err := d.has(`recorded = 1 AND benchmark = ? AND date = ? AND fingerprint = ? AND headline = ?`,
			rec.Benchmark, rec.Date, rec.Fingerprint, rec.Summary.Headline)
		if err != nil {
			return n, err
		}
		if seen {
			continue
		}
		raw := readIfExists(filepath.Join(repo, filepath.FromSlash(rec.Raw)))
		if _, err := d.Add(rec.Benchmark, rec.Date, &rec, rec.Raw, raw); err != nil {
			return n, fmt.Errorf("%s: %w", f, err)
		}
		n.Recorded++
	}
	raws, err := rawFiles(runs)
	if err != nil {
		return n, err
	}
	for _, f := range raws {
		rel, err := filepath.Rel(repo, f)
		if err != nil {
			return n, err
		}
		rel = filepath.ToSlash(rel)
		seen, err := d.has(`raw_path = ?`, rel)
		if err != nil {
			return n, err
		}
		if seen {
			continue
		}
		raw, err := harness.ReadFile(f)
		if err != nil {
			return n, err
		}
		var head struct {
			Started string `json:"started"`
		}
		if err := json.Unmarshal(raw, &head); err != nil || head.Started == "" {
			continue // not raw results of the harness
		}
		parts := strings.Split(rel, "/")
		// evals/.runs/<role>/<case>/<time>/trials.json
		benchmark := parts[len(parts)-4] + "/" + parts[len(parts)-3]
		if _, err := d.Add(benchmark, head.Started, nil, rel, raw); err != nil {
			return n, fmt.Errorf("%s: %w", f, err)
		}
		n.Kept++
	}
	return n, nil
}

// historyFiles lists history/<role>/<case>/*.json.
func historyFiles(history string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(history, "*", "*", "*.json"))
	sort.Strings(files)
	return files, err
}

// rawFiles lists runs/<role>/<case>/<time>/trials.json.
func rawFiles(runs string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(runs, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return filepath.SkipAll
			}
			return err
		}
		if !e.IsDir() && e.Name() == "trials.json" {
			if rel, _ := filepath.Rel(runs, p); len(strings.Split(filepath.ToSlash(rel), "/")) == 4 {
				out = append(out, p)
			}
		}
		return nil
	})
	sort.Strings(out)
	return out, err
}

func readIfExists(path string) []byte {
	b, err := harness.ReadFile(path)
	if err != nil {
		return nil
	}
	return b
}
