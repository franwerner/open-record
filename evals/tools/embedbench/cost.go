package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"sync"
)

// costMeter is an http.RoundTripper that adds up the `usage.cost` every
// response reports (OpenRouter's), so -record can say what a run cost. The
// response body is read whole and handed on intact.
type costMeter struct {
	base  http.RoundTripper
	mu    sync.Mutex
	total float64
}

func (m *costMeter) RoundTrip(request *http.Request) (*http.Response, error) {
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
		Usage struct {
			Cost float64 `json:"cost"`
		} `json:"usage"`
	}
	_ = json.Unmarshal(raw, &body) //nolint:errcheck // a response without usage costs nothing

	m.mu.Lock()
	defer m.mu.Unlock()
	m.total += body.Usage.Cost
	return response, nil
}

func (m *costMeter) Total() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.total
}
