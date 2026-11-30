package cli

import (
	"errors"
	"io/fs"
	"strings"
	"syscall"
	"testing"
)

func TestExplainSandboxedWrite(t *testing.T) {
	raw := &fs.PathError{Op: "open", Path: "/p/.openrecord/runs/r/tasks/t.json", Err: syscall.EROFS}
	err := explainSandboxedWrite(raw)
	var item interface{ Error() string }
	if !errors.As(err, &item) {
		t.Fatalf("got %v", err)
	}
	for _, want := range []string{"/p/.openrecord/runs/r/tasks/t.json", "sandbox", "on its own", "echo"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("message does not mention %q: %s", want, err.Error())
		}
	}
	other := errors.New("boom")
	if got := explainSandboxedWrite(other); got != other { //nolint:errorlint // identity: the same error value comes back untouched
		t.Errorf("an unrelated error was rewritten: %v", got)
	}
}

func TestExplainSandboxedWriteAlreadyWrapped(t *testing.T) {
	// Most store writers wrap the OS error in their own finding first
	// (component add: "write .openrecord/components.json: open ...: read-only
	// file system"), so the *fs.PathError is gone by the time Run sees it.
	wrapped := Errorf("usage", "write .openrecord/components.json: open /p/.openrecord/components.json: read-only file system")
	err := explainSandboxedWrite(wrapped)
	for _, want := range []string{".openrecord/components.json", "sandbox", "on its own"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("message does not mention %q: %s", want, err.Error())
		}
	}
}
