// This file is a copy of tools/reviewbench/meter.go (each tool is its own main
// package): the product's clients do not report usage, so a transport reads
// it. Change both copies together.

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/franwerner/open-record/internal/infra/embeddings"
	"github.com/franwerner/open-record/internal/infra/jev"
	"github.com/franwerner/open-record/internal/search"
)

// usage is what a response says it cost: OpenRouter's `usage` object.
type usage struct {
	Prompt     int     `json:"prompt_tokens"`
	Completion int     `json:"completion_tokens"`
	Cost       float64 `json:"cost"`
}

func (u *usage) add(other usage) {
	u.Prompt += other.Prompt
	u.Completion += other.Completion
	u.Cost += other.Cost
}

// meterTotals is what a meter has seen: requests that got a response, the
// texts their bodies carried in an `input` array (embeddings), and the usage
// their responses reported.
type meterTotals struct {
	Requests int
	Texts    int
	Usage    usage
}

func (t meterTotals) minus(before meterTotals) meterTotals {
	return meterTotals{
		Requests: t.Requests - before.Requests,
		Texts:    t.Texts - before.Texts,
		Usage: usage{
			Prompt:     t.Usage.Prompt - before.Usage.Prompt,
			Completion: t.Usage.Completion - before.Usage.Completion,
			Cost:       t.Usage.Cost - before.Usage.Cost,
		},
	}
}

// meter is an http.RoundTripper that reads the usage of every response a
// product client receives, without the client knowing: the product's
// embeddings and Jev clients do not report it, and the bench must not change
// them. Both bodies are read whole and handed on intact.
type meter struct {
	base  http.RoundTripper
	mu    sync.Mutex
	total meterTotals
}

func (m *meter) RoundTrip(request *http.Request) (*http.Response, error) {
	texts := 0
	if request.Body != nil {
		raw, err := io.ReadAll(request.Body)
		request.Body.Close() //nolint:errcheck,gosec // the body was read whole; its close error changes nothing
		if err != nil {
			return nil, err
		}
		var body struct {
			Input []json.RawMessage `json:"input"`
		}
		if json.Unmarshal(raw, &body) == nil {
			texts = len(body.Input)
		}
		request = request.Clone(request.Context())
		request.Body = io.NopCloser(bytes.NewReader(raw))
		request.ContentLength = int64(len(raw))
	}
	base := m.base
	if base == nil {
		base = http.DefaultTransport
	}
	response, err := base.RoundTrip(request)
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(response.Body)
	response.Body.Close() //nolint:errcheck,gosec // the body was read whole; its close error changes nothing
	if err != nil {
		return nil, err
	}
	response.Body = io.NopCloser(bytes.NewReader(raw))
	var body struct {
		Usage usage `json:"usage"`
	}
	_ = json.Unmarshal(raw, &body) //nolint:errcheck // a response without usage counts as none

	m.mu.Lock()
	defer m.mu.Unlock()
	m.total.Requests++
	m.total.Texts += texts
	m.total.Usage.add(body.Usage)
	return response, nil
}

func (m *meter) snapshot() meterTotals {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.total
}

// timedEmbedder is search.Embedder over the product's embeddings client,
// adding up the wall time of its calls. Searches run one at a time, so the
// time between two reads belongs to one search.
type timedEmbedder struct {
	client  embeddings.Client
	elapsed time.Duration
}

func (e *timedEmbedder) Embed(texts []string) ([][]float32, error) {
	start := time.Now()
	defer func() { e.elapsed += time.Since(start) }()
	return e.client.Embed(context.Background(), texts)
}

// timedScorer is search.Scorer over the product's Jev client, adding up the
// wall time of its calls.
type timedScorer struct {
	client  jev.Client
	elapsed time.Duration
	// scores is every score of the last call, by path.
	scores map[string]float64
}

func (s *timedScorer) Score(contextText string, items []search.Item) (map[string]float64, error) {
	start := time.Now()
	defer func() { s.elapsed += time.Since(start) }()
	jevItems := make([]jev.Item, len(items))
	for index, item := range items {
		jevItems[index] = jev.Item{Path: item.Path, Title: item.Title, Description: item.Description}
	}
	scores, err := s.client.Score(context.Background(), contextText, jevItems)
	s.scores = scores
	return scores, err
}

func (*timedScorer) Model() string { return jev.Model }

func milliseconds(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }
