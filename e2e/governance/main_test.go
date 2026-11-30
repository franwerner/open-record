package governance

import (
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

// TestMain builds the binary once and points CLAUDE_CONFIG_DIR at a temporary
// directory before any test here runs (harness.Main).
func TestMain(m *testing.M) {
	harness.Main(m)
}
