package store

import (
	"os"
	"path/filepath"
)

// WriteAtomic writes data to target through a temporary file of its own in
// the same directory, renamed into place, so a reader never sees a
// half-written file and two writers of the same target never share a
// temporary file (task 31): the last rename wins whole. The temporary file is
// removed if anything fails before the rename.
func WriteAtomic(target string, data []byte) error {
	temporary, err := os.CreateTemp(filepath.Dir(target), filepath.Base(target)+".*.tmp")
	if err != nil {
		return err
	}
	name := temporary.Name()
	if err := writeAndClose(temporary, data); err != nil {
		_ = os.Remove(name) //nolint:errcheck // best-effort cleanup; the write error is the one reported
		return err
	}
	if err := os.Rename(name, target); err != nil {
		_ = os.Remove(name) //nolint:errcheck // best-effort cleanup; the rename error is the one reported
		return err
	}
	return nil
}

// writeAndClose writes data, gives the file the mode every store file has
// (os.CreateTemp creates it 0600) and closes it.
func writeAndClose(file *os.File, data []byte) error {
	if _, err := file.Write(data); err != nil {
		_ = file.Close() //nolint:errcheck // the write error is the one reported
		return err
	}
	if err := file.Chmod(0o644); err != nil {
		_ = file.Close() //nolint:errcheck // the chmod error is the one reported
		return err
	}
	return file.Close()
}
