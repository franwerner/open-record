package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"example.com/api/storage"
)

var presign = &storage.PresignClient{Bucket: "uploads", TTL: 15 * time.Minute}

// Upload never reads the request body: it hands the browser a presigned S3
// PUT URL and lets it upload directly, so a 50 MB file never passes through
// this process.
func Upload(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("filename")
	url, err := presign.PresignPut(key)
	if err != nil {
		http.Error(w, "could not presign upload", http.StatusBadRequest)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"upload_url": url})
}
