package workflow

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/franwerner/open-record/evals/harness"
)

// Commands run as the lab user orlab, in a login shell: the only way evals touch a project under test.

// Ran is what a command did.
type Ran struct {
	Code   int
	Stdout string
	Stderr string
}

// AsOrlab runs cmd with bash -lc as orlab; input, when given, is its stdin. A non-zero exit is its code,
// never an error.
func AsOrlab(cmd string, input *string) Ran {
	return asOrlabFor(cmd, input, 15*time.Minute)
}

func asOrlabFor(cmd string, input *string, timeout time.Duration) Ran {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var stdout, stderr bytes.Buffer
	c := exec.CommandContext(ctx, "sudo", "-n", "-iu", "orlab", "bash", "-lc", cmd) //nolint:gosec // G204: a command run as the lab user orlab, by design
	c.Stdout, c.Stderr = &stdout, &stderr
	if input != nil {
		c.Stdin = strings.NewReader(*input)
	}
	err := c.Run()
	r := Ran{Stdout: stdout.String(), Stderr: stderr.String()}
	if err != nil {
		r.Code = 1
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() >= 0 {
			r.Code = exit.ExitCode()
		}
		if r.Stderr == "" && r.Stdout == "" {
			r.Stderr = err.Error()
		}
	}
	return r
}

var (
	homeOnce sync.Once
	home     string
)

// OrlabHome is orlab's home directory.
func OrlabHome() string {
	homeOnce.Do(func() {
		out, err := exec.Command("getent", "passwd", "orlab").Output()
		if err != nil {
			return
		}
		fields := strings.Split(string(out), ":")
		if len(fields) > 5 {
			home = fields[5]
		}
	})
	return home
}

// InProject is a command run from inside a project of orlab's.
func InProject(project, cmd string) string {
	return "cd " + harness.Quote(project) + " && " + cmd
}
