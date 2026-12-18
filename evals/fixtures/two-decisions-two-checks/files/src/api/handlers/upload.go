package handlers

import "fmt"

// Upload handles a file upload request.
func Upload(name string) error {
	fmt.Println("uploading", name)
	return nil
}
