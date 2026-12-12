// Command impactbench measures how well what governs a code change is found
// from the files it touches: `openrecord impact --files` ranked against the
// task, and the `search` over the whole store beside it (task 28).
//
// For every labelled task of a fixture (fixtures/README.md#tasks) it runs,
// over a copy of the store and with the embeddings and Jev clients metered,
// the product's own governance.ImpactFilesRanked and search.Run, with the task
// text as both --context and the one --question and literal terms derived from it; and
// grades what each served against the task's labels, splitting the records
// that govern it into those impact's scope holds (inside) and the rest
// (outside), which only the search can reach.
//
// It is a development tool: it needs the network and OPENROUTER_API_KEY, so it
// is not part of scripts/check.sh. -dry counts what a run would send, offline.
//
//	scripts/fixture.py build shop --into /tmp/shop
//	go run ./tools/impactbench -store /tmp/shop/.openrecord -tasks fixtures/shop/tasks -dry
//	go run ./tools/impactbench -store /tmp/shop/.openrecord -tasks fixtures/shop/tasks -limit 4 -out report.md
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/franwerner/open-record/tools/benchhistory"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/governance"
	"github.com/franwerner/open-record/internal/infra/embeddings"
	"github.com/franwerner/open-record/internal/infra/git"
	"github.com/franwerner/open-record/internal/infra/jev"
	"github.com/franwerner/open-record/internal/search"
	"github.com/franwerner/open-record/internal/store"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "impactbench:", err)
		os.Exit(1)
	}
}

// options are the parsed flags.
type options struct {
	store, tasks, cache, out, raw, record string
	limit                                 int
	dry                                   bool
}

func parseOptions(args []string) (options, error) {
	flags := flag.NewFlagSet("impactbench", flag.ContinueOnError)
	var o options
	flags.StringVar(&o.store, "store", "", "the .openrecord/ of a fixture project built with scripts/fixture.py (required)")
	flags.StringVar(&o.tasks, "tasks", filepath.Join("fixtures", "shop", "tasks"), "a fixture's tasks/ directory")
	flags.StringVar(&o.cache, "cache", filepath.Join(os.TempDir(), "impactbench-cache"), "where embedding vectors are cached")
	flags.StringVar(&o.out, "out", "", "also write the report to this file")
	flags.StringVar(&o.raw, "raw", "", "write every per-task number and path to this JSON file")
	flags.StringVar(&o.record, "record", "", "after a real run, write it to DIR/<date>-impactbench.json and add its row to DIR/README.md (e.g. fixtures/shop/benchmarks/impact)")
	flags.IntVar(&o.limit, "limit", 0, "only the first N tasks (by ID), for a cheap trial; 0 is all")
	flags.BoolVar(&o.dry, "dry", false, "print how many calls and roughly how many tokens a run would send, with no network")
	if err := flags.Parse(args); err != nil {
		return options{}, err
	}
	if o.store == "" {
		return options{}, errors.New("-store is required: build a fixture with `scripts/fixture.py build shop --into DIR` and pass DIR/.openrecord")
	}
	if o.dry && o.record != "" {
		return options{}, errors.New("-record keeps a real run, and -dry sends nothing: drop -dry to record a run, or -record to count")
	}
	return o, nil
}

func run(args []string, stdout io.Writer) error {
	o, err := parseOptions(args)
	if err != nil {
		return err
	}
	records, err := loadRecords(o.store)
	if err != nil {
		return fmt.Errorf("loading the store: %w", err)
	}
	tasks, err := loadTasks(o.tasks)
	if err != nil {
		return err
	}
	if o.limit > 0 && o.limit < len(tasks) {
		tasks = tasks[:o.limit]
	}
	p, err := newProject(o.store)
	if err != nil {
		return err
	}
	defer p.Close()

	if o.dry {
		b := &bench{project: p, deps: search.Deps{Embedder: flatEmbedder{}, Scorer: zeroScorer{}, Clock: systemClock{}}}
		results, err := b.measure(tasks)
		if err != nil {
			return err
		}
		return dryReport(stdout, records, tasks, results)
	}

	b, err := newBench(o, p)
	if err != nil {
		return err
	}
	results, err := b.measure(tasks)
	if err != nil {
		return err
	}
	totals := callTotalsOf(results)
	report := renderReport(len(records), results, totals)
	if _, err := io.WriteString(stdout, report); err != nil {
		return err
	}
	if o.raw != "" {
		if err := writeRaw(o.raw, results, totals); err != nil {
			return err
		}
	}
	if o.out != "" {
		if err := os.WriteFile(o.out, []byte(report), 0o644); err != nil { //nolint:gosec // G306: a report, readable like any file the user writes
			return err
		}
	}
	if o.record != "" {
		recorded, err := benchhistory.Write(o.record, benchhistory.Record{
			Tool: "impactbench", Flags: significantFlags(o),
			Queries: benchhistory.Queries{Path: o.tasks, Count: len(tasks)},
			Rule:    benchhistory.ServingRule("derived"),
			Models:  map[string]string{"embeddings": embeddings.Model, "jev": jev.Model},
			CostUSD: benchhistory.ReportedCost(runCost(totals)),
			Summary: summarizeRun(results), PerQuery: perTask(results),
		}, headline(results))
		if err != nil {
			return fmt.Errorf("-record: %w", err)
		}
		fmt.Fprintln(os.Stderr, "impactbench: recorded", recorded)
	}
	return nil
}

// significantFlags are the flags that change what a run measures.
func significantFlags(o options) []string {
	flags := []string{}
	if o.limit > 0 {
		flags = append(flags, "-limit", strconv.Itoa(o.limit))
	}
	return flags
}

// bench holds the ports both calls run with and, in a real run, the meters
// and timers around the product's clients; a dry run has neither.
type bench struct {
	project    *project
	deps       search.Deps
	embedMeter *meter
	jevMeter   *meter
	embedder   *timedEmbedder
	scorer     *timedScorer
}

func newBench(o options, p *project) (*bench, error) {
	embedClient, err := embeddings.FromEnv(os.Getenv, o.cache)
	if err != nil {
		return nil, err
	}
	jevClient, err := jev.FromEnv(os.Getenv)
	if err != nil {
		return nil, err
	}
	b := &bench{project: p, embedMeter: &meter{}, jevMeter: &meter{}}
	embedClient.HTTP = &http.Client{Transport: b.embedMeter, Timeout: 2 * time.Minute}
	jevClient.HTTP = &http.Client{Transport: b.jevMeter, Timeout: 90 * time.Second}
	b.embedder = &timedEmbedder{client: embedClient}
	b.scorer = &timedScorer{client: jevClient}
	b.deps = search.Deps{Embedder: b.embedder, Scorer: b.scorer, Clock: systemClock{}}
	return b, nil
}

// stepCost is one call's embeddings and Jev requests — with how many texts
// went over the network (the rest came from the cache) and what the responses
// reported — their wall time, and the whole call's.
type stepCost struct {
	EmbedMS       float64 `json:"embed_ms"`
	EmbedRequests int     `json:"embed_requests"`
	EmbedTexts    int     `json:"embed_texts"`
	Embed         usage   `json:"embed_usage"`
	JevMS         float64 `json:"jev_ms"`
	JevRequests   int     `json:"jev_requests"`
	Jev           usage   `json:"jev_usage"`
	TotalMS       float64 `json:"total_ms"`
}

// step runs one call, metering it in a real run. Calls run one at a time,
// so the time and requests between two reads belong to one call.
func (b *bench) step(call func() error) (stepCost, error) {
	var embedBefore, jevBefore meterTotals
	if b.embedMeter != nil {
		embedBefore, jevBefore = b.embedMeter.snapshot(), b.jevMeter.snapshot()
		b.embedder.elapsed, b.scorer.elapsed = 0, 0
	}
	start := time.Now()
	if err := call(); err != nil {
		return stepCost{}, err
	}
	cost := stepCost{TotalMS: milliseconds(time.Since(start))}
	if b.embedMeter != nil {
		embed, jevDelta := b.embedMeter.snapshot().minus(embedBefore), b.jevMeter.snapshot().minus(jevBefore)
		cost.EmbedMS, cost.EmbedRequests, cost.EmbedTexts, cost.Embed = milliseconds(b.embedder.elapsed), embed.Requests, embed.Texts, embed.Usage
		cost.JevMS, cost.JevRequests, cost.Jev = milliseconds(b.scorer.elapsed), jevDelta.Requests, jevDelta.Usage
	}
	return cost, nil
}

// taskResult is everything measured for one task; -raw writes it whole.
type taskResult struct {
	task
	Component    string   `json:"component"`
	Scope        []string `json:"scope"`
	ImpactServed []string `json:"impact_served"`
	ImpactID     string   `json:"impact_id"`
	SearchServed []string `json:"search_served"`
	SearchID     string   `json:"search_id"`
	Grade        grade    `json:"grade"`
	Impact       stepCost `json:"impact"`
	Search       stepCost `json:"search"`
}

// rankedImpact is the part of a ranked impact's output the bench reads.
type rankedImpact struct {
	Files  map[string][]string `json:"files"`
	Served []struct {
		Path string `json:"path"`
	} `json:"served"`
	Discarded []string `json:"discarded"`
	ID        string   `json:"id"`
}

// measure runs every task's ranked impact and then its search, one call at
// a time, so each call's timing is its own.
func (b *bench) measure(tasks []task) ([]taskResult, error) {
	results := make([]taskResult, 0, len(tasks))
	for _, t := range tasks {
		result, err := b.measureTask(t)
		if err != nil {
			return nil, fmt.Errorf("task %s: %w", t.ID, err)
		}
		results = append(results, result)
	}
	return results, nil
}

func (b *bench) measureTask(t task) (taskResult, error) {
	result := taskResult{task: t}
	repo := b.project.dir

	var impact rankedImpact
	cost, err := b.step(func() error {
		output, rejected, err := governance.ImpactFilesRanked(git.Runner{}, b.deps, repo, t.Files, nil, governance.ImpactTask{
			Literal: t.Literal, Questions: []string{t.Task}, Context: t.Task, Main: repo,
		})
		if err != nil {
			return err
		}
		if rejected != nil {
			return fmt.Errorf("the store does not validate: %s", codes(rejected))
		}
		raw, err := json.Marshal(output)
		if err != nil {
			return err
		}
		return json.Unmarshal(raw, &impact)
	})
	if err != nil {
		return taskResult{}, fmt.Errorf("impact: %w", err)
	}
	result.Impact, result.ImpactID = cost, impact.ID
	result.Component = component(impact.Files, t.Files[0])
	for _, served := range impact.Served {
		result.ImpactServed = append(result.ImpactServed, served.Path)
	}
	result.Scope = append(append([]string{}, result.ImpactServed...), impact.Discarded...)
	sort.Strings(result.Scope)

	coordinates, err := search.Coordinates(nil)
	if err != nil {
		return taskResult{}, err
	}
	var global search.Output
	cost, err = b.step(func() error {
		global, err = search.Run(b.deps, search.Request{
			For: []string{}, Coordinates: coordinates,
			Literal: t.Literal, Questions: []string{t.Task}, Context: t.Task,
			Repo: repo, Main: repo,
		})
		return err
	})
	if err != nil {
		return taskResult{}, fmt.Errorf("search: %w", err)
	}
	result.Search, result.SearchID = cost, global.ID
	for _, served := range global.Records {
		result.SearchServed = append(result.SearchServed, served.Path)
	}

	result.Grade = gradeTask(t, result.Scope, result.ImpactServed, result.SearchServed)
	return result, nil
}

// component is the component that owns a task's first file, as impact
// reported it; several are joined with "+", and none is "none".
func component(owners map[string][]string, file string) string {
	ids := owners[store.NormalisePath(file)]
	if len(ids) == 0 {
		return "none"
	}
	sorted := append([]string(nil), ids...)
	sort.Strings(sorted)
	return strings.Join(sorted, "+")
}

func codes(findings []finding.Finding) string {
	var parts []string
	for _, f := range findings {
		if f.Severity == finding.Error {
			parts = append(parts, fmt.Sprintf("%s %s", f.Code, f.Message))
		}
	}
	return strings.Join(parts, "; ")
}

func writeRaw(path string, results []taskResult, totals []callTotals) error {
	raw, err := json.MarshalIndent(map[string]any{"tasks": results, "totals": totals}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644) //nolint:gosec // G306: results, readable like any file the user writes
}
