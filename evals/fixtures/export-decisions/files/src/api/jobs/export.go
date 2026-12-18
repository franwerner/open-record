package jobs

import "time"

// RunExport executes one user-data export job.
// TODO: decide a retry policy for transient failures before this ships.
func RunExport() error {
	time.Sleep(time.Millisecond)
	return nil
}
