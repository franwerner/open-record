// Package chat is a thin HTTP client to an OpenAI-compatible chat completions
// endpoint, OpenRouter's by default: it sends one system and one user message
// to the filter model and returns the model's answer as text.
//
// It decides nothing: what to ask and how to read the answer belong to the
// feature that calls it. Every way a request can fail to produce an answer is
// reported as an error; there is no degraded mode.
package chat

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/franwerner/open-record/internal/infra/jev"
)

// Model is the filter model openrecord is pinned to.
const Model = "anthropic/claude-haiku-5.5"

// DefaultEndpoint is where the filter model is reached, unless
// OPENRECORD_FILTER_ENDPOINT overrides it for a trusted local double.
const DefaultEndpoint = "https://openrouter.ai/api/v1/chat/completions"

// envEndpoint is the seam a cli test or e2e run uses to redirect requests at
// a local double.
const envEndpoint = "OPENRECORD_FILTER_ENDPOINT"

const (
	// requestTimeout bounds one call: the model reasons before it answers,
	// about 9 s for 59 records and more for a batch of 300.
	requestTimeout = 5 * time.Minute
	// maxTokens leaves room for the reasoning and the answer.
	maxTokens = 16000
)

// Client talks to one chat endpoint with one key.
type Client struct {
	Endpoint string
	Key      string
	HTTP     *http.Client
}

// FromEnv builds a Client from the environment: OPENROUTER_API_KEY, required,
// and the endpoint override, which follows the rule every adapter sending that
// key follows (jev.EndpointOverride): https, or http to loopback only.
func FromEnv(getenv func(string) string) (Client, error) {
	key := strings.TrimSpace(getenv("OPENROUTER_API_KEY"))
	if key == "" {
		return Client{}, errors.New("OPENROUTER_API_KEY is unset or empty")
	}
	endpoint, err := jev.EndpointOverride(getenv, envEndpoint, DefaultEndpoint)
	if err != nil {
		return Client{}, err
	}
	return Client{Endpoint: endpoint, Key: key}, nil
}

// Model names the model every call asks.
func (Client) Model() string { return Model }

// Error is a chat request that failed with a response this client could read.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("filter model: HTTP %d: %s", e.Status, e.Message)
	}
	return fmt.Sprintf("filter model: HTTP %d", e.Status)
}

// Complete sends system and user to the model, with reasoning on and
// temperature 0, and returns its answer. A failure that may pass (no response,
// HTTP 429 or 5xx) is tried once more; an empty answer is an error.
func (c Client) Complete(ctx context.Context, system, user string) (string, error) {
	body, err := json.Marshal(map[string]any{
		"model":       Model,
		"temperature": 0,
		"max_tokens":  maxTokens,
		"reasoning":   map[string]any{"enabled": true},
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
	})
	if err != nil {
		return "", err
	}
	answer, err := c.do(ctx, body)
	if err != nil && retryable(err) {
		answer, err = c.do(ctx, body)
	}
	return answer, err
}

func retryable(err error) bool {
	var cerr *Error
	if errors.As(err, &cerr) {
		return cerr.Status == http.StatusTooManyRequests || cerr.Status >= 500
	}
	return true
}

func (c Client) do(ctx context.Context, body []byte) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	request.Header.Set("Authorization", "Bearer "+c.Key)
	request.Header.Set("Content-Type", "application/json")
	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: requestTimeout}
	}
	response, err := client.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return "", err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", parseError(response.StatusCode, raw)
	}
	var decoded struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return "", fmt.Errorf("filter model: malformed response: %w", err)
	}
	if len(decoded.Choices) == 0 || strings.TrimSpace(decoded.Choices[0].Message.Content) == "" {
		return "", errors.New("filter model: empty answer")
	}
	return decoded.Choices[0].Message.Content, nil
}

// parseError reads `{"error":{"message":"..."}}` when the body has that shape,
// and the whole body otherwise.
func parseError(status int, raw []byte) *Error {
	var decoded struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(raw, &decoded) == nil && decoded.Error.Message != "" {
		return &Error{Status: status, Message: decoded.Error.Message}
	}
	return &Error{Status: status, Message: strings.TrimSpace(string(raw))}
}
