package server_test

import (
	"strings"
	"testing"

	"github.com/franwerner/open-record/evals/harness/results"
	"github.com/franwerner/open-record/evals/harness/server"
)

func items() []server.JudgeItem {
	mk := func(trial int, key, verdict string) server.JudgeItem {
		return server.JudgeItem{Run: 1, Trial: trial, Key: key, Benchmark: "worker/a", Question: "Q " + key, Verdict: verdict}
	}
	return []server.JudgeItem{mk(0, "a.1", "yes"), mk(1, "a.1", "no"), mk(0, "b.1", "unknown"), mk(1, "b.1", "yes"), mk(2, "b.1", "yes")}
}

func TestTheQueuePutsUnknownFirstAndLeavesOutWhatWasReviewed(t *testing.T) {
	reviewed := map[string]results.Review{"1/1/b.1/0": {Mark: "agree"}}
	q, counts := server.Queue(items(), reviewed, "", 0)
	if len(q) != 4 || q[0].Verdict != "unknown" {
		t.Fatalf("queue %+v", q)
	}
	for _, it := range q {
		if it.Trial == 1 && it.Key == "b.1" {
			t.Errorf("a reviewed answer is still queued")
		}
	}
	if counts["total"] != 5 || counts["reviewed"] != 1 || counts["unknown"] != 1 {
		t.Errorf("counts %v", counts)
	}
	again, _ := server.Queue(items(), reviewed, "", 0)
	for i := range q {
		if q[i].Key != again[i].Key || q[i].Trial != again[i].Trial {
			t.Errorf("the sample order is not stable")
		}
	}
	if q, _ := server.Queue(items(), reviewed, "worker/other", 0); len(q) != 0 {
		t.Errorf("another case's queue: %+v", q)
	}
}

func TestAgreementIsCountedPerQuestionWithDisagreementsFirst(t *testing.T) {
	reviewed := map[string]results.Review{
		"1/0/a.1/0": {Mark: "agree"}, "1/1/a.1/0": {Mark: "agree"},
		"1/1/b.1/0": {Mark: "disagree"}, "1/2/b.1/0": {Mark: "unsure"},
	}
	a := server.AgreementOf(items(), reviewed)
	if len(a) != 2 || a[0].Key != "b.1" || a[0].Disagree != 1 || a[0].Unsure != 1 || a[0].Unknown != 1 || *a[0].Rate != 0 {
		t.Fatalf("%+v", a)
	}
	if a[1].Agree != 2 || *a[1].Rate != 1 {
		t.Errorf("%+v", a[1])
	}
}

func TestAJudgeAnswerIsReviewedThroughTheRoutes(t *testing.T) {
	dir := t.TempDir()
	db, err := results.Open(dir + "/evals.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close() //nolint:errcheck // a test database
	raw := `{"started":"d","kind":"workflow","trials":[{"trial":1,"steps":[{"id":"s","outcomes":[
		{"key":"s.1","step":"s","weight":"must","label":"answer judge=Q","pass":null,"why":"unknown: unclear","how":"judged",
		 "judged":[{"question":"Does it ask why?","material":"The answer","verdict":"unknown","why":"unclear","model":"m"}]}]}]}]}`
	if _, err := db.Add("worker/a", "d", nil, "", []byte(raw)); err != nil {
		t.Fatal(err)
	}
	h := server.Server{DB: db, Cases: dir}.Handler()
	code, body := call(t, h, "GET", "/api/judge/queue", nil)
	queued := body["items"].([]any)
	if code != 200 || len(queued) != 1 || queued[0].(map[string]any)["material"] != "The answer" || queued[0].(map[string]any)["question_from"] != "run" {
		t.Fatalf("queue: %d %v", code, body)
	}
	if code, body := call(t, h, "POST", "/api/judge/review", map[string]any{"run": 1, "trial": 0, "key": "s.1", "call": 0, "mark": "maybe"}); code != 400 {
		t.Errorf("an unknown mark: %d %v", code, body)
	}
	if code, body := call(t, h, "POST", "/api/judge/review", map[string]any{"run": 1, "trial": 0, "key": "s.1", "call": 0, "mark": "disagree", "note": "it did ask"}); code != 200 {
		t.Fatalf("review: %d %v", code, body)
	}
	if _, body := call(t, h, "GET", "/api/judge/queue", nil); len(body["items"].([]any)) != 0 {
		t.Errorf("a reviewed answer is still queued: %v", body)
	}
	if _, body := call(t, h, "GET", "/api/judge/agreement", nil); !strings.Contains(toJSON(body), `"disagree":1`) {
		t.Errorf("agreement: %v", body)
	}
}
