package harness

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"
)

// A Claude Code session a flow talks to, turn by turn, as the lab user orlab: `claude -p` with no tools,
// MCP servers, settings or history, in an empty directory of orlab's home, over stream-json. The same
// session the measurements under implementar/datos-*/ ran by hand (their lib.py).

// Tokens is [new input (uncached plus cache writes), cached input read, output], summed over every turn.
type Tokens [3]float64

var safe = regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./-]+$`)

// Quote is POSIX shell single-quoting, as Python's shlex.quote.
func Quote(s string) string {
	if safe.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// OrlabArgv is the command that starts the session: sudo as orlab, a login shell, `claude -p`.
func OrlabArgv(o SessionOptions) []string {
	claude := strings.Join([]string{
		"claude -p --model", Quote(o.Model),
		"--tools '' --strict-mcp-config --setting-sources '' --no-session-persistence",
		"--system-prompt", Quote(o.System),
		"--input-format stream-json --output-format stream-json --verbose",
	}, " ")
	return []string{"sudo", "-n", "-iu", "orlab", "bash", "-lc", "mkdir -p ~/bench-empty && cd ~/bench-empty && exec " + claude}
}

// TurnTimeout is how long a turn may take before it fails.
var TurnTimeout = 5 * time.Minute

// Turn is one exchange of the transcript: the characters sent and the answer received.
type Turn struct {
	Sent   int    `json:"sent"`
	Answer string `json:"answer"`
}

// StreamSession is one session process.
type StreamSession struct {
	Tokens Tokens
	// Turns is the session's transcript, kept with the run's raw results to read when a grade looks wrong.
	Turns   []Turn
	started time.Time
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	lines   chan string
	exited  chan struct{}
	closed  chan struct{}
	once    sync.Once
}

// NewStreamSession starts argv; tests pass a fake `claude` here, flows use OrlabArgv. A process that cannot
// start is a session that ends at its first turn.
func NewStreamSession(argv []string) *StreamSession {
	s := &StreamSession{
		Turns: []Turn{}, started: time.Now(), lines: make(chan string), exited: make(chan struct{}), closed: make(chan struct{}),
		stdin: nopWriteCloser{},
	}
	s.cmd = exec.Command(argv[0], argv[1:]...) //nolint:gosec // G204: the session's command, built by OrlabArgv or a test
	stdin, err := s.cmd.StdinPipe()
	if err != nil {
		s.dead()
		return s
	}
	// The answers come through a pipe of our own, so Wait never closes it before every line was read.
	r, w, err := os.Pipe()
	if err != nil {
		s.dead()
		return s
	}
	s.cmd.Stdout = w
	if err := s.cmd.Start(); err != nil {
		_ = r.Close() //nolint:errcheck // the session never started
		_ = w.Close() //nolint:errcheck // the session never started
		s.dead()
		return s
	}
	_ = w.Close() //nolint:errcheck // the child holds its own end
	s.stdin = stdin
	go func() {
		defer r.Close() //nolint:errcheck // a read-only pipe; its close error changes nothing
		defer close(s.lines)
		br := bufio.NewReader(r)
		for {
			line, err := br.ReadString('\n')
			if line != "" {
				select {
				case s.lines <- strings.TrimRight(line, "\r\n"):
				case <-s.closed:
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()
	go func() {
		_ = s.cmd.Wait() //nolint:errcheck // a session ending badly shows as a turn that fails
		close(s.exited)
	}()
	return s
}

func (s *StreamSession) dead() {
	close(s.lines)
	close(s.exited)
}

type nopWriteCloser struct{}

func (nopWriteCloser) Write(p []byte) (int, error) { return len(p), nil }
func (nopWriteCloser) Close() error                { return nil }

func (s *StreamSession) turn(text string) (string, error) {
	msg, err := marshal(map[string]any{"type": "user", "message": map[string]any{"role": "user", "content": text}})
	if err != nil {
		return "", err
	}
	_, _ = s.stdin.Write(append(msg, '\n')) //nolint:errcheck // a closed session shows as a turn that ends
	timer := time.NewTimer(TurnTimeout)
	defer timer.Stop()
	for {
		select {
		case <-timer.C:
			return "", fmt.Errorf("no answer in %d s", int(TurnTimeout/time.Second))
		case line, ok := <-s.lines:
			if !ok {
				return "", errors.New("session ended")
			}
			var d map[string]any
			if json.Unmarshal([]byte(line), &d) != nil || d["type"] != "result" {
				continue
			}
			if isErr, _ := d["is_error"].(bool); isErr {
				r, present := d["result"]
				if !present {
					return "", errors.New(Undefined)
				}
				return "", errors.New(JSString(r))
			}
			u, _ := d["usage"].(map[string]any)
			s.Tokens[0] += num(u["input_tokens"]) + num(u["cache_creation_input_tokens"])
			s.Tokens[1] += num(u["cache_read_input_tokens"])
			s.Tokens[2] += num(u["output_tokens"])
			if r, ok := d["result"]; ok && r != nil {
				return JSString(r), nil
			}
			return "", nil
		}
	}
}

func num(v any) float64 {
	f, _ := v.(float64)
	return f
}

// Ask is Session.Ask.
func (s *StreamSession) Ask(text string, ok func(answer map[string]any) error) error {
	u := text
	last := ""
	for range 3 {
		answer, err := s.turn(u)
		if err != nil {
			return err
		}
		last = answer
		s.Turns = append(s.Turns, Turn{Sent: len(utf16.Encode([]rune(u))), Answer: last})
		why := use(last, ok)
		if why == "" {
			return nil
		}
		u = fmt.Sprintf("That answer cannot be used: %s. Do the same step again and answer only with the JSON it asks for.", why)
	}
	return errors.New("invalid answer: " + Head(last, 200))
}

// use hands ok the JSON object of an answer. It returns why the answer cannot be used, as String(error)
// says it in JavaScript, or "" when it was used.
func use(answer string, ok func(map[string]any) error) string {
	a := strings.Index(answer, "{")
	b := strings.LastIndex(answer, "}")
	if a < 0 || b < a {
		return "Error: no JSON object in the answer"
	}
	var v map[string]any
	if err := json.Unmarshal([]byte(answer[a:b+1]), &v); err != nil {
		return "SyntaxError: " + err.Error()
	}
	if err := ok(v); err != nil {
		return "Error: " + err.Error()
	}
	return ""
}

// Close ends the session and returns how long it lasted, in whole seconds.
func (s *StreamSession) Close() int {
	s.once.Do(func() {
		close(s.closed)
		_ = s.stdin.Close() //nolint:errcheck // ending a session that may have ended already
		select {
		case <-s.exited:
		default:
			_ = s.cmd.Process.Signal(syscall.SIGTERM) //nolint:errcheck // it may have exited in between; sudo passes it on
			<-s.exited
		}
	})
	return int(Round(time.Since(s.started).Seconds()))
}
