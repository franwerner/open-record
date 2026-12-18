package api

import "errors"

const maxUploadBytes = 50 * 1024 * 1024

// ErrFileTooLarge is returned when the given data is over the size limit.
var ErrFileTooLarge = errors.New("file too large")

// Upload stores data if it fits under the size limit.
func Upload(data []byte) error {
	if len(data) > maxUploadBytes {
		return ErrFileTooLarge
	}
	// ... store the file ...
	return nil
}
