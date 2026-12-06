package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// DefaultChatEndpoint is OpenRouter's OpenAI-compatible chat endpoint.
const DefaultChatEndpoint = "https://openrouter.ai/api/v1/chat/completions"

const (
	defaultExcerptModel = "deepseek/deepseek-v3.2"
	defaultReviewModel  = "anthropic/claude-haiku-5.5"
	chatAttempts        = 3
	chatTimeout         = 3 * time.Minute
)

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// chatClient sends one chat completion and reports its usage and wall time.
type chatClient struct {
	Endpoint string
	Key      string
	HTTP     *http.Client
	// retryWait is the pause before a retry, times the attempt; zero is 2s.
	retryWait time.Duration
}

type chatReply struct {
	Content  string
	Usage    usage
	Duration time.Duration
}

// errRetry marks a failure a second attempt can plausibly fix: a 429, a 5xx
// or a transport error.
var errRetry = errors.New("retryable")

// complete asks model, at temperature, and returns its answer. It retries a
// 429, a 5xx or a transport error up to chatAttempts times in all; Duration
// is the wall time of every attempt together, which is what a caller waits.
func (c chatClient) complete(ctx context.Context, model string, temperature float64, messages []message) (chatReply, error) {
	body, err := json.Marshal(map[string]any{
		"model":       model,
		"messages":    messages,
		"temperature": temperature,
		"usage":       map[string]bool{"include": true},
	})
	if err != nil {
		return chatReply{}, err
	}
	wait := c.retryWait
	if wait == 0 {
		wait = 2 * time.Second
	}
	start := time.Now()
	var lastErr error
	for attempt := 0; attempt < chatAttempts; attempt++ {
		if attempt > 0 {
			select {
			case <-time.After(wait * time.Duration(attempt)):
			case <-ctx.Done():
				return chatReply{}, ctx.Err()
			}
		}
		reply, err := c.send(ctx, body)
		if err == nil {
			reply.Duration = time.Since(start)
			return reply, nil
		}
		lastErr = err
		if !errors.Is(err, errRetry) {
			break
		}
	}
	return chatReply{Duration: time.Since(start)}, lastErr
}

func (c chatClient) send(ctx context.Context, body []byte) (chatReply, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint, bytes.NewReader(body))
	if err != nil {
		return chatReply{}, err
	}
	request.Header.Set("Authorization", "Bearer "+c.Key)
	request.Header.Set("Content-Type", "application/json")
	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: chatTimeout}
	}
	response, err := client.Do(request)
	if err != nil {
		return chatReply{}, fmt.Errorf("chat: %w: %w", errRetry, err)
	}
	defer response.Body.Close() //nolint:errcheck // a read-only body; its close error changes nothing
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return chatReply{}, fmt.Errorf("chat: %w: reading response: %w", errRetry, err)
	}
	if response.StatusCode != http.StatusOK {
		trouble := strings.ReplaceAll(strings.TrimSpace(string(raw)), c.Key, "[key]")
		if len(trouble) > 300 {
			trouble = trouble[:300] + "..."
		}
		if response.StatusCode == http.StatusTooManyRequests || response.StatusCode >= 500 {
			return chatReply{}, fmt.Errorf("chat: %w: HTTP %d: %s", errRetry, response.StatusCode, trouble)
		}
		return chatReply{}, fmt.Errorf("chat: HTTP %d: %s", response.StatusCode, trouble)
	}
	var decoded struct {
		Choices []struct {
			Message message `json:"message"`
		} `json:"choices"`
		Usage usage `json:"usage"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return chatReply{}, fmt.Errorf("chat: malformed response: %w", err)
	}
	if len(decoded.Choices) == 0 {
		return chatReply{Usage: decoded.Usage}, errors.New("chat: no choices in the response")
	}
	return chatReply{Content: decoded.Choices[0].Message.Content, Usage: decoded.Usage}, nil
}

// forEach runs work(0..n-1) with at most concurrency at once.
func forEach(n, concurrency int, work func(int)) {
	sem := make(chan struct{}, max(concurrency, 1))
	var wg sync.WaitGroup
	for index := range n {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			work(index)
		}()
	}
	wg.Wait()
}
