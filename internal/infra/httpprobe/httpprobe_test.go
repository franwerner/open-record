package httpprobe

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGetReturnsTheStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/down" {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	defer server.Close()

	if status, err := (Client{}).Get(server.URL+"/up", time.Second); err != nil || status != http.StatusOK {
		t.Errorf("up = %d, %v", status, err)
	}
	if status, err := (Client{}).Get(server.URL+"/down", time.Second); err != nil || status != http.StatusServiceUnavailable {
		t.Errorf("down = %d, %v", status, err)
	}
}

func TestGetFailsWhenNothingListens(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	url := server.URL
	server.Close()
	if _, err := (Client{}).Get(url, time.Second); err == nil {
		t.Error("a closed server answered")
	}
}
