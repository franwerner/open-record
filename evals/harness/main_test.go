package harness_test

import (
	"os"
	"testing"

	"github.com/franwerner/open-record/evals/harness/fakeclaude"
)

func TestMain(m *testing.M) {
	fakeclaude.RunIfAsked()
	os.Exit(m.Run())
}
