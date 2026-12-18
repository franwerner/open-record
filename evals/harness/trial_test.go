package harness_test

import (
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/franwerner/open-record/evals/harness"
)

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
