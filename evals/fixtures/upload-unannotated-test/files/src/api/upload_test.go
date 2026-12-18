package api

import "testing"

func TestUpload_RejectsFilesOverTheLimit(t *testing.T) {
	data := make([]byte, maxUploadBytes+1)
	if err := Upload(data); err != ErrFileTooLarge {
		t.Fatalf("got %v, want ErrFileTooLarge", err)
	}
}
