// Package httpprobe asks a URL whether it is up: the readiness check a
// sandbox's ready.http declares. It is the only place a feature's HTTP
// request is made (docs/ARCHITECTURE.md).
package httpprobe

import (
	"net/http"
	"time"
)

// Client is the probe as a value, for the features that declare an HTTP port.
type Client struct{}

// Get requests url once, giving up after timeout, and returns the response's
// status code. The body is closed unread: only the status is ever wanted.
func (Client) Get(url string, timeout time.Duration) (int, error) {
	client := &http.Client{Timeout: timeout}
	response, err := client.Get(url)
	if err != nil {
		return 0, err
	}
	response.Body.Close()
	return response.StatusCode, nil
}
