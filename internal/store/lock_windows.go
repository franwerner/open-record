//go:build windows

package store

import (
	"os"

	"golang.org/x/sys/windows"
)

// lockFile locks the file's first byte exclusively, waiting for it; Windows
// locks a byte range, and every holder of this lock asks for the same one.
func lockFile(file *os.File) error {
	overlapped := new(windows.Overlapped)
	return windows.LockFileEx(windows.Handle(file.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK, 0, 1, 0, overlapped)
}

func unlockFile(file *os.File) error {
	overlapped := new(windows.Overlapped)
	return windows.UnlockFileEx(windows.Handle(file.Fd()), 0, 1, 0, overlapped)
}
