// Command sessionbench measures whether a real Claude Code session, working
// in a project built from a fixture with openrecord's skills deployed, finds
// the record each fixture query is about. Unlike tools/reviewbench, nothing is
// handed to the agent: it decides itself whether and how to run `openrecord
// search`, what to read and what to answer, so the run measures the product
// end to end, including how the agent phrases its searches.
//
// Every session runs as the lab user orlab through a runner script (by
// default orlab-claude.sh next to this file), headless, with the query's
// prompt followed by a fixed request to name the records that govern the
// work. The answer's record paths are graded against the query file's target
// and `also`.
//
// It is a development tool: it needs orlab logged in to Claude Code and
// OPENROUTER_API_KEY in orlab's creds.env, so it is not part of
// scripts/check.sh. See tools/sessionbench/README.md for preparing the project.
//
//	go run ./tools/sessionbench -project /home/orlab/bench/medicore -queries evals/fixtures/medicore/queries -targets 10
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/franwerner/open-record/tools/benchhistory"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "sessionbench:", err)
		os.Exit(1)
	}
}

type options struct {
	project     string
	queries     string
	runner      string
	targets     int
	limit       int
	concurrency int
	out         string
	raw         string
	record      string
	framing     string
}

func run(args []string, stdout io.Writer) error {
	var o options
	flags := flag.NewFlagSet("sessionbench", flag.ContinueOnError)
	flags.StringVar(&o.project, "project", "", "the project directory, in orlab's home, built from the fixture with the skills deployed (required)")
	flags.StringVar(&o.queries, "queries", filepath.Join("evals", "fixtures", "medicore", "queries"), "a fixture's queries/ directory")
	flags.StringVar(&o.runner, "runner", filepath.Join("tools", "sessionbench", "orlab-claude.sh"), "the program that runs one session: it gets the project as its argument and the prompt on stdin, and prints Claude Code's stream-json")
	flags.IntVar(&o.targets, "targets", 10, "how many target records to sample, evenly over the sorted query files, each with its three prompts; 0 is all")
	flags.IntVar(&o.limit, "limit", 0, "only the first N sampled prompts, for a cheap trial; 0 is all")
	flags.StringVar(&o.framing, "framing", "task", "what follows each prompt: task (find what governs this work before changing it) or question (answer it from the records)")
	flags.IntVar(&o.concurrency, "concurrency", 3, "sessions running at once")
	flags.StringVar(&o.out, "out", "", "also write the report to this file")
	flags.StringVar(&o.raw, "raw", "", "write every session's data to this JSON file")
	flags.StringVar(&o.record, "record", "", "after the run, write its record to DIR/<date>-sessionbench.json and add its row to DIR/README.md (e.g. evals/fixtures/medicore/benchmarks/search)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if o.project == "" {
		return errors.New("-project is required: prepare one as tools/sessionbench/README.md says")
	}
	if _, ok := framings[o.framing]; !ok {
		return fmt.Errorf("-framing %q: want task or question", o.framing)
	}
	if o.concurrency < 1 {
		return errors.New("-concurrency must be at least 1")
	}

	queries, err := loadQueries(o.queries)
	if err != nil {
		return err
	}
	queries = sample(queries, o.targets)
	if o.limit > 0 && o.limit < len(queries) {
		queries = queries[:o.limit]
	}

	results := runSessions(o, queries)
	report := renderReport(queries, results)
	fmt.Fprint(stdout, report)
	if o.out != "" {
		if err := os.WriteFile(o.out, []byte(report), 0o644); err != nil { //nolint:gosec // G306: a report, readable like any file the user writes
			return err
		}
	}
	if o.raw != "" {
		if err := writeJSON(o.raw, results); err != nil {
			return err
		}
	}
	if o.record != "" {
		return recordRun(o, queries, results, stdout)
	}
	return nil
}

func recordRun(o options, queries []query, results []result, stdout io.Writer) error {
	sum := summarize(queries, results)
	var flags []string
	if o.framing != "task" {
		flags = append(flags, "-framing", o.framing)
	}
	if o.targets != 10 {
		flags = append(flags, "-targets", fmt.Sprint(o.targets))
	}
	if o.limit > 0 {
		flags = append(flags, "-limit", fmt.Sprint(o.limit))
	}
	path, err := benchhistory.Write(o.record, benchhistory.Record{
		Tool:     "sessionbench",
		Flags:    flags,
		Queries:  benchhistory.Queries{Path: o.queries, Count: len(queries)},
		Rule:     benchhistory.ServingRule("agent"),
		Models:   map[string]string{"agent": sum.Model},
		CostUSD:  benchhistory.ReportedCost(sum.CostUSD),
		Summary:  sum,
		PerQuery: results,
	}, headline(sum))
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, "sessionbench: recorded", path)
	return nil
}

func headline(s summary) string {
	parts := []string{fmt.Sprintf("target found %s of %d sessions", percent(s.All.Found), s.All.Sessions)}
	for _, level := range s.Levels {
		parts = append(parts, fmt.Sprintf("%s %s", level.Level, percent(level.Found)))
	}
	parts = append(parts, fmt.Sprintf("%.1f searches and %.1f turns per session", s.All.Searches, s.All.Turns))
	return strings.Join(parts, "; ")
}
