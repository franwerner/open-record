package harness

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// ComponentsJSON is the shape read back off disk, declared locally for the
// same reason the other harness shapes are: a test that shared the
// producer's struct could not notice a field being renamed.
type ComponentsJSON struct {
	Version    string `json:"version"`
	Components []struct {
		ID    string   `json:"id"`
		Paths []string `json:"paths"`
	} `json:"components"`
	Hash string `json:"hash"`
}

func ComponentsPath(repo string) string {
	return filepath.Join(repo, ".openrecord", "components.json")
}

func ReadComponents(t *testing.T, repo string) ([]byte, ComponentsJSON) {
	t.Helper()
	raw, err := os.ReadFile(ComponentsPath(repo))
	if err != nil {
		t.Fatal(err)
	}
	var decoded ComponentsJSON
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("components.json is not valid JSON: %v\n%s", err, raw)
	}
	return raw, decoded
}
