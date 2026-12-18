package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Upload handles a file upload request.
func Upload(w http.ResponseWriter, name string) {
	fmt.Println("uploading", name)
	if name == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "a file name is required"})
		return
	}
	w.WriteHeader(http.StatusCreated)
}
