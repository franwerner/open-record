package server

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/franwerner/open-record/evals/harness/workflow"
)

// A job is one run of a case the UI started: the eval runner as a child process, `eval <case> --progress
// jsonl`, whose progress events the UI follows live. The runner does everything a run from the terminal does,
// sessions as orlab included, and stores the run in the database when it ends.

// RunRequest is what the UI asks a run with. Empty fields take the case file's or the runner's defaults.
type RunRequest struct {
	Trials      int    `json:"trials"`
	Concurrency int    `json:"concurrency"`
	Filter      string `json:"filter"`
	Model       string `json:"model"`
	Effort      string `json:"effort"`
	// Record: compare and record the run (default); false keeps it only (--no-record).
	Record *bool `json:"record"`
	// Refresh: reinstall openrecord for orlab first (default); false is --no-refresh.
	Refresh *bool `json:"refresh"`
}

// Args is the runner's command line for the request.
func (q RunRequest) Args(benchmark string) ([]string, error) {
	args := []string{benchmark, "--progress", "jsonl"}
	if q.Trials < 0 || q.Concurrency < 0 {
		return nil, fmt.Errorf("trials and concurrency must be positive")
	}
	if q.Trials > 0 {
		args = append(args, "--trials", strconv.Itoa(q.Trials))
	}
	if q.Concurrency > 0 {
		args = append(args, "--concurrency", strconv.Itoa(q.Concurrency))
	}
	if q.Filter != "" {
		args = append(args, "--filter", q.Filter)
	}
	if q.Model != "" {
		args = append(args, "--model", q.Model)
	}
	if q.Effort != "" {
		if !workflow.ValidEffort(q.Effort) {
			return nil, fmt.Errorf("effort must be one of %s", strings.Join(workflow.Efforts, ", "))
		}
		args = append(args, "--effort", q.Effort)
	}
	if q.Record != nil && !*q.Record {
		args = append(args, "--no-record")
	}
	if q.Refresh != nil && !*q.Refresh {
		args = append(args, "--no-refresh")
	}
	return args, nil
}

// Job states.
const (
	Running = "running"
	Done    = "done"    // the runner ended well; Run names the stored run
	Failed  = "failed"  // the runner ended with an error; the log says why
	Stopped = "stopped" // stopped from the UI; nothing is stored
)

// maxLog is the most log lines a job keeps.
const maxLog = 2000

// JobView is a job as the API answers it.
type JobView struct {
	ID       int               `json:"id"`
	Case     string            `json:"case"`
	Args     []string          `json:"args"`
	Started  string            `json:"started"`
	State    string            `json:"state"`
	Run      *int64            `json:"run"`
	Events   []json.RawMessage `json:"events,omitempty"`
	Log      []string          `json:"log,omitempty"`
	ExitCode *int              `json:"exit_code"`
}

// Job is a run the UI started.
type Job struct {
	JobView
	mu       sync.Mutex
	cmd      *exec.Cmd
	stopped  bool
	waiters  []chan struct{}
	logTotal int
}

// Jobs are the runs the UI started since the server started; they are not kept across restarts, their
// stored runs are.
type Jobs struct {
	// Command builds the runner's process; tests replace it.
	Command func(args []string) *exec.Cmd
	mu      sync.Mutex
	list    []*Job
}

// NewJobs runs the eval binary at exe from the repository's root.
func NewJobs(exe, repo string) *Jobs {
	return &Jobs{Command: func(args []string) *exec.Cmd {
		cmd := exec.Command(exe, args...) //nolint:gosec // G204: the eval binary itself, with arguments it validates
		cmd.Dir = repo
		return cmd
	}}
}

// Start runs the runner for benchmark ("role/name"). Only one job of a case runs at a time.
func (js *Jobs) Start(benchmark string, q RunRequest) (*Job, error) {
	args, err := q.Args(benchmark)
	if err != nil {
		return nil, err
	}
	js.mu.Lock()
	defer js.mu.Unlock()
	for _, j := range js.list {
		if j.Case == benchmark && j.state() == Running {
			return nil, fmt.Errorf("%s is already running as job %d", benchmark, j.ID)
		}
	}
	cmd := js.Command(args)
	// Its own process group, so stopping it reaches every process it started: sudo relays the signal to the
	// sessions it runs as orlab.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	j := &Job{JobView: JobView{
		ID: len(js.list) + 1, Case: benchmark, Args: args, Started: time.Now().UTC().Format(time.RFC3339),
		State: Running, Events: []json.RawMessage{}, Log: []string{},
	}, cmd: cmd}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	js.list = append(js.list, j)
	var reading sync.WaitGroup
	reading.Add(2)
	go func() { defer reading.Done(); j.read(stdout, false) }()
	go func() { defer reading.Done(); j.read(stderr, true) }()
	go func() {
		reading.Wait()
		err := cmd.Wait()
		j.mu.Lock()
		code := cmd.ProcessState.ExitCode()
		j.ExitCode = &code
		switch {
		case j.stopped:
			j.State = Stopped
		case err != nil:
			j.State = Failed
		default:
			j.State = Done
		}
		j.wake()
		j.mu.Unlock()
	}()
	return j, nil
}

// read takes the runner's output line by line: a progress event on stderr is kept as an event (and a stored
// event names the run), anything else as a log line.
func (j *Job) read(r io.Reader, events bool) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := sc.Text()
		j.mu.Lock()
		var e struct {
			Event string `json:"event"`
			Run   *int64 `json:"run"`
		}
		if events && strings.HasPrefix(line, `{"`) && json.Unmarshal([]byte(line), &e) == nil && e.Event != "" {
			j.Events = append(j.Events, json.RawMessage(line))
			if e.Event == "stored" {
				j.Run = e.Run
			}
		} else {
			j.Log = append(j.Log, line)
			j.logTotal++
			if len(j.Log) > maxLog {
				j.Log = j.Log[len(j.Log)-maxLog:]
			}
		}
		j.wake()
		j.mu.Unlock()
	}
}

// wake tells every waiter something changed; j.mu is held.
func (j *Job) wake() {
	for _, w := range j.waiters {
		close(w)
	}
	j.waiters = nil
}

// changed is closed at the job's next change.
func (j *Job) changed() <-chan struct{} {
	j.mu.Lock()
	defer j.mu.Unlock()
	w := make(chan struct{})
	if j.State != Running {
		close(w)
		return w
	}
	j.waiters = append(j.waiters, w)
	return w
}

func (j *Job) state() string {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.State
}

// Stop ends a running job: SIGTERM to its process group. The run it was making is not stored.
func (j *Job) Stop() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.State != Running {
		return fmt.Errorf("job %d is %s", j.ID, j.State)
	}
	j.stopped = true
	return syscall.Kill(-j.cmd.Process.Pid, syscall.SIGTERM)
}

// snapshot is a copy of the job to encode, how many events it has, and how many log lines it ever had.
func (j *Job) snapshot() (JobView, int, int) {
	j.mu.Lock()
	defer j.mu.Unlock()
	c := j.JobView
	c.Events = append([]json.RawMessage{}, j.Events...)
	c.Log = append([]string{}, j.Log...)
	return c, len(j.Events), j.logTotal
}

// View is the job as the API answers it, now.
func (j *Job) View() JobView {
	v, _, _ := j.snapshot()
	return v
}

// Get is a job by id.
func (js *Jobs) Get(id int) (*Job, bool) {
	js.mu.Lock()
	defer js.mu.Unlock()
	if id < 1 || id > len(js.list) {
		return nil, false
	}
	return js.list[id-1], true
}

// All lists the jobs, newest first.
func (js *Jobs) All() []*Job {
	js.mu.Lock()
	defer js.mu.Unlock()
	out := make([]*Job, 0, len(js.list))
	for i := len(js.list) - 1; i >= 0; i-- {
		out = append(out, js.list[i])
	}
	return out
}

func (s Server) startRun(w http.ResponseWriter, r *http.Request) {
	role, name := r.PathValue("role"), r.PathValue("name")
	if _, err := s.loadCase(role, name); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	var q RunRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&q); err != nil {
		writeError(w, http.StatusBadRequest, "the body must be a JSON run request: "+err.Error())
		return
	}
	j, err := s.Jobs.Start(role+"/"+name, q)
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	c, _, _ := j.snapshot()
	w.WriteHeader(http.StatusAccepted)
	writeJSON(w, &c)
}

func (s Server) job(w http.ResponseWriter, r *http.Request) (*Job, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	j, ok := s.Jobs.Get(id)
	if err != nil || !ok {
		writeError(w, http.StatusNotFound, "no job "+r.PathValue("id"))
		return nil, false
	}
	return j, true
}

func (s Server) listJobs(w http.ResponseWriter, _ *http.Request) {
	out := []JobView{}
	for _, j := range s.Jobs.All() {
		c, _, _ := j.snapshot()
		c.Events, c.Log = nil, nil
		out = append(out, c)
	}
	writeJSON(w, map[string]any{"jobs": out})
}

func (s Server) getJob(w http.ResponseWriter, r *http.Request) {
	if j, ok := s.job(w, r); ok {
		c, _, _ := j.snapshot()
		writeJSON(w, &c)
	}
}

func (s Server) stopJob(w http.ResponseWriter, r *http.Request) {
	j, ok := s.job(w, r)
	if !ok {
		return
	}
	if err := j.Stop(); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	c, _, _ := j.snapshot()
	writeJSON(w, &c)
}

// streamJob is the job's progress as server-sent events: every event so far, then each new one, as `progress`
// messages; log lines as `log`; and its end as `end`, with the job.
func (s Server) streamJob(w http.ResponseWriter, r *http.Request) {
	j, ok := s.job(w, r)
	if !ok {
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming is not supported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	events, logs := 0, 0
	for {
		changed := j.changed()
		c, ne, nl := j.snapshot()
		for _, e := range c.Events[events:ne] {
			fmt.Fprintf(w, "event: progress\ndata: %s\n\n", e)
		}
		for _, l := range c.Log[max(0, len(c.Log)-(nl-logs)):] { // the lines since the last message, of those kept
			b, _ := json.Marshal(l)
			fmt.Fprintf(w, "event: log\ndata: %s\n\n", b)
		}
		events, logs = ne, nl
		if c.State != Running {
			c.Events, c.Log = nil, nil
			b, _ := json.Marshal(&c)
			fmt.Fprintf(w, "event: end\ndata: %s\n\n", b)
			flusher.Flush()
			return
		}
		flusher.Flush()
		select {
		case <-changed:
		case <-r.Context().Done():
			return
		}
	}
}
