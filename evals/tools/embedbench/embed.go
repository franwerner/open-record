package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// embedder turns texts into vectors through an OpenAI-compatible embeddings
// endpoint, caching every vector on disk by sha256(model + text): a text
// already embedded with this model is never sent again, and a different
// model never reads another model's vectors. Requests counts the texts
// actually sent, so a run can report what it cost.
type embedder struct {
	Endpoint string
	Key      string
	Model    string
	CacheDir string
	Client   *http.Client
	Batch    int
	Requests int
}

func (e *embedder) cachePath(text string) string {
	sum := sha256.Sum256([]byte(e.Model + "\n" + text))
	return filepath.Join(e.CacheDir, hex.EncodeToString(sum[:])+".f32")
}

// Embed returns one vector per text, in order.
func (e *embedder) Embed(texts []string) ([][]float32, error) {
	vectors := make([][]float32, len(texts))
	var missing []int
	for index, text := range texts {
		vector, err := readVector(e.cachePath(text))
		switch {
		case err == nil:
			vectors[index] = vector
		case errors.Is(err, os.ErrNotExist):
			missing = append(missing, index)
		default:
			return nil, err
		}
	}
	batch := e.Batch
	if batch <= 0 {
		batch = 64
	}
	for start := 0; start < len(missing); start += batch {
		indexes := missing[start:min(start+batch, len(missing))]
		inputs := make([]string, len(indexes))
		for i, index := range indexes {
			inputs[i] = texts[index]
		}
		got, err := e.request(inputs)
		if err != nil {
			return nil, err
		}
		for i, index := range indexes {
			if err := writeVector(e.cachePath(texts[index]), got[i]); err != nil {
				return nil, err
			}
			vectors[index] = got[i]
		}
	}
	return vectors, nil
}

func (e *embedder) request(inputs []string) ([][]float32, error) {
	body, err := json.Marshal(map[string]any{"model": e.Model, "input": inputs})
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, e.Endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+e.Key)
	request.Header.Set("Content-Type", "application/json")
	client := e.Client
	if client == nil {
		client = http.DefaultClient
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close() //nolint:errcheck // a read-only body; its close error changes nothing
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("embeddings endpoint answered %d: %s", response.StatusCode, firstBytes(raw, 300))
	}
	var decoded struct {
		Data []struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return nil, fmt.Errorf("embeddings response: %w", err)
	}
	if len(decoded.Data) != len(inputs) {
		return nil, fmt.Errorf("embeddings endpoint returned %d vectors for %d inputs", len(decoded.Data), len(inputs))
	}
	vectors := make([][]float32, len(inputs))
	for _, item := range decoded.Data {
		if item.Index < 0 || item.Index >= len(inputs) || len(item.Embedding) == 0 {
			return nil, fmt.Errorf("embeddings endpoint returned an unusable item at index %d", item.Index)
		}
		vectors[item.Index] = item.Embedding
	}
	e.Requests += len(inputs)
	return vectors, nil
}

func firstBytes(raw []byte, limit int) string {
	if len(raw) > limit {
		return string(raw[:limit]) + "..."
	}
	return string(raw)
}

// readVector reads a little-endian float32 file.
func readVector(path string) ([]float32, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 || len(raw)%4 != 0 {
		return nil, fmt.Errorf("%s is not a vector file", path)
	}
	vector := make([]float32, len(raw)/4)
	for index := range vector {
		vector[index] = math.Float32frombits(binary.LittleEndian.Uint32(raw[index*4:]))
	}
	return vector, nil
}

// writeVector writes through a temporary file and a rename, so a reader never
// sees half a vector.
func writeVector(path string, vector []float32) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw := make([]byte, 4*len(vector))
	for index, value := range vector {
		binary.LittleEndian.PutUint32(raw[index*4:], math.Float32bits(value))
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".vector-*")
	if err != nil {
		return err
	}
	if _, err := temporary.Write(raw); err != nil {
		temporary.Close()           //nolint:errcheck,gosec // already failing; the write error is the one reported
		os.Remove(temporary.Name()) //nolint:errcheck,gosec // best-effort cleanup of a temporary file
		return err
	}
	if err := temporary.Close(); err != nil {
		os.Remove(temporary.Name()) //nolint:errcheck,gosec // best-effort cleanup of a temporary file
		return err
	}
	return os.Rename(temporary.Name(), path)
}

// cosine is the cosine similarity of two vectors of the same length.
func cosine(a, b []float32) float64 {
	var dot, normA, normB float64
	for index := range a {
		dot += float64(a[index]) * float64(b[index])
		normA += float64(a[index]) * float64(a[index])
		normB += float64(b[index]) * float64(b[index])
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}
