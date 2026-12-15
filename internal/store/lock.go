package store

import "os"

// Lock takes an exclusive lock on the file at path, creating it if needed,
// and blocks until no other process or goroutine holds it (task 31: two
// `review mark` of one search apply one after the other). The lock is the
// operating system's, held on the open file, so a process that dies holding
// it releases it. The returned function releases the lock and closes the
// file; the lock file itself stays, so it is never removed under a waiter.
func Lock(path string) (unlock func() error, err error) {
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}
	if err := lockFile(file); err != nil {
		_ = file.Close() //nolint:errcheck // the lock error is the one reported
		return nil, err
	}
	return func() error {
		if err := unlockFile(file); err != nil {
			_ = file.Close() //nolint:errcheck // the unlock error is the one reported
			return err
		}
		return file.Close()
	}, nil
}
