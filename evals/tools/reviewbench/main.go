// Command reviewbench measures how well an agent reviews what `openrecord
// search` serves when it sees, of every served record, only its chunk closest
// to the query; and how long, and how many tokens, the calls of one search
// take.
//
// For every fixture query it runs the product's own search.Run over a copy of
// the store, timing and metering the embeddings and Jev calls; takes the best
// chunk by cosine of every served record, as the product serves it; and asks a
// reviewer model, playing the agent, which served records govern or
// contradict the task.
//
// It is a development tool: it needs the network and OPENROUTER_API_KEY, so it
// is not part of scripts/check.sh. -dry counts what a run would send, offline.
//
//	evals/harness/fixture.py build shop --into /tmp/shop
//	go run ./evals/tools/reviewbench -store /tmp/shop/.openrecord -queries evals/fixtures/shop/queries -dry
//	go run ./evals/tools/reviewbench -store /tmp/shop/.openrecord -queries evals/fixtures/shop/queries -limit 6 -out report.md
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/franwerner/open-record/evals/tools/benchhistory"

	"github.com/franwerner/open-record/internal/infra/embeddings"
	"github.com/franwerner/open-record/internal/infra/jev"
	"github.com/franwerner/open-record/internal/search"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "reviewbench:", err)
		os.Exit(1)
	}
}

// options are the parsed flags.
type options struct {
	store, queries, cache, out, raw, record string
	chatEndpoint, reviewModel               string
	literal                                 string
	concurrency, limit                      int
	dry                                     bool
}

func parseOptions(args []string) (options, error) {
	flags := flag.NewFlagSet("reviewbench", flag.ContinueOnError)
	var o options
	flags.StringVar(&o.store, "store", "", "the .openrecord/ of a fixture project built with evals/harness/fixture.py (required)")
	flags.StringVar(&o.queries, "queries", filepath.Join("evals", "fixtures", "shop", "queries"), "a fixture's queries/ directory")
	flags.StringVar(&o.cache, "cache", filepath.Join(os.TempDir(), "reviewbench-cache"), "where embedding vectors are cached")
	flags.StringVar(&o.out, "out", "", "also write the report to this file")
	flags.StringVar(&o.raw, "raw", "", "write every per-query number to this JSON file")
	flags.StringVar(&o.record, "record", "", "after a real run, write the report to DIR/<date>-reviewbench.md and add its row to DIR/README.md (e.g. evals/fixtures/shop/benchmarks/search)")
	flags.StringVar(&o.chatEndpoint, "chat-endpoint", DefaultChatEndpoint, "the OpenAI-compatible chat endpoint (https, or http to loopback)")
	flags.StringVar(&o.reviewModel, "review-model", defaultReviewModel, "the model that plays the reviewing agent")
	flags.IntVar(&o.concurrency, "concurrency", 8, "chat calls in flight at once")
	flags.IntVar(&o.limit, "limit", 0, "only the first N queries (by ID), for a cheap trial; 0 is all")
	flags.StringVar(&o.literal, "literal", "derived", "the literal terms: derived (the prompt's three longest words) or none (a term no record contains, so only Jev and the meaning pass serve)")
	flags.BoolVar(&o.dry, "dry", false, "print how many calls and roughly how many tokens a run would send, with no network")
	if err := flags.Parse(args); err != nil {
		return options{}, err
	}
	if o.store == "" {
		return options{}, errors.New("-store is required: build a fixture with `evals/harness/fixture.py build shop --into DIR` and pass DIR/.openrecord")
	}
	if o.dry && o.record != "" {
		return options{}, errors.New("-record keeps a real run's report, and -dry sends nothing: drop -dry to record a run, or -record to count")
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
	queries, err := loadQueries(o.queries)
	if err != nil {
		return err
	}
	switch o.literal {
	case "derived":
	case "none":
		for index := range queries {
			queries[index].Literal = []string{noLiteralMatch}
		}
	default:
		return fmt.Errorf("-literal is derived or none, not %q", o.literal)
	}
	if o.limit > 0 && o.limit < len(queries) {
		queries = queries[:o.limit]
	}
	repo, err := newSearchRepo(o.store, records)
	if err != nil {
		return err
	}
	defer repo.Close()

	if o.dry {
		return dryRun(stdout, repo, records, queries)
	}

	b, err := newBench(o, repo, records)
	if err != nil {
		return err
	}
	results, err := b.measure(queries)
	if err != nil {
		return err
	}

	report := renderReport(o, len(records), results, b.totals())
	if _, err := io.WriteString(stdout, report); err != nil {
		return err
	}
	if o.raw != "" {
		if err := writeRaw(o.raw, results, b.totals()); err != nil {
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
			Tool: "reviewbench", Flags: significantFlags(o),
			Queries: benchhistory.Queries{Path: o.queries, Count: len(queries)},
			Rule:    benchhistory.ServingRule(o.literal),
			Models: map[string]string{
				"embeddings": embeddings.Model, "jev": jev.Model, "reviewer": o.reviewModel,
			},
			CostUSD: benchhistory.ReportedCost(runCost(b.totals())), Summary: summarizeRun(results), PerQuery: perQuery(results),
		}, headline(results))
		if err != nil {
			return fmt.Errorf("-record: %w", err)
		}
		fmt.Fprintln(os.Stderr, "reviewbench: recorded", recorded)
	}
	return nil
}

// significantFlags are the flags that change what a run measures.
func significantFlags(o options) []string {
	flags := []string{}
	if o.literal != "derived" {
		flags = append(flags, "-literal", o.literal)
	}
	if o.limit > 0 {
		flags = append(flags, "-limit", itoa(o.limit))
	}
	if o.reviewModel != defaultReviewModel {
		flags = append(flags, "-review-model", o.reviewModel)
	}
	return flags
}

// runSummary is the report's aggregate numbers, for the record. Modes and
// ByLevel are keyed by the view, so a record reads like the earlier ones that
// compared four.
type runSummary struct {
	TargetServed float64                             `json:"target_served"`
	Modes        map[string]reviewSummary            `json:"modes"`
	ByLevel      map[string]map[string]reviewSummary `json:"by_level"`
}

func summarizeRun(results []queryResult) runSummary {
	all := summarize(results, "")
	s := runSummary{
		TargetServed: all.Served,
		Modes:        map[string]reviewSummary{view: all},
		ByLevel:      map[string]map[string]reviewSummary{view: {}},
	}
	for _, level := range levels {
		if byLevel := summarize(results, level); byLevel.Queries > 0 {
			s.ByLevel[view][level] = byLevel
		}
	}
	return s
}

// queryRecord is one query's result, compactly: no prompt, no record text.
// Found and ReviewerInputTokens are keyed by the view.
type queryRecord struct {
	ID                  string          `json:"id"`
	Level               string          `json:"level"`
	TargetServed        bool            `json:"target_served"`
	Served              int             `json:"served"`
	Found               map[string]bool `json:"found"`
	ReviewerInputTokens map[string]int  `json:"reviewer_input_tokens"`
}

func perQuery(results []queryResult) []queryRecord {
	records := make([]queryRecord, len(results))
	for index, q := range results {
		records[index] = queryRecord{
			ID: q.ID, Level: q.Level, TargetServed: q.TargetServed, Served: len(q.Served),
			Found:               map[string]bool{view: q.Review.Found},
			ReviewerInputTokens: map[string]int{view: q.Review.Usage.Prompt},
		}
	}
	return records
}

// runCost is the sum of every cost the run's responses reported.
func runCost(totals []callTotals) float64 {
	var cost float64
	for _, t := range totals {
		cost += t.Usage.Cost
	}
	return cost
}

// headline is a run's key numbers on one line: how often search served the
// target, and how often the reviewer found it, with its input tokens per
// query.
func headline(results []queryResult) string {
	s := summarize(results, "")
	return fmt.Sprintf("target served %s; found %s %s (%.0f tokens)", percent(s.Served), view, percent(s.Found), s.InputTokens)
}

// bench holds the product's clients, metered, and the chat client.
type bench struct {
	o           options
	repo        *searchRepo
	records     map[string]record
	embedMeter  *meter
	jevMeter    *meter
	embedder    *timedEmbedder
	scorer      *timedScorer
	chat        chatClient
	mu          sync.Mutex
	reviewUse   usage
	reviewCalls int
}

func newBench(o options, repo *searchRepo, records map[string]record) (*bench, error) {
	embedClient, err := embeddings.FromEnv(os.Getenv, o.cache)
	if err != nil {
		return nil, err
	}
	jevClient, err := jev.FromEnv(os.Getenv)
	if err != nil {
		return nil, err
	}
	// The loopback rule every key-carrying endpoint follows, applied to the flag.
	endpoint, err := jev.EndpointOverride(func(string) string { return o.chatEndpoint }, "-chat-endpoint", DefaultChatEndpoint)
	if err != nil {
		return nil, err
	}
	b := &bench{
		o: o, repo: repo, records: records,
		embedMeter: &meter{}, jevMeter: &meter{},
	}
	embedClient.HTTP = &http.Client{Transport: b.embedMeter, Timeout: 2 * time.Minute}
	jevClient.HTTP = &http.Client{Transport: b.jevMeter, Timeout: 90 * time.Second}
	b.embedder = &timedEmbedder{client: embedClient}
	b.scorer = &timedScorer{client: jevClient}
	b.chat = chatClient{Endpoint: endpoint, Key: jevClient.Key}
	return b, nil
}

// queryResult is every number measured for one query; -raw writes them all.
type queryResult struct {
	ID           string       `json:"id"`
	Level        string       `json:"level"`
	Prompt       string       `json:"prompt"`
	Target       string       `json:"target"`
	Also         []string     `json:"also,omitempty"`
	Served       []string     `json:"served"`
	TargetServed bool         `json:"target_served"`
	Search       searchCost   `json:"search"`
	Review       reviewResult `json:"review"`
}

// searchCost is one search's calls: the embeddings request(s), with how many
// texts went over the network (the rest came from the cache), the Jev
// request(s), and the whole search.Run.
type searchCost struct {
	EmbedMS       float64 `json:"embed_ms"`
	EmbedRequests int     `json:"embed_requests"`
	EmbedTexts    int     `json:"embed_texts"`
	Embed         usage   `json:"embed_usage"`
	JevMS         float64 `json:"jev_ms"`
	JevCalls      int     `json:"jev_requests"`
	Jev           usage   `json:"jev_usage"`
	TotalMS       float64 `json:"total_ms"`
}

// reviewResult is the review of one query.
type reviewResult struct {
	Found    bool     `json:"found"`
	Returned int      `json:"returned"`
	Extra    int      `json:"extra"`
	Paths    []string `json:"paths"`
	Usage    usage    `json:"usage"`
	MS       float64  `json:"ms"`
	Error    string   `json:"error,omitempty"`
}

// measure runs the two steps: every search one at a time (so each one's
// timing is its own), then the reviews concurrently.
func (b *bench) measure(queries []query) ([]queryResult, error) {
	results := make([]queryResult, len(queries))
	views := make([][]served, len(queries))
	for index, q := range queries {
		result, shown, err := b.search(q)
		if err != nil {
			return nil, err
		}
		results[index], views[index] = result, shown
	}
	b.reviews(queries, results, views)
	return results, nil
}

// search runs one query's search, timed and metered, and takes the best chunk
// of every record it served.
func (b *bench) search(q query) (queryResult, []served, error) {
	result := queryResult{
		ID: q.ID, Level: q.Level, Prompt: q.Prompt, Target: q.Target, Also: q.Also,
	}
	embedBefore, jevBefore := b.embedMeter.snapshot(), b.jevMeter.snapshot()
	b.embedder.elapsed, b.scorer.elapsed = 0, 0
	start := time.Now()
	output, err := b.repo.search(search.Deps{Embedder: b.embedder, Scorer: b.scorer, Clock: systemClock{}}, q)
	if err != nil {
		return queryResult{}, nil, err
	}
	embedDelta, jevDelta := b.embedMeter.snapshot().minus(embedBefore), b.jevMeter.snapshot().minus(jevBefore)
	result.Search = searchCost{
		EmbedMS: milliseconds(b.embedder.elapsed), EmbedRequests: embedDelta.Requests,
		EmbedTexts: embedDelta.Texts, Embed: embedDelta.Usage,
		JevMS: milliseconds(b.scorer.elapsed), JevCalls: jevDelta.Requests, Jev: jevDelta.Usage,
		TotalMS: milliseconds(time.Since(start)),
	}

	shown := make([]served, 0, len(output.Records))
	var chunks []search.Chunk
	for _, hit := range output.Records {
		r, ok := b.records[hit.Path]
		if !ok {
			return queryResult{}, nil, fmt.Errorf("search for %s served %s, which is not in the store", q.ID, hit.Path)
		}
		result.Served = append(result.Served, hit.Path)
		if hit.Path == q.Target {
			result.TargetServed = true
		}
		shown = append(shown, served{Record: r})
		recordChunks, err := search.Chunks(r.Path, []byte(r.Raw))
		if err == nil {
			chunks = append(chunks, recordChunks...)
		}
	}
	if len(chunks) > 0 {
		texts := make([]string, 0, len(chunks)+1)
		for _, c := range chunks {
			texts = append(texts, c.Text)
		}
		// The search just embedded every one of these, so they come from the cache.
		vectors, err := b.embedder.client.Embed(context.Background(), append(texts, q.Prompt))
		if err != nil {
			return queryResult{}, nil, fmt.Errorf("embedding the chunks of %s: %w", q.ID, err)
		}
		best, err := bestChunks(chunks, vectors[:len(chunks)], vectors[len(chunks)])
		if err != nil {
			return queryResult{}, nil, err
		}
		for index := range shown {
			shown[index].Chunk = best[shown[index].Record.Path]
		}
	}
	return result, shown, nil
}

// reviews asks the reviewer about every query.
func (b *bench) reviews(queries []query, results []queryResult, views [][]served) {
	forEach(len(queries), b.o.concurrency, func(qi int) {
		q := queries[qi]
		reply, err := b.chat.complete(context.Background(), b.o.reviewModel, 0, reviewMessages(q.Prompt, views[qi]))
		var r reviewResult
		switch paths, ok := parseReview(reply.Content); {
		case err != nil:
			r.Error = err.Error()
		case !ok:
			r.Error = "unparseable answer: " + firstChars(reply.Content, 200)
		default:
			r = judge(paths, q.Target, q.Also)
		}
		r.Usage = reply.Usage
		r.MS = milliseconds(reply.Duration)

		b.mu.Lock()
		defer b.mu.Unlock()
		results[qi].Review = r
		b.reviewUse.add(reply.Usage)
		b.reviewCalls++
	})
}

// callTotals is every call kind's requests and usage across the run.
type callTotals struct {
	Kind     string `json:"kind"`
	Requests int    `json:"requests"`
	Usage    usage  `json:"usage"`
}

func (b *bench) totals() []callTotals {
	embed, jevTotal := b.embedMeter.snapshot(), b.jevMeter.snapshot()
	return []callTotals{
		{Kind: "Embeddings", Requests: embed.Requests, Usage: embed.Usage},
		{Kind: "Jev", Requests: jevTotal.Requests, Usage: jevTotal.Usage},
		{Kind: "Reviewer", Requests: b.reviewCalls, Usage: b.reviewUse},
	}
}

func writeRaw(path string, results []queryResult, totals []callTotals) error {
	raw, err := json.MarshalIndent(map[string]any{"queries": results, "totals": totals}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644) //nolint:gosec // G306: results, readable like any file the user writes
}

func itoa(n int) string { return strconv.Itoa(n) }

func firstChars(text string, n int) string {
	text = strings.TrimSpace(text)
	if len(text) > n {
		return text[:n] + "..."
	}
	return text
}

// noLiteralMatch is the literal term -literal none passes: search requires
// one, and no record contains this one.
const noLiteralMatch = "zzz-reviewbench-no-literal-match"
