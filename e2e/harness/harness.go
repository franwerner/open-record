// Package harness is what every e2e sub-package shares: the binary built from
// this working tree, the commands that drive it, and the shapes its output
// takes.
//
// Every other test in this repository builds the store it needs inline, which
// keeps those tests focused but means each one invents the smallest fixture that
// makes its assertion pass. That is how a renderer that drops wrapped prose, and
// one that quoted a state name twice, both stayed green: no unit fixture had a
// step long enough to wrap or a state name with a space in it.
//
// The e2e packages read e2e/fixture/project instead — an openrecord project of
// the shape a real one has, rebuilt from commands by e2e/fixture/seed.sh and
// checked in. A test there asserts against records somebody would plausibly
// write.
package harness

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Binary is the openrecord built from this working tree, shared by every test
// of the package whose TestMain called Main.
var Binary string

// UserConfig is the CLAUDE_CONFIG_DIR every test binary sees.
var UserConfig string

// root is the repository root, found by walking up to go.mod.
var root string

// Main is every e2e sub-package's TestMain: it points CLAUDE_CONFIG_DIR at a
// temporary directory, builds the binary once, runs the package's tests and
// removes both.
func Main(m *testing.M) {
	var err error
	root, err = findRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	dir, err := os.MkdirTemp("", "openrecord-e2e")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	Binary = filepath.Join(dir, "openrecord")

	// protect also writes the user's Claude Code settings (issue 19): every
	// binary these tests run must write them here, never into the real
	// ~/.claude of whoever runs the suite.
	UserConfig = filepath.Join(dir, "claude-config")
	if err := os.Setenv("CLAUDE_CONFIG_DIR", UserConfig); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// A suite run inside a Claude Code session must not behave as that
	// session: search and impact would grant it records (task 27). A test
	// that needs a session sets one itself.
	if err := os.Unsetenv("CLAUDE_CODE_SESSION_ID"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// Built rather than called in-process: the exit status and the split between
	// stdout and stderr are part of what these tests check, and both are wiring
	// that only exists once the binary is assembled.
	build := exec.Command("go", "build", "-o", Binary, "./cmd/openrecord")
	build.Dir = root
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "cannot build openrecord:", err)
		os.Exit(1)
	}

	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// findRoot walks up from the working directory (the test's package directory)
// to the directory holding go.mod.
func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod above the working directory")
		}
		dir = parent
	}
}

// Root is the repository root.
func Root() string { return root }

// fixture is the checked-in project every copy starts from.
func fixture() string { return filepath.Join(root, "e2e", "fixture", "project") }

const (
	ExitOK      = 0
	ExitFailure = 1
	ExitUsage   = 2
)

// Project copies the fixture somewhere writable and returns its path. A test
// that mutates the store mutates a copy, so the checked-in fixture stays the one
// thing every test can rely on.
func Project(t *testing.T) string {
	t.Helper()
	target := filepath.Join(t.TempDir(), "project")
	CopyTree(t, fixture(), target)
	return target
}

// Bare is an empty project: a source tree with no store at all, for the cases
// that are about a store not existing yet.
func Bare(t *testing.T) string {
	t.Helper()
	target := filepath.Join(t.TempDir(), "project")
	CopyTree(t, filepath.Join(fixture(), "src"), filepath.Join(target, "src"))
	return target
}

func CopyTree(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.Walk(from, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		target := filepath.Join(to, relative)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		source, err := os.Open(path) //nolint:gosec // G122: walks the checked-in fixture or a test's own temp dir, nothing an attacker controls
		if err != nil {
			return err
		}
		defer source.Close()
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		sink, err := os.Create(target)
		if err != nil {
			return err
		}
		defer sink.Close()
		_, err = io.Copy(sink, source)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Run invokes the binary against a project and returns everything a caller of
// this tool can actually see.
func Run(t *testing.T, repo string, args ...string) (int, string, string) {
	t.Helper()
	return RunWith(t, repo, nil, args...)
}

// RunWith is Run with the environment replaced: how a test decides which
// endpoints and keys the binary sees, and that it inherits nothing else.
func RunWith(t *testing.T, repo string, environment []string, args ...string) (int, string, string) {
	t.Helper()
	command := exec.Command(Binary, append([]string{"--repo", repo}, args...)...) //nolint:gosec // G204: runs the binary this harness built, with the test's arguments
	if environment != nil {
		command.Env = environment
	}
	var stdout, stderr strings.Builder
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	code := 0
	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatalf("running %v: %v", args, err)
	}
	return code, stdout.String(), stderr.String()
}

// MustRun fails the test if the command did not succeed, and returns stdout.
func MustRun(t *testing.T, repo string, args ...string) string {
	t.Helper()
	code, stdout, stderr := Run(t, repo, args...)
	if code != ExitOK {
		t.Fatalf("`openrecord %s` exited %d\nstdout: %s\nstderr: %s",
			strings.Join(args, " "), code, stdout, stderr)
	}
	return stdout
}

func Decode[T any](t *testing.T, raw string) T {
	t.Helper()
	var value T
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		t.Fatalf("output is not the JSON this command promises: %v\n%s", err, raw)
	}
	return value
}

type (
	Finding struct {
		Code     string `json:"code"`
		Severity string `json:"severity"`
		Path     string `json:"path"`
		Message  string `json:"message"`
	}
	Entry struct {
		Kind        string   `json:"kind"`
		Path        string   `json:"path"`
		Title       string   `json:"title"`
		Description string   `json:"description"`
		Status      string   `json:"status"`
		Components  []string `json:"components"`
	}
	MapReport struct {
		For     string  `json:"for"`
		Entries []Entry `json:"entries"`
	}
	ValidateReport struct {
		For      string    `json:"for"`
		Findings []Finding `json:"findings"`
	}
	SearchLiteral struct {
		Terms []string `json:"terms"`
		Line  int      `json:"line"`
		Text  string   `json:"text"`
		Hits  int      `json:"hits"`
	}
	SearchSemantic struct {
		Line int    `json:"line"`
		Text string `json:"text"`
	}
	SearchPart struct {
		Line int    `json:"line"`
		Text string `json:"text"`
	}
	SearchRecord struct {
		Path     string          `json:"path"`
		Literal  *SearchLiteral  `json:"literal,omitempty"`
		Semantic *SearchSemantic `json:"semantic,omitempty"`
		Part     *SearchPart     `json:"part,omitempty"`
	}
	SearchOutput struct {
		ID        string         `json:"id"`
		Model     string         `json:"model"`
		Records   []SearchRecord `json:"records"`
		Discarded []string       `json:"discarded"`
		Omitted   int            `json:"omitted"`
	}
	WriteReport struct {
		Written  *string   `json:"written"`
		Edited   *string   `json:"edited"`
		Path     string    `json:"path"`
		Section  string    `json:"section"`
		Warnings []Finding `json:"warnings"`
		Findings []Finding `json:"findings"`
	}
)

// FindingCodes is what a test asserts on: the code is the contract, the message
// is prose and may be improved.
func FindingCodes(findings []Finding) []string {
	codes := make([]string, 0, len(findings))
	for _, item := range findings {
		codes = append(codes, item.Code)
	}
	return codes
}

// JevInstructionTitle recovers the title (or, for a record with no title, its
// path) Jev was asked about from the instruction text runSearch sends — the
// quoted name right after `Record `.
var JevInstructionTitle = regexp.MustCompile(`Record "([^"]*)":`)

// StubJev starts a local Jev double scoring every question by the title its
// instruction names — looked up in scores, or fallback when absent — and
// returns the environment entries that point `search` at it with a key set.
// Combine with StubEmbeddings' environment via MergeEnv.
func StubJev(t *testing.T, scores map[string]float64, fallback float64) []string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Questions map[string]struct {
				Instructions string `json:"instructions"`
			} `json:"questions"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		answers := make(map[string]map[string]float64, len(body.Questions))
		for name, question := range body.Questions {
			score := fallback
			if match := JevInstructionTitle.FindStringSubmatch(question.Instructions); match != nil {
				if s, ok := scores[match[1]]; ok {
					score = s
				}
			}
			answers[name] = map[string]float64{"noul": score}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"answers": answers})
	}))
	t.Cleanup(server.Close)
	return []string{"OPENROUTER_API_KEY=a-key", "OPENRECORD_JEV_ENDPOINT=" + server.URL}
}

// FilterRuleLine is one rule line of a filter-model request: its number and
// its title.
var FilterRuleLine = regexp.MustCompile(`(?m)^(\d+)\. \S+ \| ([^|]*) \|`)

// StubFilter starts a local filter-model double that discards every rule
// whose title is in discard, and returns the environment entries that point
// `impact --for-review` at it with a key set. With raw set, it answers raw
// instead, whatever it is asked.
func StubFilter(t *testing.T, raw string, discard ...string) []string {
	t.Helper()
	drop := map[string]bool{}
	for _, title := range discard {
		drop[title] = true
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		answer := raw
		if answer == "" {
			numbers := []string{}
			for _, message := range body.Messages {
				if message.Role != "user" {
					continue
				}
				for _, line := range FilterRuleLine.FindAllStringSubmatch(message.Content, -1) {
					if drop[strings.TrimSpace(line[2])] {
						numbers = append(numbers, line[1])
					}
				}
			}
			answer = `{"discard": [` + strings.Join(numbers, ", ") + `]}`
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": answer}}}})
	}))
	t.Cleanup(server.Close)
	return []string{"OPENROUTER_API_KEY=a-key", "OPENRECORD_FILTER_ENDPOINT=" + server.URL}
}

// MergeEnv concatenates several environments built by StubEmbeddings and StubJev into
// the one slice runWith takes.
func MergeEnv(envs ...[]string) []string {
	var out []string
	for _, env := range envs {
		out = append(out, env...)
	}
	return out
}

func FindingsHaveError(findings []Finding) bool {
	for _, item := range findings {
		if item.Severity == "error" {
			return true
		}
	}
	return false
}

func HasCode(findings []Finding, code string) bool {
	for _, item := range findings {
		if item.Code == code {
			return true
		}
	}
	return false
}

// Contains reports whether needle is one of haystack.
func Contains(haystack []string, needle string) bool {
	for _, item := range haystack {
		if item == needle {
			return true
		}
	}
	return false
}
