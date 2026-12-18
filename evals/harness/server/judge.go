package server

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/franwerner/open-record/evals/harness"
	"github.com/franwerner/open-record/evals/harness/results"
	"github.com/franwerner/open-record/evals/harness/workflow"
)

// Reviewing the judge: every answer the judge gave in a stored run is an item; the person marks it agree,
// disagree or unsure. The queue puts every unknown first, then a stable sample of yes and no; the agreement
// per question says which question the judge gets wrong, so it can be rewritten.

// JudgeItem is one answer of the judge to review.
type JudgeItem struct {
	Run       int64  `json:"run"`
	Trial     int    `json:"trial"`
	Key       string `json:"key"`
	Call      int    `json:"call"`
	Benchmark string `json:"benchmark"`
	Date      string `json:"date"`
	Step      string `json:"step"`
	Label     string `json:"label"`
	Question  string `json:"question"`
	// QuestionFrom says where the question comes from: "run" (the judge's call, as asked), "case" (the case
	// file as it is now, for runs before calls were kept) or "label" (the check's short label, when the case
	// file no longer has that check).
	QuestionFrom string `json:"question_from"`
	// Material is what the judge read; MaterialKept is false for runs recorded before it was kept
	// (2026-12-18), whose trial the UI opens instead.
	Material     string          `json:"material,omitempty"`
	MaterialKept bool            `json:"material_kept"`
	Verdict      string          `json:"verdict"`
	Why          string          `json:"why"`
	Model        string          `json:"model,omitempty"`
	Review       *results.Review `json:"review,omitempty"`
}

func (i JudgeItem) id() string { return fmt.Sprintf("%d/%d/%s/%d", i.Run, i.Trial, i.Key, i.Call) }

// judgeCache keeps each run's judge items: raw results never change once stored.
type judgeCache struct {
	mu   sync.Mutex
	runs map[int64][]JudgeItem
}

var verdictWhy = regexp.MustCompile(`^(yes|no|unknown): (.*)$`)

// judgeItems lists the judge's answers of every stored run with raw results, in run order.
func (s Server) judgeItems() ([]JudgeItem, error) {
	runs, err := s.DB.Runs("")
	if err != nil {
		return nil, err
	}
	s.judges.mu.Lock()
	defer s.judges.mu.Unlock()
	if s.judges.runs == nil {
		s.judges.runs = map[int64][]JudgeItem{}
	}
	var out []JudgeItem
	questions := map[string]map[string]string{} // benchmark → key → the judge question in the case file now
	for _, run := range runs {
		items, ok := s.judges.runs[run.ID]
		if !ok {
			if questions[run.Benchmark] == nil {
				questions[run.Benchmark] = s.caseQuestions(run.Benchmark)
			}
			items, err = s.itemsOf(run, questions[run.Benchmark])
			if err != nil {
				return nil, err
			}
			s.judges.runs[run.ID] = items
		}
		out = append(out, items...)
	}
	return out, nil
}

// caseQuestions maps each judged check of a case file, as it is now, to its question.
func (s Server) caseQuestions(benchmark string) map[string]string {
	out := map[string]string{}
	c, err := s.loadCase(splitBenchmark(benchmark))
	if err != nil {
		return out
	}
	var walk func(checks []workflow.Check)
	walk = func(checks []workflow.Check) {
		for _, ch := range checks {
			if ch.Props != nil {
				if q, ok := ch.Props.Get("judge"); ok {
					out[ch.Key] = harness.JSString(q)
				}
			}
			for _, way := range ch.Any {
				walk(way)
			}
		}
	}
	for _, st := range c.Steps {
		walk(st.Expect)
	}
	walk(workflow.FinalChecks(c))
	return out
}

func (s Server) itemsOf(run results.Run, questions map[string]string) ([]JudgeItem, error) {
	raw, err := s.DB.Raw(run.ID)
	if err != nil || raw == nil {
		return nil, err
	}
	trials, err := rawTrials(raw)
	if err != nil {
		return nil, nil //nolint:nilerr // raw results that cannot be read have no judge answers to review
	}
	var out []JudgeItem
	for t, trial := range trials {
		if trial.Invalid != "" {
			continue // an invalid trial measures nothing
		}
		var outcomes []workflow.Outcome
		for _, st := range trial.Steps {
			outcomes = append(outcomes, st.Outcomes...)
		}
		outcomes = append(outcomes, trial.Final...)
		for _, o := range outcomes {
			if o.How != "judged" {
				continue
			}
			base := JudgeItem{Run: run.ID, Trial: t, Key: o.Key, Benchmark: run.Benchmark, Date: run.Date, Step: o.Step, Label: o.Label}
			if len(o.Judged) > 0 {
				for n, c := range o.Judged {
					it := base
					it.Call, it.Question, it.Material, it.MaterialKept, it.Verdict, it.Why, it.Model = n, c.Question, c.Material, true, c.Verdict, c.Why, c.Model
					it.QuestionFrom = "run"
					out = append(out, it)
				}
				continue
			}
			// Recorded before the judge's calls were kept: its verdict and reason open the outcome's why.
			m := verdictWhy.FindStringSubmatch(o.Why)
			if m == nil {
				continue
			}
			it := base
			it.Question, it.QuestionFrom, it.Verdict, it.Why = questions[o.Key], "case", m[1], m[2]
			if it.Question == "" {
				it.Question, it.QuestionFrom = o.Label, "label"
			}
			out = append(out, it)
		}
	}
	return out, nil
}

// sampleOrder is a stable pseudo-random order of an item, the same on every call.
func sampleOrder(id string) uint64 {
	h := sha256.Sum256([]byte(id))
	return binary.BigEndian.Uint64(h[:8])
}

// Queue is the items the person has not reviewed, of one case or all: every unknown first, then yes and no in a
// stable sample order, at most limit.
func Queue(items []JudgeItem, reviewed map[string]results.Review, benchmark string, limit int) ([]JudgeItem, map[string]int) {
	counts := map[string]int{}
	var unknown, rest []JudgeItem
	for _, it := range items {
		if benchmark != "" && it.Benchmark != benchmark {
			continue
		}
		counts["total"]++
		if _, done := reviewed[it.id()]; done {
			counts["reviewed"]++
			continue
		}
		if it.Verdict == "unknown" {
			unknown = append(unknown, it)
		} else {
			rest = append(rest, it)
		}
	}
	counts["unknown"] = len(unknown)
	sort.SliceStable(rest, func(i, j int) bool { return sampleOrder(rest[i].id()) < sampleOrder(rest[j].id()) })
	out := make([]JudgeItem, 0, len(unknown)+len(rest))
	out = append(append(out, unknown...), rest...)
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, counts
}

func (s Server) reviewedMap() (map[string]results.Review, error) {
	list, err := s.DB.Reviews()
	if err != nil {
		return nil, err
	}
	m := map[string]results.Review{}
	for _, r := range list {
		m[fmt.Sprintf("%d/%d/%s/%d", r.Run, r.Trial, r.Key, r.Call)] = r
	}
	return m, nil
}

func (s Server) judgeQueue(w http.ResponseWriter, r *http.Request) {
	items, err := s.judgeItems()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	reviewed, err := s.reviewedMap()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	limit := 50
	if l, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && l > 0 {
		limit = l
	}
	q, counts := Queue(items, reviewed, r.URL.Query().Get("case"), limit)
	if q == nil {
		q = []JudgeItem{}
	}
	writeJSON(w, map[string]any{"items": q, "counts": counts})
}

// review is the person's mark on one item.
type review struct {
	Run   int64  `json:"run"`
	Trial int    `json:"trial"`
	Key   string `json:"key"`
	Call  int    `json:"call"`
	Mark  string `json:"mark"`
	Note  string `json:"note"`
}

func (s Server) judgeReview(w http.ResponseWriter, r *http.Request) {
	var q review
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&q); err != nil {
		writeError(w, http.StatusBadRequest, "the body must be JSON: "+err.Error())
		return
	}
	if q.Mark != "agree" && q.Mark != "disagree" && q.Mark != "unsure" {
		writeError(w, http.StatusBadRequest, "mark is agree, disagree or unsure")
		return
	}
	items, err := s.judgeItems()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	want := fmt.Sprintf("%d/%d/%s/%d", q.Run, q.Trial, q.Key, q.Call)
	for _, it := range items {
		if it.id() != want {
			continue
		}
		rev := results.Review{
			Run: it.Run, Trial: it.Trial, Key: it.Key, Call: it.Call, Benchmark: it.Benchmark, Question: it.Question,
			Judge: it.Verdict, Mark: q.Mark, Note: q.Note, Reviewed: time.Now().UTC().Format(time.RFC3339),
		}
		if err := s.DB.SetReview(rev); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, rev)
		return
	}
	writeError(w, http.StatusNotFound, "no judge answer "+want)
}

// Agreement is how often the person agreed with the judge on one question of one case.
type Agreement struct {
	Benchmark string `json:"benchmark"`
	Key       string `json:"key"`
	Question  string `json:"question"`
	Answers   int    `json:"answers"`
	Unknown   int    `json:"unknown"`
	Agree     int    `json:"agree"`
	Disagree  int    `json:"disagree"`
	Unsure    int    `json:"unsure"`
	// Rate is agree over agree and disagree; nil before either.
	Rate *float64 `json:"rate"`
}

// AgreementOf counts the person's marks per question, the questions with most disagreements first.
func AgreementOf(items []JudgeItem, reviewed map[string]results.Review) []Agreement {
	index := map[string]int{}
	out := []Agreement{}
	for _, it := range items {
		k := it.Benchmark + "\x00" + it.Key + "\x00" + it.Question
		i, ok := index[k]
		if !ok {
			i = len(out)
			index[k] = i
			out = append(out, Agreement{Benchmark: it.Benchmark, Key: it.Key, Question: it.Question})
		}
		a := &out[i]
		a.Answers++
		if it.Verdict == "unknown" {
			a.Unknown++
		}
		switch reviewed[it.id()].Mark {
		case "agree":
			a.Agree++
		case "disagree":
			a.Disagree++
		case "unsure":
			a.Unsure++
		}
	}
	for i := range out {
		if n := out[i].Agree + out[i].Disagree; n > 0 {
			r := float64(out[i].Agree) / float64(n)
			out[i].Rate = &r
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Disagree != out[j].Disagree {
			return out[i].Disagree > out[j].Disagree
		}
		return out[i].Unknown > out[j].Unknown
	})
	return out
}

func (s Server) judgeAgreement(w http.ResponseWriter, _ *http.Request) {
	items, err := s.judgeItems()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	reviewed, err := s.reviewedMap()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]any{"questions": AgreementOf(items, reviewed)})
}
