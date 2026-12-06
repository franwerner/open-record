// Command reviewbench measures whether showing an agent a short excerpt of
// each record `openrecord search` serves, instead of the whole record, keeps
// the agent's review as good while costing less; and how long, and how many
// tokens, the calls of one search take.
//
// For every fixture query it runs the product's own search.Run over a copy of
// the store, timing and metering the embeddings and Jev calls; builds four
// views of every served record (full body, today's one-line hint, the best
// chunk by cosine, and a passage DeepSeek names by line range, quoted
// verbatim); and asks a reviewer model, playing the agent, which served
// records govern or contradict the task in each view.
//
// It is a development tool: it needs the network and OPENROUTER_API_KEY, so it
// is not part of scripts/check.sh. -dry counts what a run would send, offline.
//
//	scripts/fixture.py build shop --into /tmp/shop
//	go run ./tools/reviewbench -store /tmp/shop/.openrecord -queries fixtures/shop/queries -dry
//	go run ./tools/reviewbench -store /tmp/shop/.openrecord -queries fixtures/shop/queries -limit 6 -out report.md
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
	store, queries, cache, out, raw string
	chatEndpoint                    string
	excerptModel, reviewModel       string
	literal                         string
	concurrency, limit              int
	dry                             bool
}

func parseOptions(args []string) (options, error) {
	flags := flag.NewFlagSet("reviewbench", flag.ContinueOnError)
	var o options
	flags.StringVar(&o.store, "store", "", "the .openrecord/ of a fixture project built with scripts/fixture.py (required)")
	flags.StringVar(&o.queries, "queries", filepath.Join("fixtures", "shop", "queries"), "a fixture's queries/ directory")
	flags.StringVar(&o.cache, "cache", filepath.Join(os.TempDir(), "reviewbench-cache"), "where embedding vectors are cached")
	flags.StringVar(&o.out, "out", "", "also write the report to this file")
	flags.StringVar(&o.raw, "raw", "", "write every per-query number to this JSON file")
	flags.StringVar(&o.chatEndpoint, "chat-endpoint", DefaultChatEndpoint, "the OpenAI-compatible chat endpoint (https, or http to loopback)")
	flags.StringVar(&o.excerptModel, "excerpt-model", defaultExcerptModel, "the model that names each record's passage")
	flags.StringVar(&o.reviewModel, "review-model", defaultReviewModel, "the model that plays the reviewing agent")
	flags.IntVar(&o.concurrency, "concurrency", 8, "chat calls in flight at once")
	flags.IntVar(&o.limit, "limit", 0, "only the first N queries (by ID), for a cheap trial; 0 is all")
	flags.StringVar(&o.literal, "literal", "derived", "the literal terms: derived (the prompt's three longest words) or none (a term no record contains, so only Jev and the meaning pass serve)")
	flags.BoolVar(&o.dry, "dry", false, "print how many calls and roughly how many tokens a run would send, with no network")
	if err := flags.Parse(args); err != nil {
		return options{}, err
	}
	if o.store == "" {
		return options{}, errors.New("-store is required: build a fixture with `scripts/fixture.py build shop --into DIR` and pass DIR/.openrecord")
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
		return os.WriteFile(o.out, []byte(report), 0o644) //nolint:gosec // G306: a report, readable like any file the user writes
	}
	return nil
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
	excerptUse  usage
	excerptN    int
	reviewUse   map[string]usage
	reviewCalls map[string]int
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
		reviewUse: map[string]usage{}, reviewCalls: map[string]int{},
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
	ID           string                  `json:"id"`
	Level        string                  `json:"level"`
	Prompt       string                  `json:"prompt"`
	Target       string                  `json:"target"`
	Also         []string                `json:"also,omitempty"`
	Served       []string                `json:"served"`
	TargetServed bool                    `json:"target_served"`
	Search       searchCost              `json:"search"`
	Excerpts     excerptCost             `json:"excerpts"`
	LLMExcerpts  map[string]string       `json:"llm_excerpts"`
	Reviews      map[string]reviewResult `json:"reviews"`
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

// excerptCost is DeepSeek's calls for every record a query served: how many
// answers were usable, how many of those named nothing, the sum of the
// calls' wall times and the slowest, and their usage.
type excerptCost struct {
	Calls  int     `json:"calls"`
	Usable int     `json:"usable"`
	Empty  int     `json:"empty"`
	SumMS  float64 `json:"sum_ms"`
	MaxMS  float64 `json:"max_ms"`
	Usage  usage   `json:"usage"`
	Errors int     `json:"errors"`
}

// reviewResult is one review of one query in one mode.
type reviewResult struct {
	Found    bool     `json:"found"`
	Returned int      `json:"returned"`
	Extra    int      `json:"extra"`
	Paths    []string `json:"paths"`
	Usage    usage    `json:"usage"`
	MS       float64  `json:"ms"`
	Error    string   `json:"error,omitempty"`
}

// measure runs the three steps: every search one at a time (so each one's
// timing is its own), then DeepSeek's excerpts and the reviews concurrently.
func (b *bench) measure(queries []query) ([]queryResult, error) {
	results := make([]queryResult, len(queries))
	views := make([][]served, len(queries))
	for index, q := range queries {
		result, view, err := b.search(q)
		if err != nil {
			return nil, err
		}
		results[index], views[index] = result, view
	}
	b.excerpts(queries, results, views)
	b.reviews(queries, results, views)
	return results, nil
}

// search runs one query's search, timed and metered, and builds the chunk
// view of what it served.
func (b *bench) search(q query) (queryResult, []served, error) {
	result := queryResult{
		ID: q.ID, Level: q.Level, Prompt: q.Prompt, Target: q.Target, Also: q.Also,
		LLMExcerpts: map[string]string{}, Reviews: map[string]reviewResult{},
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

	view := make([]served, 0, len(output.Records))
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
		view = append(view, served{Record: r, Hit: hit})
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
		for index := range view {
			view[index].Chunk = best[view[index].Record.Path]
		}
	}
	return result, view, nil
}

// excerpts asks DeepSeek for every served record of every query.
func (b *bench) excerpts(queries []query, results []queryResult, views [][]served) {
	type job struct{ query, record int }
	var jobs []job
	for qi := range views {
		for ri := range views[qi] {
			jobs = append(jobs, job{qi, ri})
		}
	}
	forEach(len(jobs), b.o.concurrency, func(index int) {
		j := jobs[index]
		s := &views[j.query][j.record]
		reply, err := b.chat.complete(context.Background(), b.o.excerptModel, 0, excerptMessages(queries[j.query].Prompt, s.Record))
		excerpt, usable := "", false
		if err == nil {
			excerpt, usable = parseExcerpt(reply.Content, s.Record.Body)
		}
		ms := milliseconds(reply.Duration)

		b.mu.Lock()
		defer b.mu.Unlock()
		s.Excerpt = excerpt
		cost := &results[j.query].Excerpts
		cost.Calls++
		cost.SumMS += ms
		cost.MaxMS = max(cost.MaxMS, ms)
		cost.Usage.add(reply.Usage)
		b.excerptUse.add(reply.Usage)
		b.excerptN++
		switch {
		case err != nil:
			cost.Errors++
		case usable:
			cost.Usable++
			if excerpt == "" {
				cost.Empty++
			} else {
				results[j.query].LLMExcerpts[s.Record.Path] = excerpt
			}
		}
	})
}

// reviews asks the reviewer about every query in every mode.
func (b *bench) reviews(queries []query, results []queryResult, views [][]served) {
	forEach(len(queries)*len(modes), b.o.concurrency, func(index int) {
		qi, mode := index/len(modes), modes[index%len(modes)].Name
		q := queries[qi]
		reply, err := b.chat.complete(context.Background(), b.o.reviewModel, 0, reviewMessages(q.Prompt, mode, views[qi]))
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
		results[qi].Reviews[mode] = r
		total := b.reviewUse[mode]
		total.add(reply.Usage)
		b.reviewUse[mode] = total
		b.reviewCalls[mode]++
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
	totals := []callTotals{
		{Kind: "Embeddings", Requests: embed.Requests, Usage: embed.Usage},
		{Kind: "Jev", Requests: jevTotal.Requests, Usage: jevTotal.Usage},
		{Kind: "DeepSeek excerpts", Requests: b.excerptN, Usage: b.excerptUse},
	}
	for _, m := range modes {
		totals = append(totals, callTotals{Kind: "Reviewer, " + m.Name, Requests: b.reviewCalls[m.Name], Usage: b.reviewUse[m.Name]})
	}
	return totals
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
