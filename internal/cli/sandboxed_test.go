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
	if got := explainSandboxedWrite(other); got != other {
		t.Errorf("an unrelated error was rewritten: %v", got)
	}
}
