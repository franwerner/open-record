// Command eval is the eval runner, `scripts/check.sh eval <case> [flags]`. It reads
// evals/cases/<role>/<case>.yaml and runs its trials several at once, every session as the lab user orlab:
// `trials` of them, or, when the case has examples, every example through every variant that runs,
// `trials` times. Each trial copies the case's world into orlab's home when it has one, runs the steps in
// order — an agent with openrecord's skills, or one of the product's flows — and evaluates their checks
// and the final ones (harness/workflow/). It reports the trials, records the run in the results database,
// evals/.data/evals.db (harness/results/, ignored by git), and compares it with the run recorded before it.
// The raw results, with every transcript, go to evals/.runs/ (ignored by git) and into the database.
//
//	--trials N          trials per example and variant (default: the case file's trials)
//	--concurrency N     trials at once (default 6)
//	--filter REGEX      only the examples whose id or tags match
//	--model M           the agent's model (default: the case file's agent_model, or claude-opus-5-5)
//	--effort E          the agent's effort: low, medium, high, xhigh, max (default: the case's agent_effort,
//	                    or medium)
//	--from FILE         grade a run's raw results (trials.json) again instead of running it
//	--no-record         print the report and the comparison; keep the run in the database, not recorded
//	--progress jsonl    progress on stderr as JSON lines (start, trial-start, step, trial, stored), for eval ui
//	--no-refresh        a case with a world: do not rebuild and reinstall openrecord for orlab first
//
// `eval compare <case> [BEFORE AFTER]` compares two recorded runs, by id: by default the last two.
// `eval import` adds the runs of evals/history/ (when there) and evals/.runs/ to the database.
// `eval ui [--port N] [--allow-host NAME]...` serves the UI of evals/ui/ and its JSON API on 127.0.0.1 (harness/server/).
// `eval lint [FILE...]` checks case files and simulated people's files, no session opened; `eval lint
// --hook` is the same for the file a Claude Code hook names on stdin (evals/harness/lint-hook.sh).
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/franwerner/open-record/evals/harness"
	"github.com/franwerner/open-record/evals/harness/flows"
	"github.com/franwerner/open-record/evals/harness/lint"
	"github.com/franwerner/open-record/evals/harness/results"
	"github.com/franwerner/open-record/evals/harness/server"
	"github.com/franwerner/open-record/evals/harness/workflow"
)

const usage = "usage: eval <case> [--trials N] [--concurrency N] [--filter REGEX] [--model M] [--effort E] [--from FILE] [--no-record] [--no-refresh] [--progress jsonl]\n" +
	"       eval compare <case> [BEFORE AFTER]\n" +
	"       eval import\n" +
	"       eval ui [--port N] [--allow-host NAME]...\n" +
	"       eval lint [FILE...]"

func fail(msg string) {
	fmt.Fprintf(os.Stderr, "eval: %s\n", msg)
	os.Exit(2)
}

func main() {
	args := os.Args[1:]
	switch {
	case len(args) > 0 && args[0] == "compare":
		compareRuns(args[1:])
	case len(args) == 1 && args[0] == "import":
		importRuns()
	case len(args) > 0 && args[0] == "ui":
		serveUI(args[1:])
	case len(args) == 2 && args[0] == "lint" && args[1] == "--hook":
		os.Exit(runHook())
	case len(args) > 0 && args[0] == "lint":
		os.Exit(runLint(args[1:]))
	default:
		runCase(args)
	}
}

type options struct {
	trials, concurrency, filter, from *string
	model, effort, progress           *string
	noRecord, noRefresh               bool
	positionals                       []string
}

func parseArgs(argv []string) options {
	six := "6"
	o := options{concurrency: &six}
	value := func(i *int, name, arg string) *string {
		if _, v, ok := strings.Cut(arg, "="); ok {
			return &v
		}
		if *i+1 >= len(argv) {
			fail(fmt.Sprintf("option --%s needs a value", name))
		}
		*i++
		return &argv[*i]
	}
	for i := 0; i < len(argv); i++ {
		arg := argv[i]
		if arg == "--" {
			o.positionals = append(o.positionals, argv[i+1:]...)
			break
		}
		name, _, _ := strings.Cut(strings.TrimPrefix(arg, "--"), "=")
		switch {
		case !strings.HasPrefix(arg, "--") || arg == "-":
			if strings.HasPrefix(arg, "-") && arg != "-" {
				fail(fmt.Sprintf("unknown option %s\n%s", arg, usage))
			}
			o.positionals = append(o.positionals, arg)
		case name == "trials":
			o.trials = value(&i, name, arg)
		case name == "concurrency":
			o.concurrency = value(&i, name, arg)
		case name == "filter":
			o.filter = value(&i, name, arg)
		case name == "from":
			o.from = value(&i, name, arg)
		case name == "model":
			o.model = value(&i, name, arg)
		case name == "effort":
			o.effort = value(&i, name, arg)
		case name == "progress":
			o.progress = value(&i, name, arg)
		case arg == "--no-record":
			o.noRecord = true
		case arg == "--no-refresh":
			o.noRefresh = true
		default:
			fail(fmt.Sprintf("unknown option %s\n%s", arg, usage))
		}
	}
	return o
}

// whole is Number(s) when it is a whole number of at least 1.
func whole(s string) (int, bool) {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if strings.TrimSpace(s) == "" {
		f, err = 0, nil
	}
	if err != nil || f != math.Trunc(f) || f < 1 || math.IsInf(f, 0) {
		return 0, false
	}
	return int(f), true
}

func count(given *string, def int, name string) int {
	if given == nil {
		return def
	}
	n, ok := whole(*given)
	if !ok {
		fail("--" + name + " must be a whole number of at least 1")
	}
	return n
}

func loadCase(name string) *workflow.Case {
	if name == "" {
		fail(usage)
	}
	where, err := harness.Locate(name, harness.Cases())
	if err != nil {
		fail(err.Error())
	}
	c, err := workflow.Load(where)
	if err != nil {
		fail(err.Error())
	}
	return c
}

func checkOrlab() {
	if exec.Command("sudo", "-n", "-u", "orlab", "true").Run() != nil {
		fail("sessions run as the lab user orlab, and `sudo -n -u orlab true` failed: run evals/lab/setup.sh first (evals/README.md)")
	}
}

func readJSON(path string, v any) {
	b, err := harness.ReadFile(path)
	if err != nil {
		fail(err.Error())
	}
	if err := json.Unmarshal(b, v); err != nil {
		fail(fmt.Sprintf("%s: %s", path, err))
	}
}

func writeRaw(group, name, stamp string, raw any) string {
	out := filepath.Join(harness.Evals(), ".runs", group, name, stamp)
	if err := os.MkdirAll(out, 0o755); err != nil { //nolint:gosec // G301: a folder of results, readable like any the user makes
		fail(err.Error())
	}
	path := filepath.Join(out, "trials.json")
	body, err := harness.MarshalIndent(raw)
	if err != nil {
		fail(err.Error())
	}
	if err := os.WriteFile(path, body, 0o644); err != nil { //nolint:gosec // G306: raw results, readable like any file the user writes
		fail(err.Error())
	}
	return path
}

// isoTime is Date.prototype.toISOString.
func isoTime(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }

func stampOf(t time.Time) string { return t.UTC().Format("20060102T150405Z") }

func absolute(p string) string {
	abs, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	return abs
}

// rawFile is a run's raw results: trials.json.
type rawFile struct {
	Started string           `json:"started"`
	Kind    string           `json:"kind"`
	Agent   *harness.Agent   `json:"agent,omitempty"`
	Trials  []workflow.Trial `json:"trials"`
}

// readRaw reads a run's raw results. A run of a flow case file, from before cases had examples, has no
// kind and trials of its own shape: they are turned into trials of c.
func readRaw(path string, c *workflow.Case) rawFile {
	var head struct {
		Started string          `json:"started"`
		Kind    string          `json:"kind"`
		Agent   *harness.Agent  `json:"agent"`
		Trials  json.RawMessage `json:"trials"`
	}
	readJSON(path, &head)
	raw := rawFile{Started: head.Started, Kind: "workflow", Agent: head.Agent}
	if head.Kind == "workflow" {
		if err := json.Unmarshal(head.Trials, &raw.Trials); err != nil {
			fail(fmt.Sprintf("%s: %s", path, err))
		}
		return raw
	}
	var old []workflow.FlowTrial
	if err := json.Unmarshal(head.Trials, &old); err != nil {
		fail(fmt.Sprintf("%s: %s", path, err))
	}
	trials, err := workflow.FromFlowTrials(c, old)
	if err != nil {
		fail(err.Error())
	}
	raw.Trials = trials
	return raw
}

func runCase(argv []string) {
	o := parseArgs(argv)
	if len(o.positionals) == 0 {
		fail(usage)
	}
	c := loadCase(o.positionals[0])
	if o.model != nil {
		c.AgentModel = *o.model
	}
	if o.effort != nil {
		if !workflow.ValidEffort(*o.effort) {
			fail("--effort must be one of " + strings.Join(workflow.Efforts, ", "))
		}
		c.AgentEffort = *o.effort
	}
	if o.progress != nil {
		if *o.progress != "jsonl" {
			fail("--progress takes jsonl")
		}
		jsonl = true
	}
	if o.from != nil && (o.model != nil || o.effort != nil) {
		fail("--model and --effort choose how trials run; --from grades trials that already ran")
	}
	k := count(o.trials, c.Trials, "trials")
	n := count(o.concurrency, 6, "concurrency")
	var filter *regexp.Regexp
	if o.filter != nil {
		if len(c.Examples) == 0 {
			fail("--filter selects examples, and " + c.Name + " has none")
		}
		var err error
		if filter, err = regexp.Compile(*o.filter); err != nil {
			fail(err.Error())
		}
	}
	var rawPath string
	var raw rawFile
	if o.from != nil {
		rawPath = absolute(*o.from)
		raw = readRaw(rawPath, c)
	} else {
		todo := workflow.Jobs(c, k, filter)
		if len(todo) == 0 {
			fail(fmt.Sprintf("no example of %s matches --filter %s", c.Name, harness.JSString(deref(o.filter))))
		}
		checkOrlab()
		var world workflow.World
		if c.Fixture != "" {
			world = buildWorld(c, o.noRefresh)
		}
		started := time.Now()
		stamp := stampOf(started)
		fmt.Fprintf(os.Stderr, "%s: %d trial(s), %d at a time\n", c.Name, len(todo), min(n, len(todo)))
		emit(map[string]any{"event": "start", "case": c.Group + "/" + c.Name, "trials": len(todo), "concurrency": min(n, len(todo)), "steps": len(c.Steps)})
		m := workflow.Orlab
		m.OnStep = func(job workflow.Job, step string) {
			emit(map[string]any{"event": "step", "trial": job.Trial, "example": exampleID(job), "variant": job.Variant.Name, "step": step})
		}
		var mu sync.Mutex
		done := 0
		trials, err := harness.Pool(todo, n, func(job workflow.Job, _ int) (workflow.Trial, error) {
			emit(map[string]any{"event": "trial-start", "trial": job.Trial, "example": exampleID(job), "variant": job.Variant.Name})
			r, err := m.RunTrial(c, world, stamp, job)
			if err != nil {
				return r, err
			}
			emit(map[string]any{
				"event": "trial", "trial": r.Trial, "example": r.Example, "variant": r.Variant, "pass": r.Pass, "reached": r.Reached,
				"steps": len(c.Steps), "sec": r.Sec, "tok": r.Tok, "error": r.Error, "invalid": r.Invalid,
			})
			mu.Lock()
			done++
			what := ""
			if r.Error != "" {
				what = "error: " + harness.Head(r.Error, 160)
			} else {
				verdict := "fail"
				if r.Pass {
					verdict = "pass"
				}
				what = fmt.Sprintf("%s, %d/%d steps, %s s", verdict, r.Reached, len(c.Steps), strconv.FormatFloat(r.Sec, 'f', -1, 64))
			}
			which := fmt.Sprintf("trial %d", r.Trial)
			if job.Example != nil {
				which = fmt.Sprintf("%s %s #%d", job.Example.ID, job.Variant.Name, r.Trial)
			}
			if !jsonl {
				fmt.Fprintf(os.Stderr, "  [%d/%d] %s: %s\n", done, len(todo), which, what)
			}
			mu.Unlock()
			return r, nil
		})
		if c.Fixture != "" {
			world.Drop()
		}
		if err != nil {
			fail(err.Error())
		}
		raw = rawFile{Started: isoTime(started), Kind: "workflow", Trials: trials}
		if c.Fixture != "" { // only say and talk steps, which need a world, open the agent's sessions
			raw.Agent = &harness.Agent{Model: c.AgentModel, Effort: c.AgentEffort}
		}
		rawPath = writeRaw(c.Group, c.Name, stamp, raw)
	}
	summary, err := workflow.Summarize(c, raw.Trials)
	if err != nil {
		fail(err.Error())
	}
	fmt.Printf("\n# %s/%s (%s)\n\n%s\n", c.Group, c.Name, c.Kind, summary.Table)
	maxTrial := 1
	providers := []string{}
	for _, t := range raw.Trials {
		maxTrial = max(maxTrial, t.Trial)
		if t.Variant != "" && !contains(providers, t.Variant) {
			providers = append(providers, t.Variant)
		}
	}
	if len(c.Examples) == 0 {
		providers = []string{"agent"}
	}
	keep(c.Group, c.Name, raw.Started, maxTrial, rawPath, summary, fingerprinted(c), providers, raw.Agent, o.noRecord)
}

// buildWorld readies orlab for a case with a world: openrecord from this checkout (unless noRefresh), no
// settings an earlier `openrecord protect` left, and the fixture built.
func buildWorld(c *workflow.Case, noRefresh bool) workflow.World {
	if !noRefresh {
		fmt.Fprintln(os.Stderr, "==> evals/lab/refresh.sh (openrecord from this checkout, for orlab)")
		refresh := exec.Command(filepath.Join(harness.Evals(), "lab", "refresh.sh")) //nolint:gosec // G204: the repository's lab script
		refresh.Stderr = os.Stderr
		if refresh.Run() != nil {
			fail("evals/lab/refresh.sh failed")
		}
	}
	// Settings an earlier `openrecord protect` left in orlab's home would guard every session.
	_ = exec.Command("sudo", "-n", "-u", "orlab", "rm", "-f", workflow.OrlabHome()+"/.claude/settings.json").Run() //nolint:errcheck,gosec // G204: as orlab, in orlab's home; a missing file is fine
	fmt.Fprintf(os.Stderr, "==> building the world: fixture %s\n", c.Fixture)
	world, err := workflow.BuildWorld(c.Fixture)
	if err != nil {
		fail(err.Error())
	}
	return world
}

// fingerprinted are the files whose bytes decide a case's numbers: its file and provenance, the workflow
// harness, and for ask steps their flows and the grader, the records of every fixture it uses, and the files of
// its world.
func fingerprinted(c *workflow.Case) []string {
	evals := harness.Evals()
	paths := []string{c.File, filepath.Join(evals, "provenance", c.Name), filepath.Join(evals, "harness", "workflow")}
	asks := false
	for _, s := range c.Steps {
		if s.Type == "ask" {
			asks = true
			paths = append(paths, filepath.Join(evals, "harness", "flows", flows.File(s.Ask)))
		}
	}
	if asks {
		for _, f := range []string{"flow.go", "grade.go", "fixtures.go"} {
			paths = append(paths, filepath.Join(evals, "harness", f))
		}
	}
	fixtures := c.Stores()
	if c.Fixture != "" && !contains(fixtures, c.Fixture) {
		fixtures = append([]string{c.Fixture}, fixtures...)
	}
	for _, f := range fixtures {
		paths = append(paths, filepath.Join(evals, "fixtures", f, "records"))
	}
	if c.Fixture != "" {
		// The world's files are copied into every trial's project as they are.
		paths = append(paths, filepath.Join(evals, "fixtures", c.Fixture, "files"))
	}
	return paths
}

func deref(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

// keep stores a run in the results database (evals/.data/evals.db) and compares it with the last run
// recorded before it. A run with noRecord is kept only: stored with its raw results, never compared against.
func keep(group, name, started string, repeat int, rawPath string, summary harness.Summary, paths, providers []string, agent *harness.Agent, noRecord bool) {
	when, err := time.Parse(time.RFC3339Nano, started)
	if err != nil {
		fail(fmt.Sprintf("%s: started is not a date: %s", rawPath, started))
	}
	version, commit, dirty := harness.GitIdentity(harness.Repo())
	fp, err := harness.Fingerprint(paths, harness.Repo())
	if err != nil {
		fail(err.Error())
	}
	perTest := summary.PerTest
	if perTest == nil {
		perTest = []any{}
	}
	run := harness.RunRecord{
		Date: isoTime(when), Benchmark: group + "/" + name, Version: version, Commit: commit, Dirty: dirty,
		Fingerprint: fp, Harness: "evals", Repeat: repeat, Providers: providers, Agent: agent, Raw: harness.Rel(rawPath),
		Summary: harness.RunSummary{Headline: summary.Headline, Table: summary.Table, Rows: summary.Rows, Errors: summary.Errors, Stats: summary.Stats},
		PerTest: perTest,
	}
	db := openDB()
	defer db.Close() //nolint:errcheck // every write is already committed
	recorded, err := db.Recorded(run.Benchmark)
	if err != nil {
		fail(err.Error())
	}
	if len(recorded) > 0 {
		fmt.Print("\n" + harness.Compare(*recorded[len(recorded)-1].Record, run))
	} else {
		fmt.Print("\nNo earlier run recorded: nothing to compare with.\n")
	}
	raw, err := harness.ReadFile(rawPath)
	if err != nil {
		fail(err.Error())
	}
	if noRecord {
		id, err := db.Add(run.Benchmark, run.Date, nil, harness.Rel(rawPath), raw)
		if err != nil {
			fail(err.Error())
		}
		fmt.Printf("\nkept as run %d, not recorded\n", id)
		emit(map[string]any{"event": "stored", "run": id, "recorded": false})
		return
	}
	id, err := db.Add(run.Benchmark, run.Date, &run, harness.Rel(rawPath), raw)
	if err != nil {
		fail(err.Error())
	}
	fmt.Printf("\nrecorded run %d in %s\n", id, harness.Rel(results.Path()))
	emit(map[string]any{"event": "stored", "run": id, "recorded": true})
}

// jsonl is --progress jsonl: progress goes to stderr as one JSON object per line, for `eval ui`.
var (
	jsonl  bool
	emitMu sync.Mutex
)

// emit writes a progress event, with --progress jsonl.
func emit(e map[string]any) {
	if !jsonl {
		return
	}
	b, err := json.Marshal(e)
	if err != nil {
		return
	}
	emitMu.Lock()
	defer emitMu.Unlock()
	fmt.Fprintln(os.Stderr, string(b))
}

func exampleID(job workflow.Job) string {
	if job.Example == nil {
		return ""
	}
	return job.Example.ID
}

func openDB() *results.DB {
	db, err := results.Open(results.Path())
	if err != nil {
		fail(err.Error())
	}
	return db
}

// compareRuns is `eval compare <case> [BEFORE AFTER]`: two recorded runs of the case, by id, or its last two.
func compareRuns(argv []string) {
	name := ""
	if len(argv) > 0 {
		name = argv[0]
	}
	c := loadCase(name)
	db := openDB()
	defer db.Close() //nolint:errcheck // read only
	var pair []results.Run
	if len(argv) >= 3 {
		for _, a := range argv[1:3] {
			id, err := strconv.ParseInt(a, 10, 64)
			if err != nil {
				fail("compare takes run ids: " + a)
			}
			r, err := db.Get(id)
			if err != nil {
				fail(err.Error())
			}
			if r.Record == nil || r.Benchmark != c.Group+"/"+c.Name {
				fail(fmt.Sprintf("run %d is not a recorded run of %s", id, c.Name))
			}
			pair = append(pair, r)
		}
	} else {
		runs, err := db.Recorded(c.Group + "/" + c.Name)
		if err != nil {
			fail(err.Error())
		}
		pair = runs[max(0, len(runs)-2):]
	}
	if len(pair) < 2 {
		fail(c.Name + " has fewer than two recorded runs")
	}
	fmt.Print(harness.Compare(*pair[0].Record, *pair[1].Record))
}

// importRuns is `eval import`: adds to the results database the recorded runs of evals/history/, when the
// folder is there, and the raw results of evals/.runs/ that no stored run names.
func importRuns() {
	db := openDB()
	defer db.Close() //nolint:errcheck // every write is already committed
	n, err := db.Import(filepath.Join(harness.Evals(), "history"), filepath.Join(harness.Evals(), ".runs"), harness.Repo())
	if err != nil {
		fail(err.Error())
	}
	// Runs recorded before evals/ named the case alone: name it as its case file does now.
	bare, err := db.Unqualified()
	if err != nil {
		fail(err.Error())
	}
	for _, name := range bare {
		w, err := harness.Locate(name, harness.Cases())
		if err != nil {
			fmt.Fprintf(os.Stderr, "eval: runs of %s keep that name: %s\n", name, err)
			continue
		}
		if err := db.Rename(name, w.Group+"/"+w.Name); err != nil {
			fail(err.Error())
		}
		fmt.Printf("runs of %s are now those of %s/%s\n", name, w.Group, w.Name)
	}
	fmt.Printf("imported %d recorded runs and %d kept only into %s\n", n.Recorded, n.Kept, harness.Rel(results.Path()))
}

// serveUI is `eval ui [--port N]`: the server of the UI, on 127.0.0.1 only, until interrupted.
func serveUI(argv []string) {
	port := "4319"
	var hosts []string
	for i := 0; i < len(argv); i++ {
		switch {
		case argv[i] == "--port" && i+1 < len(argv):
			port = argv[i+1]
			i++
		case strings.HasPrefix(argv[i], "--port="):
			port = strings.TrimPrefix(argv[i], "--port=")
		case argv[i] == "--allow-host" && i+1 < len(argv):
			hosts = append(hosts, argv[i+1])
			i++
		case strings.HasPrefix(argv[i], "--allow-host="):
			hosts = append(hosts, strings.TrimPrefix(argv[i], "--allow-host="))
		default:
			fail("usage: eval ui [--port N] [--allow-host NAME]...")
		}
	}
	db := openDB()
	defer db.Close() //nolint:errcheck // the server only reads
	ln, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		fail(err.Error())
	}
	exe, err := os.Executable()
	if err != nil {
		fail(err.Error())
	}
	s := server.Server{
		DB: db, Cases: harness.Cases(), UI: filepath.Join(harness.Evals(), "ui", "dist"), Jobs: server.NewJobs(exe, harness.Repo()),
		Evals: harness.Evals(), Repo: harness.Repo(), AllowHosts: hosts,
	}
	fmt.Printf("evals UI on http://%s (Ctrl-C stops it)\n", ln.Addr())
	srv := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second}
	if err := srv.Serve(ln); err != nil {
		fail(err.Error())
	}
}

// runHook is `eval lint --hook`, run by evals/harness/lint-hook.sh after Claude Code edits a file: it reads
// the hook's JSON on stdin and, when the file edited is a case file (evals/cases/*.yaml) or a simulated
// person's file (evals/fixtures/<fixture>/people/<name>.md) of this repository, lints it. A problem goes
// to stderr with exit 2, which hands it back to Claude; anything else exits 0.
func runHook() int {
	var input struct {
		ToolInput struct {
			FilePath any `json:"file_path"`
		} `json:"tool_input"`
	}
	b, err := io.ReadAll(os.Stdin)
	if err != nil || json.Unmarshal(b, &input) != nil || input.ToolInput.FilePath == nil {
		return 0
	}
	file := harness.JSString(input.ToolInput.FilePath)
	rel, err := filepath.Rel(harness.Repo(), file)
	if err != nil || !filepath.IsAbs(file) {
		return 0
	}
	rel = filepath.ToSlash(rel)
	isCase := strings.HasPrefix(rel, "evals/cases/") && strings.HasSuffix(rel, ".yaml")
	isPerson := regexp.MustCompile(`^evals/fixtures/[^/]+/people/[^/]+\.md$`).MatchString(rel)
	if !isCase && !isPerson {
		return 0
	}
	if st, err := os.Stat(file); err != nil || st.IsDir() {
		return 0
	}
	problems := lint.Lint([]string{file})
	for _, p := range problems {
		fmt.Fprintln(os.Stderr, p)
	}
	if len(problems) > 0 {
		fmt.Fprintf(os.Stderr, "eval lint: %d problem(s) in 1 file(s)\n", len(problems))
		return 2
	}
	return 0
}

func runLint(files []string) int {
	problems := lint.Lint(files)
	for _, p := range problems {
		fmt.Fprintln(os.Stderr, p)
	}
	n := len(files)
	if n == 0 {
		n = len(lint.AllFiles())
	}
	if len(problems) > 0 {
		fmt.Fprintf(os.Stderr, "eval lint: %d problem(s) in %d file(s)\n", len(problems), n)
		return 1
	}
	fmt.Printf("eval lint: %d file(s), no problem\n", n)
	return 0
}
