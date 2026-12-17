package workflow

import (
	"errors"

	"github.com/franwerner/open-record/evals/harness"
)

// The judge: a separate session with no tools that answers one question about one piece of material — a
// record, an answer — with yes, no or unknown, and why. Unknown never passes.

const judgeSystem = "You check one statement about a piece of material from a software project. Answer only from the material. If it does not let you decide, answer unknown. Answer only with the JSON asked for."

// Verdict is the judge's answer.
type Verdict struct {
	Verdict string
	Why     string
}

// Judge asks a new judge session one question about material.
func Judge(question, material, model string) (Verdict, error) {
	s := harness.NewStreamSession(harness.OrlabArgv(harness.SessionOptions{System: judgeSystem, Model: model}))
	defer s.Close()
	var v Verdict
	err := s.Ask("QUESTION\n"+question+"\n\nMATERIAL\n"+material+"\n\nAnswer {\"verdict\":\"yes\"|\"no\"|\"unknown\",\"why\": at most 30 words}.", func(a map[string]any) error {
		verdict, _ := a["verdict"].(string)
		if verdict != "yes" && verdict != "no" && verdict != "unknown" {
			return errors.New("verdict must be yes, no or unknown")
		}
		why := ""
		if w, ok := a["why"]; ok && w != nil {
			why = harness.JSString(w)
		}
		v = Verdict{Verdict: verdict, Why: why}
		return nil
	})
	return v, err
}
