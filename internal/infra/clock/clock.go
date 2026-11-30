// Package clock is the wall clock, behind a value a feature receives through
// its Clock port so its tests can stop and advance time without waiting
// (docs/ARCHITECTURE.md).
package clock

import "time"

// System is the real clock.
type System struct{}

// Now returns the current time.
func (System) Now() time.Time { return time.Now() }

// Sleep pauses the calling goroutine for d.
func (System) Sleep(d time.Duration) { time.Sleep(d) }
