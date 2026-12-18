// Package server is `eval ui`: a local HTTP server, on 127.0.0.1 only, with a JSON API over the results
// database and the case files of evals/, that serves the compiled UI of evals/ui/ (evals/README.md#the-ui).
// It never commits anything.
package server

import (
	"encoding/json"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/franwerner/open-record/evals/harness"
	"github.com/franwerner/open-record/evals/harness/results"
	"github.com/franwerner/open-record/evals/harness/workflow"
)

// Server answers the UI.
type Server struct {
	DB *results.DB
	// Cases is evals/cases/; UI is the compiled UI, evals/ui/dist/.
	Cases, UI string
	// Jobs are the runs started from the UI.
	Jobs *Jobs
	// Evals is evals/, whose case files and people's files the UI edits; Repo is the repository, whose git
	// status and diffs it reads.
	Evals, Repo string
	// AllowHosts are names, besides 127.0.0.1 and localhost, a request may be addressed to: the name of a proxy
	// on this machine that reaches the server, such as tailscale serve's (eval ui --allow-host).
	AllowHosts []string

	judges *judgeCache
}

// Handler is every route: /api/… and, for anything else, the compiled UI.
func (s Server) Handler() http.Handler {
	if s.judges == nil {
		s.judges = &judgeCache{}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/cases", s.cases)
	mux.HandleFunc("GET /api/cases/{role}/{name}/runs", s.runs)
	mux.HandleFunc("GET /api/cases/{role}/{name}", s.caseDetail)
	mux.HandleFunc("GET /api/runs/{id}", s.runDetail)
	mux.HandleFunc("GET /api/runs/{a}/compare/{b}", s.compare)
	mux.HandleFunc("GET /api/runs/{id}/trials/{n}", s.trial)
	mux.HandleFunc("POST /api/cases/{role}/{name}/run", s.startRun)
	mux.HandleFunc("GET /api/jobs", s.listJobs)
	mux.HandleFunc("GET /api/jobs/{id}", s.getJob)
	mux.HandleFunc("GET /api/jobs/{id}/events", s.streamJob)
	mux.HandleFunc("POST /api/jobs/{id}/stop", s.stopJob)
	mux.HandleFunc("GET /api/files", s.listFiles)
	mux.HandleFunc("GET /api/file", s.readFile)
	mux.HandleFunc("POST /api/file/lint", s.lintFile)
	mux.HandleFunc("POST /api/file/save", s.saveFile)
	mux.HandleFunc("POST /api/file/copy", s.copyCase)
	mux.HandleFunc("GET /api/git/status", s.gitStatus)
	mux.HandleFunc("GET /api/git/diff", s.gitDiff)
	mux.HandleFunc("GET /api/judge/queue", s.judgeQueue)
	mux.HandleFunc("POST /api/judge/review", s.judgeReview)
	mux.HandleFunc("GET /api/judge/agreement", s.judgeAgreement)
	mux.HandleFunc("GET /api/benchmarks", s.benchmarks)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "no such API route")
	})
	mux.HandleFunc("/", s.static)
	return s.localOnly(mux)
}

// localOnly refuses a request whose Host is not this machine's loopback: the server listens on 127.0.0.1
// only, and this also stops a page elsewhere reaching it through a name that resolves to 127.0.0.1. A request
// that acts must come from the UI's own page.
func (s Server) localOnly(next http.Handler) http.Handler {
	allowed := map[string]bool{"127.0.0.1": true, "localhost": true}
	for _, h := range s.AllowHosts {
		allowed[strings.TrimSuffix(h, ".")] = true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		if !allowed[host] {
			writeError(w, http.StatusForbidden, "only 127.0.0.1, localhost or a host given with --allow-host")
			return
		}
		// A request that acts (runs, stops, writes) must come from the UI itself: a page of another site can
		// send one to 127.0.0.1 too. A browser always names its page's origin; JSON is required so that a page
		// of another origin cannot send it without asking first (CORS preflight, which is never granted).
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if o := r.Header.Get("Origin"); o != "" && o != "http://"+r.Host && o != "https://"+r.Host {
				writeError(w, http.StatusForbidden, "requests that act come from the UI only")
				return
			}
			if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
				writeError(w, http.StatusUnsupportedMediaType, "requests that act send JSON")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// CaseRow is one case of the Cases screen.
type CaseRow struct {
	Role        string       `json:"role"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Kind        string       `json:"kind"`
	Error       string       `json:"error,omitempty"`
	Status      string       `json:"status"`
	Runs        int          `json:"runs"`
	Last        *results.Run `json:"last"`
	Trend       []TrendPoint `json:"trend"`
}

// TrendPoint is one recorded run in a case's trend, oldest first.
type TrendPoint struct {
	ID     int64    `json:"id"`
	Date   string   `json:"date"`
	Rate   *float64 `json:"rate"`
	Status string   `json:"status"`
	// CostUSD is the run's API-priced cost, nil when it kept no raw results.
	CostUSD *float64 `json:"cost_usd"`
}

// Overview lists every case file under root with what its recorded runs say: the status of the last one, and
// a point per run.
func Overview(db *results.DB, root string) ([]CaseRow, error) {
	recorded, err := db.Recorded("")
	if err != nil {
		return nil, err
	}
	byCase := map[string][]results.Run{}
	for _, r := range recorded {
		byCase[r.Benchmark] = append(byCase[r.Benchmark], r)
	}
	rows := []CaseRow{}
	for _, f := range harness.CaseFiles(root) {
		w := harness.LocateFile(filepath.Join(root, filepath.FromSlash(f)), root)
		row := CaseRow{Role: w.Group, Name: w.Name, Status: results.Never, Trend: []TrendPoint{}}
		if c, err := workflow.Load(w); err != nil {
			row.Error = err.Error()
		} else {
			row.Description, row.Kind = c.Description, c.Kind
		}
		runs := byCase[w.Group+"/"+w.Name]
		row.Runs = len(runs)
		for _, r := range runs {
			row.Trend = append(row.Trend, TrendPoint{ID: r.ID, Date: r.Date, Rate: results.Rate(r), Status: results.Status(r), CostUSD: r.CostUSD})
		}
		if len(runs) > 0 {
			last := runs[len(runs)-1]
			row.Last, row.Status = &last, results.Status(last)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func (s Server) cases(w http.ResponseWriter, _ *http.Request) {
	rows, err := Overview(s.DB, s.Cases)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]any{"cases": rows})
}

func (s Server) runs(w http.ResponseWriter, r *http.Request) {
	runs, err := s.DB.Runs(r.PathValue("role") + "/" + r.PathValue("name"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if runs == nil {
		runs = []results.Run{}
	}
	writeJSON(w, map[string]any{"runs": runs})
}

// static serves the compiled UI; a path that is not a file is the UI's own route, answered with index.html.
// Files are read through os.DirFS, which refuses any name leaving the UI's folder.
func (s Server) static(w http.ResponseWriter, r *http.Request) {
	ui := os.DirFS(s.UI)
	if _, err := fs.Stat(ui, "index.html"); err != nil {
		http.Error(w, "the UI is not built: run scripts/check.sh eval ui, which builds evals/ui/ first", http.StatusNotFound)
		return
	}
	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if info, err := fs.Stat(ui, name); err == nil && !info.IsDir() {
		http.FileServerFS(ui).ServeHTTP(w, r)
		return
	}
	http.ServeFileFS(w, r, ui, "index.html")
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v) //nolint:errchkjson // a client gone away is not an error of the server
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg}) //nolint:errchkjson // as writeJSON
}
