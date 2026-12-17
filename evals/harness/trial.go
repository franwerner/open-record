package harness

import (
	"regexp"
	"strings"
	"sync"
	"time"
)

// Running a case's trials: every case of the file, through every variant that runs, as many times as asked,
// several at once. Each trial opens its own sessions as the lab user orlab (session.go) and closes them;
// what it answered, how long it took, its tokens and its transcript are kept.

// Job is one trial to run.
type Job struct {
	Variant Variant
	Case    *Case
	Trial   int
}

// RawTrial is a trial as the run's raw results keep it: the trial and its transcript, one list of turns per
// session.
type RawTrial struct {
	Trial
	Transcript [][]Turn `json:"transcript"`
}

// Jobs lists the trials to run: case by case, each variant that runs, trial 1 to k. filter, when not nil,
// keeps the cases whose id or tags match it.
func Jobs(b *Benchmark, k int, filter *regexp.Regexp) []Job {
	var out []Job
	for i := range b.Cases {
		c := &b.Cases[i]
		if filter != nil && !filter.MatchString(caseLine(c)) {
			continue
		}
		for _, v := range b.Variants {
			if v.HasOf {
				continue
			}
			for t := 1; t <= k; t++ {
				out = append(out, Job{Variant: v, Case: c, Trial: t})
			}
		}
	}
	return out
}

// caseLine is what --filter matches: the id and the tags' values, joined by spaces.
func caseLine(c *Case) string {
	parts := []string{c.ID}
	for _, k := range c.Tags.Keys() {
		v, _ := c.Tags.Get(k)
		if v == nil {
			parts = append(parts, "")
			continue
		}
		parts = append(parts, JSString(v))
	}
	return strings.Join(parts, " ")
}

// SessionArgv builds the command of a session from its options.
type SessionArgv func(o SessionOptions) []string

// RunTrial runs one job. A failure (a session that ends, a login that expired, an answer never usable) is
// the trial's error, never the run's.
func RunTrial(b *Benchmark, f Flow, job Job, argvOf SessionArgv) RawTrial {
	if argvOf == nil {
		argvOf = OrlabArgv
	}
	var mu sync.Mutex
	var sessions []*StreamSession
	open := func(o SessionOptions) Session {
		s := NewStreamSession(argvOf(o))
		mu.Lock()
		sessions = append(sessions, s)
		mu.Unlock()
		return s
	}
	t0 := time.Now()
	out := RawTrial{Trial: Trial{Variant: job.Variant.Name, Case: job.Case.ID, Trial: job.Trial}}
	answer, err := f.Run(job.Case, b, job.Variant.Options, open)
	transcript := make([][]Turn, 0, len(sessions))
	for _, s := range sessions {
		transcript = append(transcript, s.Turns)
	}
	out.Transcript = transcript
	if err != nil {
		msg := err.Error()
		out.Error = &msg
	} else {
		var tok [3]float64
		for _, s := range sessions {
			for i := range tok {
				tok[i] += s.Tokens[i]
			}
		}
		sec := Round(time.Since(t0).Seconds())
		out.Answer, out.Sec, out.Tok = &answer, &sec, &tok
	}
	var wg sync.WaitGroup
	for _, s := range sessions {
		wg.Go(func() { s.Close() })
	}
	wg.Wait()
	return out
}

// Pool runs fn over items, at most n at a time, and returns the results in the items' order. When fn fails,
// no item is started after it, and the first failure is returned once the ones running have ended.
func Pool[T, R any](items []T, n int, fn func(item T, index int) (R, error)) ([]R, error) {
	out := make([]R, len(items))
	var mu sync.Mutex
	next := 0
	var first error
	workers := max(1, min(n, len(items)))
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for {
				mu.Lock()
				if next >= len(items) || first != nil {
					mu.Unlock()
					return
				}
				i := next
				next++
				mu.Unlock()
				r, err := fn(items[i], i)
				mu.Lock()
				out[i] = r
				if err != nil && first == nil {
					first = err
				}
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return out, first
}
