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
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Model is the model every session runs.
const Model = "claude-sonnet-5-5"

// command is the Claude Code executable, looked up in PATH.
const command = "claude"

// turnTimeout bounds one answer and sessionTimeout the whole session, which
// stays under the 10 minutes an agent's shell command can be given. The
// slowest measured session, three turns over 500 records, took 97 s.
const (
	turnTimeout    = 5 * time.Minute
	sessionTimeout = 9 * time.Minute
)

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
	// deadline is when the whole session has to be done.
	deadline time.Time
	signals  chan os.Signal
	// done is closed once the session is over, however it ended.
	done chan struct{}
	end  sync.Once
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
	session := &Session{process: process, stderr: stderr, dir: dir, timeout: turnTimeout, deadline: time.Now().Add(sessionTimeout), signals: make(chan os.Signal, 1), done: make(chan struct{})}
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
	// Interrupting openrecord would otherwise end it without closing the
	// session, leaving its process and directory behind.
	signal.Notify(session.signals, os.Interrupt, syscall.SIGTERM)
	go func() {
		select {
		case <-session.signals:
			session.stop()
		case <-session.done:
		}
	}()
	return session, nil
}

// accessVariables are the prefixes of the Claude Code variables that say
// where its login and models are and how to start, not how a session behaves.
var accessVariables = []string{
	"CLAUDE_CONFIG_DIR", "CLAUDE_CODE_OAUTH_TOKEN", "CLAUDE_CODE_USE_", "CLAUDE_CODE_SKIP_",
	"CLAUDE_CODE_CLIENT_", "CLAUDE_CODE_GIT_BASH_PATH",
}

// environment drops what ties a process to the Claude Code session it was
// started from, so the new session is not taken for part of it. What says
// where Claude Code's login and models are stays.
func environment(environ []string) []string {
	out := make([]string, 0, len(environ))
	for _, entry := range environ {
		name, _, _ := strings.Cut(entry, "=")
		inherited := name == "CLAUDECODE" || name == "AI_AGENT" || strings.HasPrefix(name, "CLAUDE_")
		access := false
		for _, kept := range accessVariables {
			access = access || strings.HasPrefix(name, kept)
		}
		if !inherited || access {
			out = append(out, entry)
		}
	}
	return out
}

// Ask sends prompt as the session's next turn and returns the answer. A turn
// that fails, or takes longer than the limit, ends the session.
func (s *Session) Ask(prompt string) (string, error) {
	select {
	case <-s.done:
		return "", errors.New("the session is closed")
	default:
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
	answered := make(chan reply, 1)
	go func() {
		if _, err := s.stdin.Write(append(message, '\n')); err != nil {
			// The process ended: what it printed says why.
			if text, readErr := s.result(); readErr != nil {
				answered <- reply{"", readErr}
			} else {
				answered <- reply{text, nil}
			}
			return
		}
		text, err := s.result()
		answered <- reply{text, err}
	}()
	limit := min(s.timeout, time.Until(s.deadline))
	timer := time.NewTimer(limit)
	defer timer.Stop()
	select {
	case <-s.done:
		return "", errors.New("interrupted")
	case got := <-answered:
		if got.err != nil {
			s.stop()
			if detail := strings.TrimSpace(s.stderr.String()); detail != "" {
				return "", fmt.Errorf("%w: %.300s", got.err, detail)
			}
		}
		return got.text, got.err
	case <-timer.C:
		s.stop()
		return "", fmt.Errorf("no answer in %s", limit.Round(time.Millisecond))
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
	s.end.Do(func() {
		signal.Stop(s.signals)
		_ = s.stdin.Close()
		_ = s.process.Process.Kill()
		_ = s.process.Wait()
		_ = os.RemoveAll(s.dir)
		close(s.done)
	})
}
