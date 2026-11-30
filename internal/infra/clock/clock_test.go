package clock

import (
	"testing"
	"time"
)

func TestSystemSleepAdvancesNow(t *testing.T) {
	before := (System{}).Now()
	(System{}).Sleep(time.Millisecond)
	if !(System{}).Now().After(before) {
		t.Error("Now did not advance across Sleep")
	}
}
