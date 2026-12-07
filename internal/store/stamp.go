package store

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// StampID names something stored by when it was made: a sortable, readable
// UTC timestamp, plus 6 hex characters from crypto/rand so two made in the
// same second never collide. Searches and impact queries share it.
func StampID(now time.Time) string {
	stamp := now.UTC().Format("20060102T150405Z")
	var buf [3]byte
	if _, err := rand.Read(buf[:]); err != nil {
		// crypto/rand failing is not a condition this package can recover
		// from meaningfully, but an id still has to exist — the caller's own
		// clock reading, to the nanosecond, is not random, only enough to
		// avoid a collision with whatever else is running right now.
		return fmt.Sprintf("%s-%06x", stamp, now.UnixNano()&0xffffff)
	}
	return stamp + "-" + hex.EncodeToString(buf[:])
}
