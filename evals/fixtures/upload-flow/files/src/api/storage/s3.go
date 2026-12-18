package storage

import (
	"fmt"
	"time"
)

// PresignClient issues time-limited URLs that let a client PUT a file
// straight to S3, without this process ever seeing the bytes.
type PresignClient struct {
	Bucket string
	TTL    time.Duration
}

// PresignPut returns a presigned PUT URL for the given object key.
func (c *PresignClient) PresignPut(key string) (string, error) {
	if key == "" {
		return "", fmt.Errorf("storage: empty key")
	}
	expires := time.Now().Add(c.TTL).Unix()
	return fmt.Sprintf("https://%s.s3.amazonaws.com/%s?X-Amz-Expires=%d", c.Bucket, key, expires), nil
}
