// Command impactbench measures how well what governs a code change is found
// from the files it touches: `openrecord impact --files` ranked against the
// task, and the `search` over the whole store beside it (task 28).
//
// For every labelled task of a fixture (fixtures/README.md#tasks) it runs,
// over a copy of the store and with the embeddings and Jev clients metered,
// the product's own governance.ImpactFilesRanked and search.Run, both with the
// same --context, --question and --literal; and grades what each served
// against the task's labels, splitting the records that govern it into those
// impact's scope holds (inside) and the rest (outside), which only the search
// can reach.
//
// Those inputs are written by a model following the guide the product ships
// for writing them (deploy/_shared/search.md) and the concerns catalogue, from
// the task's text and files alone (-ask guide, the default), so the bench
// measures the guide; or, as the first runs did, they are the task text as
// --context and the one --question with literal terms derived from it
// (-ask task).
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
	ask, askModel, chatEndpoint           string
	params, paramsIn                      string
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
	flags.StringVar(&o.ask, "ask", askGuide, "how each task's --context, --question and --literal are written: guide (a model follows deploy/_shared/search.md and the concerns catalogue) or task (the task text, with derived literal terms, as the first runs)")
	flags.StringVar(&o.askModel, "ask-model", defaultAskModel, "the model that writes the params with -ask guide")
	flags.StringVar(&o.chatEndpoint, "chat-endpoint", DefaultChatEndpoint, "the OpenAI-compatible chat endpoint the -ask-model is reached at (https, or http to loopback)")
	flags.StringVar(&o.params, "params", "", "write every task's params, by task ID, to this JSON file")
	flags.StringVar(&o.paramsIn, "params-in", "", "reuse the params a -params file holds instead of asking the model, so a rerun compares the same inputs")
	flags.IntVar(&o.limit, "limit", 0, "only the first N tasks (by ID), for a cheap trial; 0 is all")
	flags.BoolVar(&o.dry, "dry", false, "print how many calls and roughly how many tokens a run would send, with no network")
	if err := flags.Parse(args); err != nil {
		return options{}, err
	}
	if o.store == "" {
		return options{}, errors.New("-store is required: build a fixture with `scripts/fixture.py build shop --into DIR` and pass DIR/.openrecord")
	}
	if o.ask != askGuide && o.ask != askTask {
		return options{}, fmt.Errorf("-ask is %q: it is guide or task", o.ask)
	}
	if o.paramsIn != "" && o.ask != askGuide {
		return options{}, errors.New("-params-in reuses params a model wrote: it needs -ask guide")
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
		return dry(o, stdout, p, records, tasks)
	}

	b, err := newBench(o, p)
	if err != nil {
		return err
	}
	b.neighbours = relationGraph(records)
	b.records = records
	ready, err := prepare(o, tasks, b.asker)
	if err != nil {
		return err
	}
	if o.params != "" {
		if err := writeParams(o.params, ready.info, paramsByID(ready.jobs)); err != nil {
			return fmt.Errorf("-params: %w", err)
		}
	}
	results, err := b.measure(ready.jobs)
	if err != nil {
		return err
	}
	info := ready.info.withAverages(results)
	totals := callTotalsOf(results)
	report := renderReport(len(records), results, totals, info)
	if _, err := io.WriteString(stdout, report); err != nil {
		return err
	}
	if o.raw != "" {
		if err := writeRaw(o.raw, results, totals, info); err != nil {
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
			Tool: "impactbench", Flags: significantFlags(o, info),
			Queries: benchhistory.Queries{Path: o.tasks, Count: len(results)},
			Rule:    benchhistory.ServingRule(ruleLiteral(info)),
			Models:  models(info),
			CostUSD: benchhistory.ReportedCost(runCost(totals)),
			Summary: summarizeRun(results, info), PerQuery: perTask(results),
		}, headline(results, info))
		if err != nil {
			return fmt.Errorf("-record: %w", err)
		}
		fmt.Fprintln(os.Stderr, "impactbench: recorded", recorded)
	}
	return nil
}

// dry measures with a flat embedder and a scorer that scores nothing, and
// sends nothing: with -ask guide the params are estimated as -ask task's
// (unless -params-in holds them) and the asker's requests are only counted.
func dry(o options, stdout io.Writer, p *project, records map[string]record, tasks []task) error {
	b := &bench{project: p, deps: search.Deps{Embedder: flatEmbedder{}, Scorer: zeroScorer{}, Clock: systemClock{}}}
	ready, err := prepare(o, tasks, nil)
	if err != nil {
		return err
	}
	results, err := b.measure(ready.jobs)
	if err != nil {
		return err
	}
	var asked askEstimate
	if o.ask == askGuide && o.paramsIn == "" {
		a, err := newAsker(chatClient{}, o.askModel)
		if err != nil {
			return err
		}
		asked.model, asked.calls = o.askModel, len(tasks)
		for _, t := range tasks {
			asked.chars += a.promptChars(t)
		}
	}
	return dryReport(stdout, records, results, ready.info.withAverages(results), asked)
}

// significantFlags are the flags that change what a run measures: -limit,
// -ask, and -params-in with the sha256 of the params it reused.
func significantFlags(o options, info askInfo) []string {
	flags := []string{}
	if o.limit > 0 {
		flags = append(flags, "-limit", strconv.Itoa(o.limit))
	}
	flags = append(flags, "-ask", info.Mode)
	if info.Reused {
		flags = append(flags, "-params-in", shortHash(info.ParamsSHA256))
	}
	return flags
}

// ruleLiteral is how the run's literal terms were chosen, for the record's
// rule: derived from the task text, or written by the guide's asker.
func ruleLiteral(info askInfo) string {
	if info.Mode == askGuide {
		return "guide"
	}
	return "derived"
}

// models are the models a run used: the asker's beside the product's.
func models(info askInfo) map[string]string {
	m := map[string]string{"embeddings": embeddings.Model, "jev": jev.Model}
	if info.Mode == askGuide {
		m["asker"] = info.Model
	}
	return m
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
	asker      *asker
	// neighbours is the store's relation graph the walk follows.
	neighbours map[string][]string
	// records is the store, for the outside search's meaning pass.
	records map[string]record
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
	if o.ask == askGuide && o.paramsIn == "" {
		// The loopback rule every key-carrying endpoint follows, applied to the flag.
		endpoint, err := jev.EndpointOverride(func(string) string { return o.chatEndpoint }, "-chat-endpoint", DefaultChatEndpoint)
		if err != nil {
			return nil, err
		}
		b.asker, err = newAsker(chatClient{Endpoint: endpoint, Key: jevClient.Key}, o.askModel)
		if err != nil {
			return nil, err
		}
	}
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
// Params are the inputs both calls ran with, and Ask what writing them cost.
type taskResult struct {
	task
	Params       params    `json:"params"`
	Ask          askCost   `json:"ask"`
	Component    string    `json:"component"`
	Scope        []string  `json:"scope"`
	ImpactServed []string  `json:"impact_served"`
	ImpactID     string    `json:"impact_id"`
	SearchServed []string  `json:"search_served"`
	SearchID     string    `json:"search_id"`
	Grade        grade     `json:"grade"`
	Walk         walkGrade `json:"walk"`
	// ScopeScores is Jev's score of every record in impact's scope, which
	// the product never outputs.
	ScopeScores map[string]float64 `json:"scope_scores"`
	// Outside is a second search with impact's scope omitted.
	Outside outsideSearch `json:"outside"`
	Impact  stepCost      `json:"impact"`
	Search  stepCost      `json:"search"`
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
func (b *bench) measure(jobs []job) ([]taskResult, error) {
	results := make([]taskResult, 0, len(jobs))
	for _, j := range jobs {
		result, err := b.measureTask(j)
		if err != nil {
			return nil, fmt.Errorf("task %s: %w", j.task.ID, err)
		}
		results = append(results, result)
	}
	return results, nil
}

// measureTask runs one task's ranked impact and global search, both with
// the job's params.
func (b *bench) measureTask(j job) (taskResult, error) {
	t, in := j.task, j.params
	result := taskResult{task: t, Params: in, Ask: j.ask}
	repo := b.project.dir

	var impact rankedImpact
	if b.scorer != nil {
		b.scorer.scores = nil
	}
	cost, err := b.step(func() error {
		output, rejected, err := governance.ImpactFilesRanked(git.Runner{}, b.deps, repo, t.Files, nil, governance.ImpactTask{
			Literal: in.Literal, Questions: in.Questions, Context: in.Context, Main: repo,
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
	if b.scorer != nil {
		result.ScopeScores = b.scorer.scores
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
			Literal: in.Literal, Questions: in.Questions, Context: in.Context,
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

	if result.Outside, err = b.measureOutside(in, result.Scope, repo); err != nil {
		return taskResult{}, fmt.Errorf("outside search: %w", err)
	}
	result.Grade = gradeTask(t, result.Scope, result.ImpactServed, result.SearchServed)
	result.Walk = walkTask(t, append(append([]string{}, result.Scope...), result.SearchServed...), b.neighbours, walkHops)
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

// writeRaw writes every task's result, params included, the totals and how
// the params were written (with the -params-in file's sha256 when reused).
func writeRaw(path string, results []taskResult, totals []callTotals, info askInfo) error {
	raw, err := json.MarshalIndent(map[string]any{"tasks": results, "totals": totals, "ask": info}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644) //nolint:gosec // G306: results, readable like any file the user writes
}
