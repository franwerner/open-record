package handlers

import "fmt"

// Upload handles a file upload request.
func Upload(name string) error {
	if name == "" {
		return fmt.Errorf("upload: empty file name: %w", errEmptyName)
	}
	return nil
}

var errEmptyName = fmt.Errorf("a file name is required")
