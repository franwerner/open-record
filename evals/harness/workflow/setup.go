package workflow

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/franwerner/open-record/evals/harness"
)

// A world's setup (world.setup): what is done in each trial's project once the world is placed, before any
// step, as orlab and with no agent. Some worlds cannot be built into a fixture: a run stores its worktree's
// absolute path, so a run open, or closed and merged, before the agent starts is made per trial, here. The
// format is closed — openrecord commands, a commit, a merge and a change —, never a shell script.

// RunToken, in an argument of a setup step's openrecord command, is the id of the run the setup's last
// openrecord run start started.
const RunToken = "{run}"

// SetupStep is one step of a world's setup; exactly one of its kinds is set.
type SetupStep struct {
	// Openrecord: openrecord run with these arguments, in the project; RunToken in one is the setup's run.
	Openrecord []string
	// Commit: everything changed is committed with this message, in the main checkout or, with In "run", in the
	// setup's run's worktree.
	Commit string
	In     string
	// Merge: the setup's run's branch is merged into the main checkout.
	Merge bool
	// Change: a file is changed by hand, as a change step does.
	Change *Change
}

// setupKinds are the kinds of a setup step; worldKeys the keys of world.
var (
	setupKinds = []string{"openrecord", "commit", "merge", "change"}
	worldKeys  = []string{"fixture", "protect", "creds", "setup", "index"}
)

// noSetupCommand are the openrecord commands a setup never runs: the world already deploys and protects, and
// protect run here would write orlab's own user-level Claude Code settings.
var noSetupCommand = []string{"deploy", "protect"}

// setupOf reads world.setup: a list of steps, each a mapping of one kind.
func setupOf(file string, v any) ([]SetupStep, error) { //nolint:gocognit // one check per kind of setup step, as the format lists them
	list, ok := v.([]any)
	if !ok || len(list) == 0 {
		return nil, failAt(file+": world.setup", "setup is a list of steps: "+strings.Join(setupKinds, ", "))
	}
	var out []SetupStep
	started := false
	for i, raw := range list {
		at := fmt.Sprintf("%s: world.setup[%d]", file, i)
		m, ok := harness.Mapping(raw)
		if !ok {
			return nil, failAt(at, "a setup step is a mapping of one kind: "+strings.Join(setupKinds, ", "))
		}
		var kinds []string
		for _, k := range m.Keys() {
			if contains(setupKinds, k) {
				kinds = append(kinds, k)
			}
		}
		if len(kinds) != 1 {
			return nil, failAt(at, "a setup step is one of "+strings.Join(setupKinds, ", ")+", and only one")
		}
		kind := kinds[0]
		for _, k := range m.Keys() {
			if k != kind && (kind != "commit" || k != "in") {
				return nil, failAt(at, "unknown key "+k)
			}
		}
		x, _ := m.Get(kind)
		var step SetupStep
		needsRun := false
		switch kind {
		case "openrecord":
			args, ok := harness.Strings(x)
			if !ok || len(args) == 0 {
				return nil, failAt(at, "openrecord is the list of its arguments: [run, start, --scope, decisions/api]")
			}
			for _, a := range args {
				if a == "" {
					return nil, failAt(at, "an argument of openrecord is never empty")
				}
				needsRun = needsRun || strings.Contains(a, RunToken)
			}
			if contains(noSetupCommand, args[0]) {
				return nil, failAt(at, "openrecord "+args[0]+" is the world's own: world.protect, and every world is deployed")
			}
			step.Openrecord = args
			started = started || (len(args) > 1 && args[0] == "run" && args[1] == "start")
		case "commit":
			if !harness.NonEmptyString(x) {
				return nil, failAt(at, "commit is the commit's message")
			}
			step.Commit = x.(string)
			if in, has := m.Get("in"); has {
				if in != "run" && in != "main" {
					return nil, failAt(at, "commit.in is main (the default) or run")
				}
				step.In = in.(string)
				needsRun = in == "run"
			}
		case "merge":
			if x != "run" {
				return nil, failAt(at, "merge: run merges the setup's run's branch into the main checkout")
			}
			step.Merge, needsRun = true, true
		case "change":
			ch, why := changeOf(x)
			if why != "" {
				return nil, failAt(at+".change", why)
			}
			step.Change = ch
		}
		if needsRun && !started {
			return nil, failAt(at, "names the setup's run before an openrecord run start started one")
		}
		out = append(out, step)
	}
	return out, nil
}

// git runs git as orlab, its commits authored by orlab.
const git = "git -c user.name=orlab -c user.email=orlab@local "

// SetUp sets up the trial's project as the case's world says: its setup steps in order, then its index, then
// the world's tag moved to what that left, so what the trial changes is what git reports against it. It returns
// the error, empty when the project was set up.
func (m Machine) SetUp(project string, c *Case) string {
	if len(c.Setup) == 0 && c.Index == "" {
		return ""
	}
	run := ""
	in := func(cmd string) Ran { return m.Run(InProject(project, cmd)) }
	failed := func(what string, r Ran) string {
		return fmt.Sprintf("world setup: %s exits %d: %s", what, r.Code, harness.Head(strings.TrimSpace(r.Stderr+" "+r.Stdout), 300))
	}
	for _, s := range c.Setup {
		switch {
		case s.Openrecord != nil:
			args := make([]string, len(s.Openrecord))
			for i, a := range s.Openrecord {
				args[i] = harness.Quote(strings.ReplaceAll(a, RunToken, run))
			}
			cmd := "openrecord " + strings.Join(args, " ")
			r := in(cmd)
			if r.Code != 0 {
				return failed(cmd, r)
			}
			if len(s.Openrecord) > 1 && s.Openrecord[0] == "run" && s.Openrecord[1] == "start" {
				var out struct {
					Run struct {
						ID string `json:"id"`
					} `json:"run"`
				}
				if json.Unmarshal([]byte(r.Stdout), &out) != nil || out.Run.ID == "" {
					return "world setup: " + cmd + " printed no run id: " + harness.Head(r.Stdout, 300)
				}
				run = out.Run.ID
			}
		case s.Commit != "":
			where := ""
			if s.In == "run" {
				r := in("openrecord run status " + harness.Quote(run))
				var out struct {
					Run struct {
						Worktree string `json:"worktree"`
					} `json:"run"`
				}
				if r.Code != 0 || json.Unmarshal([]byte(r.Stdout), &out) != nil || out.Run.Worktree == "" {
					return failed("openrecord run status "+run, r)
				}
				where = "-C " + harness.Quote(out.Run.Worktree) + " "
			}
			cmd := "git " + where + "add -A && " + git + where + "commit -qm " + harness.Quote(s.Commit)
			if r := in(cmd); r.Code != 0 {
				return failed(cmd, r)
			}
		case s.Merge:
			cmd := git + "merge -q --no-edit " + harness.Quote("run/"+run)
			if r := in(cmd); r.Code != 0 {
				return failed(cmd, r)
			}
		case s.Change != nil:
			if why := m.applyChange(project, *s.Change); why != "" {
				return "world setup: " + why
			}
		}
	}
	if c.Index == "codegraph" {
		// The index lives in .codegraph/, kept out of git's view through .git/info/exclude so it is no change of
		// the trial's.
		cmd := "codegraph init -y . >/dev/null && echo .codegraph/ >> .git/info/exclude"
		if r := in(cmd); r.Code != 0 {
			return failed(cmd, r)
		}
	}
	if r := in("git tag -f " + worldTag + " >/dev/null"); r.Code != 0 {
		return failed("git tag", r)
	}
	return ""
}
