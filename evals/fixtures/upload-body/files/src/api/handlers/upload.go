package handlers

import (
	"io"
	"net/http"
)

// Upload reads the entire request body into memory and stores it.
func Upload(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "could not read upload", http.StatusBadRequest)
		return
	}
	store(data)
}

func store(data []byte) {
	// persists the uploaded bytes
}
