package store

import (
	"regexp"
	"testing"
	"time"
)

func TestStampIDIsSortableAndUnique(t *testing.T) {
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	a, b := StampID(now), StampID(now)
	if !regexp.MustCompile(`^20261207T100000Z-[0-9a-f]{6}$`).MatchString(a) || a == b || !ValidID(a) {
		t.Errorf("ids %q %q", a, b)
	}
}
