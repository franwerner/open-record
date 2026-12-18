package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// BenchmarkRun is one run of a tool of evals/tools/, as the Benchmarks screen lists it. Every field but
// Fixture, Flow, Headline and Report comes from the run's JSON (evals/tools/benchhistory, Record); the
// headline is the run's row in its folder's README.md, the only place a run keeps it.
type BenchmarkRun struct {
	Fixture  string `json:"fixture"` // the fixture folder: evals/fixtures/<fixture>/
	Flow     string `json:"flow"`    // the folder under benchmarks/: search, impact
	Date     string `json:"date"`    // the record's date, RFC 3339 as written
	Tool     string `json:"tool"`    // the command as recorded: the tool and its flags
	Base     string `json:"base"`    // the tool alone
	Version  string `json:"version"`
	Queries  string `json:"queries"`  // the query set's fingerprint
	Rule     string `json:"rule"`     // the serving rule, as benchhistory writes it in a README row
	Headline string `json:"headline"` // "" when the README has no row for the run
	Report   string `json:"report"`   // the run's JSON, relative to evals/fixtures/
}

// benchRecord is what the screen reads of a benchhistory.Record.
type benchRecord struct {
	Date    string   `json:"date"`
	Tool    string   `json:"tool"`
	Flags   []string `json:"flags"`
	Version string   `json:"version"`
	Queries struct {
		Fingerprint string `json:"fingerprint"`
	} `json:"queries"`
	Rule struct {
		SemanticHits int     `json:"semantic_hits"`
		JevThreshold float64 `json:"jev_threshold"`
		Literal      string  `json:"literal"`
	} `json:"rule"`
}

// benchmarks answers the Benchmarks screen: the runs of the tools of evals/tools/, kept under
// evals/fixtures/<fixture>/benchmarks/, newest first. It only reads.
func (s Server) benchmarks(w http.ResponseWriter, _ *http.Request) {
	runs, err := BenchmarkRuns(filepath.Join(s.Evals, "fixtures"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]any{"runs": runs})
}

// BenchmarkRuns lists every <fixture>/benchmarks/<flow>/*.json under fixtures, newest first.
func BenchmarkRuns(fixtures string) ([]BenchmarkRun, error) {
	files, err := filepath.Glob(filepath.Join(fixtures, "*", "benchmarks", "*", "*.json"))
	if err != nil {
		return nil, err
	}
	headlines := map[string]map[string]string{} // flow folder → report file name → headline
	runs := make([]BenchmarkRun, 0, len(files))
	stamps := map[string]time.Time{}
	for _, file := range files {
		raw, err := os.ReadFile(file) //nolint:gosec // G304: a file under evals/fixtures, found by the glob above
		if err != nil {
			return nil, err
		}
		var rec benchRecord
		if err := json.Unmarshal(raw, &rec); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		dir := filepath.Dir(file)
		if _, ok := headlines[dir]; !ok {
			if headlines[dir], err = readmeHeadlines(filepath.Join(dir, "README.md")); err != nil {
				return nil, err
			}
		}
		rel, err := filepath.Rel(fixtures, file)
		if err != nil {
			return nil, err
		}
		rel = filepath.ToSlash(rel)
		parts := strings.Split(rel, "/") // <fixture>/benchmarks/<flow>/<file>
		rule := fmt.Sprintf("%d hits, Jev > %g", rec.Rule.SemanticHits, rec.Rule.JevThreshold)
		if rec.Rule.Literal != "" {
			rule += "; literal: " + rec.Rule.Literal
		}
		runs = append(runs, BenchmarkRun{
			Fixture: parts[0], Flow: parts[2], Date: rec.Date,
			Tool: strings.Join(append([]string{rec.Tool}, rec.Flags...), " "), Base: rec.Tool,
			Version: rec.Version, Queries: rec.Queries.Fingerprint, Rule: rule,
			Headline: headlines[dir][filepath.Base(file)], Report: rel,
		})
		stamps[rel], _ = time.Parse(time.RFC3339, rec.Date) //nolint:errcheck // an unparsable date sorts last
	}
	sort.SliceStable(runs, func(i, j int) bool {
		a, b := stamps[runs[i].Report], stamps[runs[j].Report]
		if !a.Equal(b) {
			return a.After(b)
		}
		return runs[i].Report < runs[j].Report
	})
	return runs, nil
}

var reportLink = regexp.MustCompile(`\]\(([^)]+)\)`)

// readmeHeadlines reads a benchmarks README's table: for each row, its Report link's file name and its
// Headline. A missing README has none.
func readmeHeadlines(path string) (map[string]string, error) {
	raw, err := os.ReadFile(path) //nolint:gosec // G304: the README next to a run file
	if os.IsNotExist(err) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	headline, report := -1, -1
	for line := range strings.SplitSeq(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") {
			continue
		}
		cells := strings.Split(strings.Trim(line, "|"), "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		if headline < 0 || report < 0 {
			for i, c := range cells {
				switch c {
				case "Headline":
					headline = i
				case "Report":
					report = i
				}
			}
			continue
		}
		if headline >= len(cells) || report >= len(cells) {
			continue
		}
		if m := reportLink.FindStringSubmatch(cells[report]); m != nil {
			out[filepath.Base(m[1])] = cells[headline]
		}
	}
	return out, nil
}
