// Command claudestub stands in for the `claude` executable in end-to-end
// tests of `impact --for-review`: it answers each turn of the reviewer
// session from the titles of the rules it is shown. CLAUDESTUB_DISCARD and
// CLAUDESTUB_NO name titles, one per line, it discards in the first step or
// puts in no group later; CLAUDESTUB_RELATED, titles it calls related;
// CLAUDESTUB_RAW, when set, is its answer to everything; CLAUDESTUB_ERROR, a
// failed session's message; CLAUDESTUB_HANG, a file it writes its process id to
// before never answering. It writes its arguments to CLAUDESTUB_ARGS.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var rule = regexp.MustCompile(`(?m)^(?:===== (\d+)\. (.*)|(\d+)\. \S+ \| ([^|]*) \|.*)$`)

func titles(name string) map[string]bool {
	out := map[string]bool{}
	for _, title := range strings.Split(os.Getenv(name), "\n") {
		if title != "" {
			out[title] = true
		}
	}
	return out
}

func answer(prompt string) string {
	if raw := os.Getenv("CLAUDESTUB_RAW"); raw != "" {
		return raw
	}
	discard, no, related := titles("CLAUDESTUB_DISCARD"), titles("CLAUDESTUB_NO"), titles("CLAUDESTUB_RELATED")
	var numbers, rules []string
	for _, match := range rule.FindAllStringSubmatch(prompt, -1) {
		number, title := match[1]+match[3], strings.TrimSpace(match[2]+match[4])
		if discard[title] {
			numbers = append(numbers, number)
		}
		group := "governs"
		switch {
		case no[title]:
			group = "no"
		case related[title]:
			group = "related"
		}
		rules = append(rules, fmt.Sprintf(`{"n": %s, "code": "follow it", "group": %q}`, number, group))
	}
	if strings.Contains(prompt, "STEP 1.") {
		return `{"discard": [` + strings.Join(numbers, ", ") + `]}`
	}
	return `{"rules": [` + strings.Join(rules, ", ") + `]}`
}

func main() {
	if path := os.Getenv("CLAUDESTUB_ARGS"); path != "" {
		if err := os.WriteFile(path, []byte(strings.Join(os.Args[1:], "\n")), 0o600); err != nil { //nolint:gosec // G703: the path the test chose
			panic(err)
		}
	}
	if path := os.Getenv("CLAUDESTUB_HANG"); path != "" {
		if err := os.WriteFile(path, []byte(strconv.Itoa(os.Getpid())), 0o600); err != nil { //nolint:gosec // G703: the path the test chose
			panic(err)
		}
		time.Sleep(time.Minute)
		return
	}
	in := bufio.NewReader(os.Stdin)
	for {
		line, err := in.ReadBytes('\n')
		if err != nil {
			return
		}
		var turn struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		}
		if err := json.Unmarshal(line, &turn); err != nil {
			panic(err)
		}
		event := map[string]any{"type": "result", "is_error": false, "result": answer(turn.Message.Content)}
		if message := os.Getenv("CLAUDESTUB_ERROR"); message != "" {
			event = map[string]any{"type": "result", "is_error": true, "result": message}
		}
		_ = json.NewEncoder(os.Stdout).Encode(map[string]any{"type": "system"})
		_ = json.NewEncoder(os.Stdout).Encode(event)
	}
}
