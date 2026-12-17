// Package fakeclaude is a stand-in for `claude -p --input-format stream-json --output-format stream-json`,
// for tests: the test binary runs itself as the session. Its TestMain calls RunIfAsked first; a test sets
// the environment with Answers or Exit and starts Argv.
package fakeclaude

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

const (
	mode    = "EVALS_FAKE_CLAUDE"
	answers = "EVALS_FAKE_ANSWERS"
)

// RunIfAsked plays the session, then exits, when the test binary was started as one.
func RunIfAsked() {
	switch os.Getenv(mode) {
	case "":
		return
	case "exit":
		os.Exit(0)
	}
	var said []string
	_ = json.Unmarshal([]byte(os.Getenv(answers)), &said) //nolint:errcheck // no answers is a session that answers ""
	turn := 0
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	for {
		line, err := in.ReadString('\n')
		if err != nil {
			break
		}
		var msg struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		}
		_ = json.Unmarshal([]byte(line), &msg) //nolint:errcheck // a test sends only well-formed turns
		text := ""
		if turn < len(said) {
			text = said[turn]
		}
		turn++
		echo := []rune(msg.Message.Content)
		system, _ := json.Marshal(map[string]any{"type": "system", "echo": string(echo[:min(40, len(echo))])})
		fmt.Fprintf(out, "%s\nnot json\n", system)
		if text == "!error" {
			fmt.Fprintln(out, `{"type":"result","is_error":true,"result":"usage limit"}`)
		} else {
			result, _ := json.Marshal(map[string]any{
				"type": "result", "result": text,
				"usage": map[string]int{"input_tokens": 10, "cache_creation_input_tokens": 5, "cache_read_input_tokens": 100, "output_tokens": 7},
			})
			fmt.Fprintf(out, "%s\n", result)
		}
		_ = out.Flush() //nolint:errcheck // a test reading the session sees what arrived
	}
	os.Exit(0)
}

// Answers makes the next session started with Argv answer each turn with the next of these texts; "!error"
// is a result with is_error.
func Answers(t *testing.T, texts ...string) {
	t.Helper()
	b, err := json.Marshal(texts)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(mode, "answers")
	t.Setenv(answers, string(b))
}

// Exit makes the next session started with Argv end before answering.
func Exit(t *testing.T) {
	t.Helper()
	t.Setenv(mode, "exit")
}

// Argv is the command that starts the fake session: the test binary itself.
func Argv() []string { return []string{os.Args[0]} }
