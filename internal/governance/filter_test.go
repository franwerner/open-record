package governance

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/franwerner/open-record/internal/finding"
)

// fakeFilter answers each call with the next answer of its script for that
// call's first record, or discards every record whose title says "unrelated".
type fakeFilter struct {
	mu      sync.Mutex
	users   []string
	answers map[string][]string // first record path of a batch -> answers, in order
	err     error
}

func (f *fakeFilter) Complete(system, user string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.users = append(f.users, user)
	if f.err != nil {
		return "", f.err
	}
	first := regexp.MustCompile(`(?m)^1\. (\S+) \|`).FindStringSubmatch(user)
	if first != nil {
		if script := f.answers[first[1]]; len(script) > 0 {
			f.answers[first[1]] = script[1:]
			return script[0], nil
		}
	}
	var discard []string
	for _, line := range regexp.MustCompile(`(?m)^(\d+)\. .*\| unrelated \|`).FindAllStringSubmatch(user, -1) {
		discard = append(discard, line[1])
	}
	return `{"discard": [` + strings.Join(discard, ", ") + `]}`, nil
}

func (*fakeFilter) Model() string { return "fake/filter-1" }

func records(n int, unrelated ...int) []FilterRecord {
	skip := map[int]bool{}
	for _, i := range unrelated {
		skip[i] = true
	}
	out := make([]FilterRecord, n)
	for i := range out {
		title := "related"
		if skip[i] {
			title = "unrelated"
		}
		out[i] = FilterRecord{Path: fmt.Sprintf("decisions/api/data/r%04d.md", i), Title: title, Description: "d"}
	}
	return out
}

func paths(rs []FilterRecord) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.Path
	}
	return out
}

func TestFilterRecords_keepsEveryRecordItDoesNotDiscardInOrder(t *testing.T) {
	f := &fakeFilter{}
	kept, discarded, err := filterRecords(f, FilterTask{Context: "add a refund limit"}, records(5, 1, 3))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(paths(kept), ","); got != "decisions/api/data/r0000.md,decisions/api/data/r0002.md,decisions/api/data/r0004.md" {
		t.Errorf("kept = %s", got)
	}
	if got := strings.Join(paths(discarded), ","); got != "decisions/api/data/r0001.md,decisions/api/data/r0003.md" {
		t.Errorf("discarded = %s", got)
	}
}

func TestFilterRecords_sendsAtMost300RecordsPerCallNumberedFromOne(t *testing.T) {
	f := &fakeFilter{}
	kept, discarded, err := filterRecords(f, FilterTask{Context: "c"}, records(650, 0, 300, 649))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.users) != 3 {
		t.Fatalf("calls = %d, want 3 (300, 300, 50)", len(f.users))
	}
	sizes := map[int]bool{}
	for _, user := range f.users {
		lines := regexp.MustCompile(`(?m)^\d+\. `).FindAllString(user, -1)
		sizes[len(lines)] = true
		if !strings.Contains(user, "\n1. ") {
			t.Errorf("a batch does not start at 1:\n%.200s", user)
		}
	}
	if !sizes[300] || !sizes[50] || len(sizes) != 2 {
		t.Errorf("batch sizes = %v, want 300 and 50", sizes)
	}
	if len(kept) != 647 || len(discarded) != 3 {
		t.Errorf("kept %d, discarded %d; want 647 and 3", len(kept), len(discarded))
	}
}

func TestFilterRecords_promptCarriesTheTaskAndEachRecordsPathTitleAndDescription(t *testing.T) {
	f := &fakeFilter{}
	task := FilterTask{Context: "record chargebacks", Files: []string{"src/payments/a.go"}, Questions: []string{"how refunds are limited"}}
	if _, _, err := filterRecords(f, task, []FilterRecord{{Path: "decisions/payments/data/x.md", Title: "X", Description: "Does x."}}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Change: record chargebacks", "Files: src/payments/a.go", "- how refunds are limited", "1. decisions/payments/data/x.md | X | Does x."} {
		if !strings.Contains(f.users[0], want) {
			t.Errorf("prompt lacks %q:\n%s", want, f.users[0])
		}
	}
}

func TestFilterRecords_triesAnInvalidAnswerOnceMore(t *testing.T) {
	first := "decisions/api/data/r0000.md"
	f := &fakeFilter{answers: map[string][]string{first: {"I would discard the second one.", `{"discard": [2]}`}}}
	kept, discarded, err := filterRecords(f, FilterTask{Context: "c"}, records(3))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.users) != 2 || len(kept) != 2 || len(discarded) != 1 || discarded[0].Path != "decisions/api/data/r0001.md" {
		t.Errorf("calls %d, kept %v, discarded %v", len(f.users), paths(kept), paths(discarded))
	}
}

func TestFilterRecords_failsWhenTheAnswerStaysInvalid(t *testing.T) {
	first := "decisions/api/data/r0000.md"
	for name, answer := range map[string]string{
		"no JSON":      "nothing to discard",
		"out of range": `{"discard": [4]}`,
		"no list":      `{"keep": [1]}`,
	} {
		f := &fakeFilter{answers: map[string][]string{first: {answer, answer}}}
		_, _, err := filterRecords(f, FilterTask{Context: "c"}, records(3))
		var found finding.Finding
		if !errors.As(err, &found) || found.Code != finding.CodeFilterUnavailable {
			t.Errorf("%s: err = %v, want %s", name, err, finding.CodeFilterUnavailable)
		}
	}
}

func TestFilterRecords_reportsAnUnreachableModelAsFilterUnavailable(t *testing.T) {
	f := &fakeFilter{err: errors.New("dial tcp: connection refused")}
	_, _, err := filterRecords(f, FilterTask{Context: "c"}, records(2))
	var found finding.Finding
	if !errors.As(err, &found) || found.Code != finding.CodeFilterUnavailable || !strings.Contains(found.Message, "connection refused") {
		t.Fatalf("err = %v, want %s carrying the cause", err, finding.CodeFilterUnavailable)
	}
}
