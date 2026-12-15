package chat

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestCompleteSendsTheModelReasoningAndBothMessages(t *testing.T) {
	var got map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Errorf("Authorization = %q", r.Header.Get("Authorization"))
		}
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &got)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"discard\":[2]}"}}]}`))
	}))
	defer server.Close()

	answer, err := Client{Endpoint: server.URL, Key: "secret"}.Complete(context.Background(), "the rules", "the change")
	if err != nil {
		t.Fatal(err)
	}

	if answer != `{"discard":[2]}` {
		t.Errorf("answer = %q", answer)
	}
	if got["model"] != Model || got["temperature"] != float64(0) {
		t.Errorf("model or temperature = %v, %v", got["model"], got["temperature"])
	}
	if reasoning, _ := got["reasoning"].(map[string]any); reasoning["enabled"] != true {
		t.Errorf("reasoning = %v, want enabled", got["reasoning"])
	}
	messages, _ := got["messages"].([]any)
	if toJSON(messages) != `[{"content":"the rules","role":"system"},{"content":"the change","role":"user"}]` {
		t.Errorf("messages = %s", toJSON(messages))
	}
}

func TestCompleteRetriesOnceOnAServerError(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
	}))
	defer server.Close()

	answer, err := Client{Endpoint: server.URL, Key: "k"}.Complete(context.Background(), "s", "u")
	if err != nil || answer != "ok" || calls.Load() != 2 {
		t.Fatalf("answer = %q, err = %v, calls = %d; want ok after one retry", answer, err, calls.Load())
	}
}

func TestCompleteReportsAClientErrorWithoutRetrying(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"No auth credentials found"}}`))
	}))
	defer server.Close()

	_, err := Client{Endpoint: server.URL, Key: "k"}.Complete(context.Background(), "s", "u")
	if err == nil || !strings.Contains(err.Error(), "HTTP 401: No auth credentials found") || calls.Load() != 1 {
		t.Fatalf("err = %v, calls = %d", err, calls.Load())
	}
}

func TestCompleteRefusesAnEmptyAnswer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":""}}]}`))
	}))
	defer server.Close()

	_, err := Client{Endpoint: server.URL, Key: "k"}.Complete(context.Background(), "s", "u")
	if err == nil || !strings.Contains(err.Error(), "empty answer") {
		t.Fatalf("err = %v, want an empty-answer error", err)
	}
}

func TestFromEnvNeedsTheKeyAndRefusesCleartextOffLoopback(t *testing.T) {
	env := func(values map[string]string) func(string) string {
		return func(k string) string { return values[k] }
	}
	if _, err := FromEnv(env(nil)); err == nil {
		t.Error("no key: want an error")
	}
	if _, err := FromEnv(env(map[string]string{"OPENROUTER_API_KEY": "k", envEndpoint: "http://example.com/x"})); err == nil {
		t.Error("http to a remote host: want an error")
	}
	client, err := FromEnv(env(map[string]string{"OPENROUTER_API_KEY": "k", envEndpoint: "http://127.0.0.1:9/x"}))
	if err != nil || client.Endpoint != "http://127.0.0.1:9/x" {
		t.Errorf("loopback override = %+v, %v", client, err)
	}
	client, _ = FromEnv(env(map[string]string{"OPENROUTER_API_KEY": "k"}))
	if client.Endpoint != DefaultEndpoint {
		t.Errorf("Endpoint = %q, want the default", client.Endpoint)
	}
}

func toJSON(v any) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}
