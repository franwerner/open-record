// Package claudesession runs a Claude Code session of its own: no tools, no
// MCP servers, no settings, no memory files and no hooks, so the model reads
// only what its caller sends. One process is one session; each Ask is one
// turn of it, and what earlier turns said is still there.
//
// It decides nothing: what to ask and how to read the answer belong to the
// feature that calls it. It runs with the login Claude Code already has.
package claudesession

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Model is the model every session runs.
const Model = "claude-sonnet-5-5"

// command is the Claude Code executable, looked up in PATH.
const command = "claude"

// turnTimeout bounds one answer. The slowest measured session, three turns
// over 500 records, took 97 s.
const turnTimeout = 5 * time.Minute

// Launcher opens sessions.
type Launcher struct{}

// Session is one open session.
type Session struct {
	process *exec.Cmd
	stdin   io.WriteCloser
	stdout  *bufio.Reader
	stderr  *bytes.Buffer
	dir     string
	timeout time.Duration
	closed  bool
}

// Open starts a session with system as its whole system prompt, in an empty
// directory, so no project's instructions are read. Nothing of it is saved.
func (Launcher) Open(system string) (*Session, error) {
	path, err := exec.LookPath(command)
	if err != nil {
		return nil, errors.New("Claude Code is not installed: no claude in PATH") //nolint:staticcheck // ST1005: a product name
	}
	dir, err := os.MkdirTemp("", "openrecord-reviewer-")
	if err != nil {
		return nil, err
	}
	process := exec.Command(path, "-p", //nolint:gosec // G204: the claude executable, with fixed flags
		"--model", Model,
		"--tools", "",
		"--strict-mcp-config",
		"--setting-sources", "",
		"--no-session-persistence",
		"--system-prompt", system,
		"--input-format", "stream-json",
		"--output-format", "stream-json",
		"--verbose",
	)
	process.Dir = dir
	process.Env = environment(os.Environ())
	stderr := &bytes.Buffer{}
	process.Stderr = stderr
	// A child of Claude Code that outlives it must not keep Wait blocked.
	process.WaitDelay = 5 * time.Second
	session := &Session{process: process, stderr: stderr, dir: dir, timeout: turnTimeout}
	if session.stdin, err = process.StdinPipe(); err == nil {
		var stdout io.ReadCloser
		if stdout, err = process.StdoutPipe(); err == nil {
			session.stdout = bufio.NewReader(stdout)
			err = process.Start()
		}
	}
	if err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	return session, nil
}

// environment drops what ties a process to the Claude Code session it was
// started from, so the new session is not taken for part of it. What says
// where Claude Code's login and models are stays.
func environment(environ []string) []string {
	out := make([]string, 0, len(environ))
	for _, entry := range environ {
		name, _, _ := strings.Cut(entry, "=")
		inherited := name == "CLAUDECODE" || strings.HasPrefix(name, "CLAUDE_CODE_")
		access := name == "CLAUDE_CODE_OAUTH_TOKEN" || strings.HasPrefix(name, "CLAUDE_CODE_USE_") || strings.HasPrefix(name, "CLAUDE_CODE_SKIP_")
		if !inherited || access {
			out = append(out, entry)
		}
	}
	return out
}

// Ask sends prompt as the session's next turn and returns the answer. A turn
// that fails, or takes longer than the limit, ends the session.
func (s *Session) Ask(prompt string) (string, error) {
	if s.closed {
		return "", errors.New("the session is closed")
	}
	message, err := json.Marshal(map[string]any{
		"type":    "user",
		"message": map[string]string{"role": "user", "content": prompt},
	})
	if err != nil {
		return "", err
	}
	type reply struct {
		text string
		err  error
	}
	done := make(chan reply, 1)
	go func() {
		if _, err := s.stdin.Write(append(message, '\n')); err != nil {
			// The process ended: what it printed says why.
			if text, readErr := s.result(); readErr != nil {
				done <- reply{"", readErr}
			} else {
				done <- reply{text, nil}
			}
			return
		}
		text, err := s.result()
		done <- reply{text, err}
	}()
	timer := time.NewTimer(s.timeout)
	defer timer.Stop()
	select {
	case got := <-done:
		if got.err != nil {
			s.stop()
			if detail := strings.TrimSpace(s.stderr.String()); detail != "" {
				return "", fmt.Errorf("%w: %.300s", got.err, detail)
			}
		}
		return got.text, got.err
	case <-timer.C:
		s.stop()
		return "", fmt.Errorf("no answer in %s", s.timeout)
	}
}

// result reads the session's output up to the event that ends a turn.
func (s *Session) result() (string, error) {
	for {
		line, err := s.stdout.ReadBytes('\n')
		var event struct {
			Type    string `json:"type"`
			Result  string `json:"result"`
			IsError bool   `json:"is_error"`
		}
		if json.Unmarshal(line, &event) == nil && event.Type == "result" {
			if event.IsError {
				return "", fmt.Errorf("the session failed: %.300s", event.Result)
			}
			return event.Result, nil
		}
		if err != nil {
			return "", errors.New("the session ended without an answer")
		}
	}
}

// Close ends the session and removes its directory.
func (s *Session) Close() { s.stop() }

func (s *Session) stop() {
	if s.closed {
		return
	}
	s.closed = true
	_ = s.stdin.Close()
	_ = s.process.Process.Kill()
	_ = s.process.Wait()
	_ = os.RemoveAll(s.dir)
}
