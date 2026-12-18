package harness

import (
	"sync"
	"time"
)

// Asking a flow: one input, with a variant's options. The flow opens its own sessions as the lab user orlab
// (session.go) and the caller gets what it answered, how long it took, its tokens and its transcript; every
// session is closed. Trials run several at once with Pool.

// SessionArgv builds the command of a session from its options.
type SessionArgv func(o SessionOptions) []string

// Asked is what one run of a flow gave: its answer, or the error that stopped it.
type Asked struct {
	Answer *Answer
	Error  string
	Sec    float64
	Tok    [3]float64
	// Transcript is one list of turns per session the flow opened.
	Transcript [][]Turn
}

// AskFlow runs f on input with options. A failure (a session that ends, a login that expired, an answer
// never usable) is the Asked's error, never the caller's; argvOf nil opens sessions as orlab.
func AskFlow(f Flow, input, options *OMap[any], argvOf SessionArgv) Asked {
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
	answer, err := f.Run(input, options, open)
	out := Asked{Sec: Round(time.Since(t0).Seconds()), Transcript: make([][]Turn, 0, len(sessions))}
	for _, s := range sessions {
		out.Transcript = append(out.Transcript, s.Turns)
		for i := range out.Tok {
			out.Tok[i] += s.Tokens[i]
		}
	}
	if err != nil {
		out.Error = err.Error()
	} else {
		out.Answer = &answer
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
