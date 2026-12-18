package results

// Status of a case by its last recorded run.
const (
	Passing  = "passing"  // every trial passed (pass^k complete)
	Unstable = "unstable" // some trials passed, not all
	Failing  = "failing"  // no trial passed
	Never    = "never"    // no recorded run
)

// Status is the status a recorded run gives its case. pass^k decides when the run counts it; trials passed
// otherwise.
func Status(r Run) string {
	switch {
	case r.PassKGot != nil && r.PassKOf != nil && *r.PassKOf > 0 && *r.PassKGot == *r.PassKOf:
		return Passing
	case r.Passed != nil && r.Trials != nil && *r.Trials > 0 && *r.Passed == *r.Trials:
		return Passing
	case r.Passed != nil && *r.Passed == 0:
		return Failing
	case r.Passed == nil && r.PassKGot != nil && *r.PassKGot == 0:
		return Failing
	}
	return Unstable
}

// Rate is the share of a run that passed, for a trend: trials passed over trials, or pass^k when the run
// does not count trials. Nil when it counts neither.
func Rate(r Run) *float64 {
	switch {
	case r.Passed != nil && r.Trials != nil && *r.Trials > 0:
		return ptr(float64(*r.Passed) / float64(*r.Trials))
	case r.PassKGot != nil && r.PassKOf != nil && *r.PassKOf > 0:
		return ptr(float64(*r.PassKGot) / float64(*r.PassKOf))
	}
	return nil
}
