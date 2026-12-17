package harness_test

import (
	"reflect"
	"regexp"
	"sync"
	"testing"
	"time"

	"github.com/franwerner/open-record/evals/harness"
)

func draftReview(t *testing.T) *harness.Benchmark {
	t.Helper()
	b, err := harness.Load("draft-review", harness.Cases())
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestJobsListEveryCaseThroughEveryVariantThatRuns(t *testing.T) {
	all := harness.Jobs(draftReview(t), 2, nil)
	if len(all) != 24*2*2 {
		t.Fatalf("%d jobs", len(all))
	}
	var first [][3]any
	for _, j := range all[:4] {
		first = append(first, [3]any{j.Case.ID, j.Variant.Name, j.Trial})
	}
	want := [][3]any{{"c01", "filter", 1}, {"c01", "filter", 2}, {"c01", "all", 1}, {"c01", "all", 2}}
	if !reflect.DeepEqual(first, want) {
		t.Errorf("%v", first)
	}
	for _, j := range all {
		if j.Variant.HasOf {
			t.Error("a recounting variant opens no session")
		}
	}
}

func ids(jobs []harness.Job) []string {
	var out []string
	seen := map[string]bool{}
	for _, j := range jobs {
		if !seen[j.Case.ID] {
			seen[j.Case.ID] = true
			out = append(out, j.Case.ID)
		}
	}
	return out
}

func TestFilterKeepsTheCasesWhoseIDOrTagsMatch(t *testing.T) {
	b := draftReview(t)
	if got := ids(harness.Jobs(b, 1, regexp.MustCompile(`^c0[12] `))); !reflect.DeepEqual(got, []string{"c01", "c02"}) {
		t.Errorf("%v", got)
	}
	if got := ids(harness.Jobs(b, 1, regexp.MustCompile(`medicore`))); len(got) != 12 {
		t.Errorf("%d cases", len(got))
	}
}

func TestPoolRunsAtMostNAtATimeAndKeepsTheOrder(t *testing.T) {
	var mu sync.Mutex
	running, most := 0, 0
	out, err := harness.Pool([]int{5, 1, 4, 2, 3}, 2, func(x, _ int) (int, error) {
		mu.Lock()
		running++
		most = max(most, running)
		mu.Unlock()
		time.Sleep(time.Duration(x*3) * time.Millisecond)
		mu.Lock()
		running--
		mu.Unlock()
		return x * 10, nil
	})
	if err != nil || !reflect.DeepEqual(out, []int{50, 10, 40, 20, 30}) || most != 2 {
		t.Errorf("out %v, most %d, err %v", out, most, err)
	}
}

func TestPoolStopsStartingItemsAfterAFailure(t *testing.T) {
	started := 0
	_, err := harness.Pool([]int{1, 2, 3, 4}, 1, func(x, _ int) (int, error) {
		started++
		if x == 2 {
			return 0, errorf("broke")
		}
		return x, nil
	})
	if err == nil || err.Error() != "broke" || started != 2 {
		t.Errorf("err %v, started %d", err, started)
	}
}
