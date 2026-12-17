package harness_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/franwerner/open-record/evals/harness"
	"github.com/franwerner/open-record/evals/harness/fakeclaude"
)

func fake(t *testing.T, answers ...string) *harness.StreamSession {
	t.Helper()
	fakeclaude.Answers(t, answers...)
	return harness.NewStreamSession(fakeclaude.Argv())
}

func TestAskReturnsWhatOkMakesOfTheAnswer(t *testing.T) {
	s := fake(t, `Here: {"pick":[2,1,2]} done`, `{"records":[]}`)
	var pick, records any
	if err := s.Ask("first", func(a map[string]any) error { pick = a["pick"]; return nil }); err != nil {
		t.Fatal(err)
	}
	if err := s.Ask("second", func(a map[string]any) error { records = a["records"]; return nil }); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(pick, []any{2.0, 1.0, 2.0}) || !reflect.DeepEqual(records, []any{}) {
		t.Errorf("pick %v, records %v", pick, records)
	}
	if s.Tokens != (harness.Tokens{30, 200, 14}) {
		t.Errorf("tokens %v", s.Tokens)
	}
	if s.Close() < 0 {
		t.Error("negative duration")
	}
}

func TestAnUnusableAnswerIsAskedAgain(t *testing.T) {
	s := fake(t, "no json", `{"n":0}`, `{"n":5}`)
	var n float64
	err := s.Ask("step", func(a map[string]any) error {
		n, _ = a["n"].(float64)
		if n < 1 {
			return errorf("n must be positive")
		}
		return nil
	})
	s.Close()
	if err != nil || n != 5 {
		t.Fatalf("n %v, err %v", n, err)
	}

	u := fake(t, "a", "b", "c", `{"n":1}`)
	err = u.Ask("step", func(map[string]any) error { return nil })
	u.Close()
	if err == nil || !strings.Contains(err.Error(), "invalid answer: c") {
		t.Fatalf("err %v", err)
	}
}

func TestAnErrorResultFailsTheTurn(t *testing.T) {
	s := fake(t, "!error")
	defer s.Close()
	if err := s.Ask("step", func(map[string]any) error { return nil }); err == nil || !strings.Contains(err.Error(), "usage limit") {
		t.Fatalf("err %v", err)
	}
}

func TestASessionThatEndsBeforeAnsweringFailsTheTurn(t *testing.T) {
	fakeclaude.Exit(t)
	s := harness.NewStreamSession(fakeclaude.Argv())
	defer s.Close()
	if err := s.Ask("step", func(map[string]any) error { return nil }); err == nil || !strings.Contains(err.Error(), "session ended") {
		t.Fatalf("err %v", err)
	}
}

func TestTheSessionRunsAsOrlabWithNothingOfItsOwn(t *testing.T) {
	argv := harness.OrlabArgv(harness.SessionOptions{System: "Answer only JSON, don't explain.", Model: "claude-sonnet-5-5"})
	if !reflect.DeepEqual(argv[:6], []string{"sudo", "-n", "-iu", "orlab", "bash", "-lc"}) {
		t.Errorf("%v", argv[:6])
	}
	cmd := argv[6]
	for _, flag := range []string{"--tools ''", "--strict-mcp-config", "--setting-sources ''", "--no-session-persistence", "--model claude-sonnet-5-5"} {
		if !strings.Contains(cmd, flag) {
			t.Errorf("no %s in %s", flag, cmd)
		}
	}
	if !strings.Contains(cmd, harness.Quote("Answer only JSON, don't explain.")) {
		t.Error("the system prompt is not quoted in")
	}
	if harness.Quote("don't") != `'don'\''t'` {
		t.Errorf("%s", harness.Quote("don't"))
	}
}

type msgError string

func (e msgError) Error() string { return string(e) }

func errorf(s string) error { return msgError(s) }
