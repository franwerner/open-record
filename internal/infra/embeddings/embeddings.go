// Package embeddings is a thin HTTP client to an OpenAI-compatible embeddings
// endpoint (OpenRouter by default), with a vector cache on disk.
//
// Shaped like internal/infra/jev: the same key, the same endpoint-override
// rule, its own probe and time bound. It does what a caller asks — turn texts
// into vectors — and decides nothing about what is embedded or how vectors
// are compared. Every way a request can fail to produce a trustworthy vector
// is reported as an error; nothing here serves a partial result.
package embeddings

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
	"strings"
	"time"

	"github.com/franwerner/open-record/internal/infra/jev"
)

// Model is the one embeddings model openrecord is pinned to. Changing it
// invalidates every cached vector, so it is the binary's decision, never a
// project's.
const Model = "openai/text-embedding-3-small"

// DefaultEndpoint is where embeddings are requested, unless
// OPENRECORD_EMBEDDINGS_ENDPOINT overrides it for a trusted local double.
const DefaultEndpoint = "https://openrouter.ai/api/v1/embeddings"

// DirName is the vector cache's directory inside a project's store root,
// next to .searches/: the main checkout's, so its worktrees share it.
const DirName = ".embeddings"

// envEndpoint is the seam a cli test or e2e run uses to redirect requests at
// a local double, under the same rule as Jev's override.
const envEndpoint = "OPENRECORD_EMBEDDINGS_ENDPOINT"

const (
	defaultBatch   = 64
	requestTimeout = 2 * time.Minute
	// vectorSuffix names a cached vector file: little-endian float32s.
	vectorSuffix = ".f32"
	// troubleLimit caps how much of an error body an error message carries.
	troubleLimit = 300
)

// Client talks to one embeddings endpoint with one key, and caches every
// vector it receives under CacheDir.
type Client struct {
	Endpoint string
	Key      string
	HTTP     *http.Client
	// CacheDir holds one file per vector, keyed by sha256(model + "\n" +
	// text). It is created, with a .gitignore of its own, on first write.
	CacheDir string
	// Batch caps how many texts one request carries. Zero uses the default
	// of 64.
	Batch int
	// model is Model unless a test sets it, to prove vectors are keyed by
	// model.
	model string
}

// FromEnv builds a Client from the environment: the key, required, and the
// endpoint override seam, refused when it would send the key in cleartext
// over anything but loopback. cacheDir is where vectors are kept.
func FromEnv(getenv func(string) string, cacheDir string) (Client, error) {
	key := strings.TrimSpace(getenv("OPENROUTER_API_KEY"))
	if key == "" {
		return Client{}, errors.New("OPENROUTER_API_KEY is unset or empty")
	}
	endpoint, err := EndpointFromEnv(getenv)
	if err != nil {
		return Client{}, err
	}
	return Client{Endpoint: endpoint, Key: key, CacheDir: cacheDir}, nil
}

// EndpointFromEnv resolves the endpoint a Client should use: the default,
// unless OPENRECORD_EMBEDDINGS_ENDPOINT overrides it. It does not require a
// key, so a status command can report the endpoint even with no key set.
func EndpointFromEnv(getenv func(string) string) (string, error) {
	return jev.EndpointOverride(getenv, envEndpoint, DefaultEndpoint)
}

func (c Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: requestTimeout}
}

func (c Client) batch() int {
	if c.Batch > 0 {
		return c.Batch
	}
	return defaultBatch
}

func (c Client) modelName() string {
	if c.model != "" {
		return c.model
	}
	return Model
}

func (c Client) cachePath(text string) string {
	sum := sha256.Sum256([]byte(c.modelName() + "\n" + text))
	return filepath.Join(c.CacheDir, hex.EncodeToString(sum[:])+vectorSuffix)
}

// Embed returns one vector per text, in order. A text already in the cache
// is read from it and never sent; the rest are requested in batches, and
// every vector received is written to the cache before Embed returns. A
// batch whose response is unusable writes nothing.
func (c Client) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	vectors := make([][]float32, len(texts))
	var missing []int
	for index, text := range texts {
		vector, err := readVector(c.cachePath(text))
		switch {
		case err == nil:
			vectors[index] = vector
		case errors.Is(err, os.ErrNotExist):
			missing = append(missing, index)
		default:
			return nil, err
		}
	}
	for start := 0; start < len(missing); start += c.batch() {
		indexes := missing[start:min(start+c.batch(), len(missing))]
		inputs := make([]string, len(indexes))
		for i, index := range indexes {
			inputs[i] = texts[index]
		}
		received, err := c.request(ctx, inputs)
		if err != nil {
			return nil, err
		}
		for i, index := range indexes {
			if err := c.writeVector(c.cachePath(texts[index]), received[i]); err != nil {
				return nil, err
			}
			vectors[index] = received[i]
		}
	}
	return vectors, nil
}

// request sends one batch and returns its vectors in input order, or an
// error when the response is not one usable vector per input.
func (c Client) request(ctx context.Context, inputs []string) ([][]float32, error) {
	body, err := json.Marshal(map[string]any{"model": c.modelName(), "input": inputs})
	if err != nil {
		return nil, fmt.Errorf("embeddings: encoding request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("embeddings: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+c.Key)
	request.Header.Set("Content-Type", "application/json")

	response, err := c.httpClient().Do(request)
	if err != nil {
		return nil, fmt.Errorf("embeddings: %w", err)
	}
	defer response.Body.Close() //nolint:errcheck // a read-only body; its close error changes nothing
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("embeddings: reading response: %w", err)
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("embeddings: HTTP %d: %s", response.StatusCode, c.trouble(raw))
	}

	var decoded struct {
		Data []struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return nil, fmt.Errorf("embeddings: malformed response: %w", err)
	}
	if len(decoded.Data) != len(inputs) {
		return nil, fmt.Errorf("embeddings: endpoint returned %d vectors for %d inputs", len(decoded.Data), len(inputs))
	}
	vectors := make([][]float32, len(inputs))
	for _, item := range decoded.Data {
		if item.Index < 0 || item.Index >= len(inputs) || vectors[item.Index] != nil || len(item.Embedding) == 0 {
			return nil, fmt.Errorf("embeddings: endpoint returned an unusable vector at index %d", item.Index)
		}
		vectors[item.Index] = item.Embedding
	}
	return vectors, nil
}

// trouble is an error body fit for a message: trimmed, capped, and with the
// key removed should the endpoint ever echo it.
func (c Client) trouble(raw []byte) string {
	text := strings.TrimSpace(string(raw))
	if c.Key != "" {
		text = strings.ReplaceAll(text, c.Key, "[key]")
	}
	if len(text) > troubleLimit {
		text = text[:troubleLimit] + "..."
	}
	return text
}

// readVector reads a little-endian float32 file.
func readVector(path string) ([]float32, error) {
	raw, err := os.ReadFile(path) //nolint:gosec // G304: path is CacheDir + a hex digest
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 || len(raw)%4 != 0 {
		return nil, fmt.Errorf("embeddings: %s is not a vector file", path)
	}
	vector := make([]float32, len(raw)/4)
	for index := range vector {
		vector[index] = math.Float32frombits(binary.LittleEndian.Uint32(raw[index*4:]))
	}
	return vector, nil
}

// ensureCacheDir creates CacheDir and its own .gitignore, so the cache never
// touches a project's .gitignore — the same convention as .searches/.
func (c Client) ensureCacheDir() error {
	if err := os.MkdirAll(c.CacheDir, 0o755); err != nil { //nolint:gosec // G301: a cache directory, as readable as the store it sits in
		return err
	}
	ignore := filepath.Join(c.CacheDir, ".gitignore")
	if _, err := os.Stat(ignore); err == nil {
		return nil
	}
	return os.WriteFile(ignore, []byte("*\n"), 0o644) //nolint:gosec // G306: a .gitignore, readable like the rest of the store
}

// writeVector writes through a temporary file and a rename, so a concurrent
// reader never sees half a vector.
func (c Client) writeVector(path string, vector []float32) error {
	if err := c.ensureCacheDir(); err != nil {
		return err
	}
	raw := make([]byte, 4*len(vector))
	for index, value := range vector {
		binary.LittleEndian.PutUint32(raw[index*4:], math.Float32bits(value))
	}
	temporary, err := os.CreateTemp(c.CacheDir, ".vector-*")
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
	if err := os.Rename(temporary.Name(), path); err != nil {
		os.Remove(temporary.Name()) //nolint:errcheck,gosec // best-effort cleanup of a temporary file
		return err
	}
	return nil
}

// CachedVectors counts the vectors cacheDir holds: 0 when it does not exist.
func CachedVectors(cacheDir string) (int, error) {
	entries, err := os.ReadDir(cacheDir)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	count := 0
	for _, entry := range entries {
		if entry.Type().IsRegular() && strings.HasSuffix(entry.Name(), vectorSuffix) {
			count++
		}
	}
	return count, nil
}

// Status is what Probe found. It never carries the key.
type Status struct {
	APIKey    bool   `json:"api_key"`
	Reachable bool   `json:"reachable"`
	Model     string `json:"model"`
	Endpoint  string `json:"endpoint"`
	Trouble   string `json:"trouble,omitempty"`
}

// Probe asks whether the endpoint answers one minimal request, without
// touching the cache. Without a key it reports api_key: false and sends
// nothing.
func (c Client) Probe(ctx context.Context) Status {
	status := Status{Model: c.modelName(), Endpoint: c.Endpoint}
	if strings.TrimSpace(c.Key) == "" {
		return status
	}
	status.APIKey = true

	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	if _, err := c.request(ctx, []string{"probe"}); err != nil {
		status.Trouble = strings.ReplaceAll(err.Error(), c.Key, "[key]")
		return status
	}
	status.Reachable = true
	return status
}
