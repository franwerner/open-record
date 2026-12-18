package handlers

import "net/http"

// Upload receives a file upload. It does not store anything yet.
func Upload(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}
