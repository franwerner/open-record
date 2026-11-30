package setup

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
	"github.com/franwerner/open-record/internal/infra/qmd"
)

// answers --version and nothing else, which is the shape of a qmd whose native
// database bindings are missing — the failure this reported as healthy.
const brokenQmd = `
case "$1" in
  --version|-v) echo "qmd 2.8.3-mate.4 (e5171c6)"; exit 0 ;;
  *) echo "Error: Could not locate the bindings file." >&2; exit 1 ;;
esac
`

// query answers with a valid, empty result on purpose: this stub's whole
// reason for existing here is to isolate the capabilities read as the one
// point of failure, and a query that also failed to parse would report
// "unavailable" instead, masking the "lexical-only" case this is for. It has
// no `capabilities` arm at all — the fallback below answers with `exit 0` and
// no output, which is not valid JSON, and is exactly what a qmd release that
// predates the subcommand does for anything it does not recognise.
const workingQmd = `
case "$1" in
  --version|-v) echo "qmd 2.8.3-mate.4 (e5171c6)"; exit 0 ;;
  status) echo "QMD Status"; echo "Index: /tmp/index.sqlite"; exit 0 ;;
  query) echo "[]"; exit 0 ;;
  *) exit 0 ;;
esac
`

// usable, but not the version openrecord pins and was tested against.
const olderQmd = `
case "$1" in
  --version|-v) echo "qmd 2.5.3"; exit 0 ;;
  status) echo "QMD Status"; exit 0 ;;
  *) exit 0 ;;
esac
`

type qmdReport struct {
	Installed bool     `json:"installed"`
	Usable    *bool    `json:"usable"`
	Path      string   `json:"path"`
	Version   string   `json:"version"`
	Pinned    string   `json:"pinned_version"`
	Project   string   `json:"project"`
	Needs     []string `json:"collections_needed"`
	Note      string   `json:"note"`
}

// A binary that answers --version and dies on everything else is not installed
// in any sense a caller cares about, and the next thing the skill tells them to
// do will fail.
func TestQmdStatusSeparatesPresentFromUsable(t *testing.T) {
	repo := harness.Project(t)

	t.Run("broken", func(t *testing.T) {
		_, stdout, _ := harness.RunWith(t, repo, harness.StubQmd(t, brokenQmd), "qmd", "status")
		report := harness.Decode[qmdReport](t, stdout)

		if report.Usable == nil {
			t.Fatalf("the report says nothing about whether qmd works: %s", stdout)
		}
		if *report.Usable {
			t.Errorf("a qmd that fails every command it is given is reported as usable: %s", stdout)
		}
		if report.Note == "" {
			t.Errorf("nothing tells the caller what to do about it: %s", stdout)
		}
	})

	t.Run("working", func(t *testing.T) {
		_, stdout, _ := harness.RunWith(t, repo, harness.StubQmd(t, workingQmd), "qmd", "status")
		report := harness.Decode[qmdReport](t, stdout)

		if !report.Installed || report.Usable == nil || !*report.Usable {
			t.Errorf("a working qmd is not reported as usable: %s", stdout)
		}
	})

	t.Run("absent", func(t *testing.T) {
		_, stdout, _ := harness.RunWith(t, repo, harness.StubQmd(t, ""), "qmd", "status")
		report := harness.Decode[qmdReport](t, stdout)

		if report.Installed {
			t.Errorf("qmd is not on this PATH and was reported as installed: %s", stdout)
		}
		if !strings.Contains(report.Note, "not installed") {
			t.Errorf("the note does not say it is absent: %s", stdout)
		}
	})
}

// openrecord pins the version it was tested against. Reporting the installed
// one without it leaves the caller unable to tell they are running something
// else — which is the state the installer's presence check produces.
func TestQmdStatusNamesThePinnedVersion(t *testing.T) {
	repo := harness.Project(t)
	_, stdout, _ := harness.RunWith(t, repo, harness.StubQmd(t, olderQmd), "qmd", "status")
	report := harness.Decode[qmdReport](t, stdout)

	if report.Pinned == "" {
		t.Fatalf("the report does not say which version openrecord pins: %s", stdout)
	}
	if strings.Contains(report.Version, report.Pinned) {
		t.Fatalf("the stub should not be the pinned version: %s", stdout)
	}
	if report.Note == "" {
		t.Errorf("a version that is not the pinned one goes unremarked: %s", stdout)
	}
}

// The documented remedy for a broken qmd is `openrecord qmd install`. Short-
// circuiting on presence means there is no way forward from a broken one
// through openrecord's own commands.
func TestQmdInstallDoesNotShortCircuitOnABrokenInstall(t *testing.T) {
	repo := harness.Project(t)
	// No npm on this PATH either, so the install cannot actually run — what is
	// asserted is that it *tried*, rather than reporting nothing to do.
	code, stdout, stderr := harness.RunWith(t, repo, harness.StubQmd(t, brokenQmd), "qmd", "install")

	if code == harness.ExitOK && strings.Contains(stdout, "nothing to do") {
		t.Errorf("a broken qmd was reported as already installed: %s", stdout)
	}
	if !strings.Contains(stdout+stderr, "npm") {
		t.Errorf("it did not get as far as needing npm: %s%s", stdout, stderr)
	}
}

// A working install that is simply not the pinned version is a different case:
// replacing it silently is worse than saying so, so it reports and stops unless
// it is told to go ahead.
func TestQmdInstallReportsAVersionMismatchAndStops(t *testing.T) {
	repo := harness.Project(t)

	code, stdout, _ := harness.RunWith(t, repo, harness.StubQmd(t, olderQmd), "qmd", "install")
	if code != harness.ExitOK {
		t.Fatalf("a usable qmd made install fail: %s", stdout)
	}
	if !strings.Contains(stdout, "pinned") && !strings.Contains(stdout, "--force") {
		t.Errorf("the mismatch is not reported, or no way forward is offered: %s", stdout)
	}

	// And --force is that way forward: it stops declining, and then fails on
	// npm being absent rather than on there being nothing to do.
	_, forced, forcedErr := harness.RunWith(t, repo, harness.StubQmd(t, olderQmd), "qmd", "install", "--force")
	if strings.Contains(forced, "nothing to do") {
		t.Errorf("--force still declined: %s", forced)
	}
	if !strings.Contains(forced+forcedErr, "npm") {
		t.Errorf("--force did not proceed to the install: %s%s", forced, forcedErr)
	}
}

// The collections a project needs come from its own declaration, and that
// answer does not depend on qmd being there at all.
func TestQmdStatusNamesTheCollectionsWithoutQmd(t *testing.T) {
	repo := harness.Project(t)
	_, stdout, _ := harness.RunWith(t, repo, harness.StubQmd(t, ""), "qmd", "status")
	report := harness.Decode[qmdReport](t, stdout)

	want := []string{
		"project-decisions-api",
		"project-decisions-cli",
		"project-decisions-root",
		"project-decisions-web",
		"project-specs",
	}
	if strings.Join(report.Needs, ",") != strings.Join(want, ",") {
		t.Errorf("collections = %v, want %v", report.Needs, want)
	}
}

// qmd is required now: absent, it fails before any Jev request, naming the
// fix.
func TestSearchFailsWithoutQmd(t *testing.T) {
	repo := harness.Project(t)
	env := harness.MergeEnv(harness.StubQmd(t, ""), harness.StubJev(t, nil, 0.5))

	code, stdout, stderr := harness.RunWith(t, repo, env, "search", "--for", "decisions/api",
		"--literal", "rate limit", "--semantic", "rate limiting", "--context", "a test")
	if code == harness.ExitOK {
		t.Fatal("search ran with no qmd on the PATH")
	}
	if stdout != "" {
		t.Errorf("a failing search wrote to stdout: %s", stdout)
	}
	result := harness.Decode[harness.Finding](t, stderr)
	if result.Code != "qmd-unavailable" || !strings.Contains(result.Message, "qmd install") {
		t.Errorf("stderr = %+v, want qmd-unavailable naming `openrecord qmd install`", result)
	}
}

// workingQmd — this file's own stub predating the capabilities subcommand —
// answers `capabilities --json` with exit 0 and no output, which does not
// parse as JSON. embeddings are required now, so this is a hard failure
// rather than a silent degrade to the literal pass alone.
func TestSearchFailsWhenEmbeddingsAreUnavailable(t *testing.T) {
	repo := harness.Project(t)
	env := harness.MergeEnv(harness.StubQmd(t, workingQmd), harness.StubJev(t, nil, 0.5))

	code, stdout, stderr := harness.RunWith(t, repo, env, "search", "--for", "decisions/api",
		"--literal", "rate limit", "--semantic", "rate limiting", "--context", "a test")
	if code == harness.ExitOK {
		t.Fatal("search ran with embeddings unavailable")
	}
	if stdout != "" {
		t.Errorf("a failing search wrote to stdout: %s", stdout)
	}
	result := harness.Decode[harness.Finding](t, stderr)
	if result.Code != "qmd-unavailable" || !strings.Contains(result.Message, "qmd status") {
		t.Errorf("stderr = %+v, want qmd-unavailable naming `openrecord qmd status`", result)
	}
}

func sorted(values []string) []string {
	out := append([]string{}, values...)
	sort.Strings(out)
	return out
}

// qmdIndexReport mirrors what `qmd index` writes to stdout — declared here
// rather than imported, the same reasoning e2e/harness gives for every
// other output shape in this package.
type qmdIndexReport struct {
	Project         string   `json:"project"`
	ProjectIndexDir string   `json:"project_index_dir"`
	Rebuilt         bool     `json:"rebuilt"`
	Added           []string `json:"added"`
	Kept            []string `json:"kept"`
	Embedded        bool     `json:"embedded"`
}

// TestQmdCallsCarryPinnedPathsAcrossIndexSearchAndStatus is scenario (a):
// every qmd subprocess call across `qmd index`, `search` and `qmd status`
// sees the same pinned QMD_CONFIG_DIR and INDEX_PATH, regardless of which
// command triggered it.
func TestQmdCallsCarryPinnedPathsAcrossIndexSearchAndStatus(t *testing.T) {
	repo := harness.Project(t)
	logPath := filepath.Join(t.TempDir(), "qmd.log")
	qmdEnv := harness.StubQmd(t, harness.QmdIndexingStub(logPath))

	harness.MustRunWith(t, repo, qmdEnv, "qmd", "index")

	env := harness.MergeEnv(qmdEnv, harness.StubJev(t, nil, 0.5))
	code, _, stderr := harness.RunWith(t, repo, env, "search", "--for", "decisions/api",
		"--literal", "rate limit", "--semantic", "rate limiting", "--context", "a test")
	if code != harness.ExitOK {
		t.Fatalf("search failed: %s", stderr)
	}

	harness.MustRunWith(t, repo, qmdEnv, "qmd", "status")

	wantDir := filepath.Join(repo, ".openrecord", ".qmd")
	wantIndex := filepath.Join(wantDir, "index.sqlite")
	lines := harness.QmdLogLines(t, logPath)
	if len(lines) == 0 {
		t.Fatal("no qmd call was ever logged")
	}
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			t.Fatalf("logged line has too few fields: %q", line)
		}
		if fields[1] != wantDir {
			t.Errorf("%s: QMD_CONFIG_DIR = %q, want %q", fields[0], fields[1], wantDir)
		}
		if fields[2] != wantIndex {
			t.Errorf("%s: INDEX_PATH = %q, want %q", fields[0], fields[2], wantIndex)
		}
	}
}

// TestQmdIndexFreshAddsEveryDeclaredCollectionThenEmbeds is scenario (f),
// the fresh case: e2e/fixture/project declares four components plus specs, none of
// them registered yet, and every one of them has a real source directory.
func TestQmdIndexFreshAddsEveryDeclaredCollectionThenEmbeds(t *testing.T) {
	repo := harness.Project(t)
	logPath := filepath.Join(t.TempDir(), "qmd.log")
	qmdEnv := harness.StubQmd(t, harness.QmdIndexingStub(logPath))

	report := harness.Decode[qmdIndexReport](t, harness.MustRunWith(t, repo, qmdEnv, "qmd", "index"))
	if report.Rebuilt {
		t.Error("a fresh run reported rebuilt = true")
	}
	if !report.Embedded {
		t.Error("embedded = false")
	}
	if len(report.Kept) != 0 {
		t.Errorf("kept = %v, want none on a fresh index", report.Kept)
	}

	proj := filepath.Base(repo)
	want := sorted([]string{
		qmd.DecisionsCollection(proj, "api"),
		qmd.DecisionsCollection(proj, "cli"),
		qmd.DecisionsCollection(proj, "root"),
		qmd.DecisionsCollection(proj, "web"),
		qmd.SpecsCollection(proj),
	})
	if got := strings.Join(sorted(report.Added), ","); got != strings.Join(want, ",") {
		t.Fatalf("added = %v, want %v", report.Added, want)
	}
	if _, err := os.Stat(filepath.Join(repo, ".openrecord", ".qmd")); err != nil {
		t.Error("qmd index did not create .openrecord/.qmd")
	}
}

// TestQmdIndexIdempotentReRunAddsOnlyTheNewComponent is scenario (f), the
// re-run case: a component declared after the first index run is the only
// thing a second run adds; everything else is reported kept.
func TestQmdIndexIdempotentReRunAddsOnlyTheNewComponent(t *testing.T) {
	repo := harness.Project(t)
	logPath := filepath.Join(t.TempDir(), "qmd.log")
	qmdEnv := harness.StubQmd(t, harness.QmdIndexingStub(logPath))

	harness.MustRunWith(t, repo, qmdEnv, "qmd", "index")
	harness.MustRun(t, repo, "component", "add", "docs", "--path", "docs", "--title", "Docs", "--description", "d")

	report := harness.Decode[qmdIndexReport](t, harness.MustRunWith(t, repo, qmdEnv, "qmd", "index"))
	proj := filepath.Base(repo)

	wantAdded := []string{qmd.DecisionsCollection(proj, "docs")}
	if strings.Join(report.Added, ",") != strings.Join(wantAdded, ",") {
		t.Fatalf("second run added = %v, want exactly %v", report.Added, wantAdded)
	}
	wantKept := sorted([]string{
		qmd.DecisionsCollection(proj, "api"),
		qmd.DecisionsCollection(proj, "cli"),
		qmd.DecisionsCollection(proj, "root"),
		qmd.DecisionsCollection(proj, "web"),
		qmd.SpecsCollection(proj),
	})
	if got := strings.Join(sorted(report.Kept), ","); got != strings.Join(wantKept, ",") {
		t.Fatalf("second run kept = %v, want %v", report.Kept, wantKept)
	}
	if !report.Embedded {
		t.Error("the second run did not embed")
	}
}

// TestQmdIndexRebuildRecreatesEverythingAndPicksUpTheEnvModel is scenario
// (f), the --rebuild case: the whole index is destroyed and rebuilt, and
// the model embed sees is whatever `.env` names now, not whatever it was
// when the index was first built.
func TestQmdIndexRebuildRecreatesEverythingAndPicksUpTheEnvModel(t *testing.T) {
	repo := harness.Project(t)
	logPath := filepath.Join(t.TempDir(), "qmd.log")
	qmdEnv := harness.StubQmd(t, harness.QmdIndexingStub(logPath))

	harness.MustRunWith(t, repo, qmdEnv, "qmd", "index")

	envDir := filepath.Join(repo, ".openrecord")
	if err := os.WriteFile(filepath.Join(envDir, ".env"), []byte("QMD_EMBED_MODEL=from-dotenv\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	report := harness.Decode[qmdIndexReport](t, harness.MustRunWith(t, repo, qmdEnv, "qmd", "index", "--rebuild"))
	if !report.Rebuilt {
		t.Error("rebuilt = false")
	}
	proj := filepath.Base(repo)
	want := sorted([]string{
		qmd.DecisionsCollection(proj, "api"),
		qmd.DecisionsCollection(proj, "cli"),
		qmd.DecisionsCollection(proj, "root"),
		qmd.DecisionsCollection(proj, "web"),
		qmd.SpecsCollection(proj),
	})
	if got := strings.Join(sorted(report.Added), ","); got != strings.Join(want, ",") {
		t.Fatalf("rebuild added = %v, want everything re-added: %v", report.Added, want)
	}

	embedModel := ""
	for _, line := range harness.QmdLogLines(t, logPath) {
		fields := strings.Fields(line)
		if len(fields) >= 4 && fields[0] == "embed" {
			embedModel = fields[3]
		}
	}
	if embedModel != "from-dotenv" {
		t.Errorf("embed saw QMD_EMBED_MODEL = %q, want %q", embedModel, "from-dotenv")
	}

	// The store and .env survive — only .qmd/ was destroyed.
	if _, err := os.Stat(filepath.Join(envDir, "components.json")); err != nil {
		t.Error("the components file did not survive --rebuild")
	}
	if _, err := os.Stat(filepath.Join(envDir, ".env")); err != nil {
		t.Error(".env did not survive --rebuild")
	}
}

// TestQmdIndexWithNoComponentsWritesNothing is scenario (g): a project with
// no components file fails before any write at all, and before qmd is ever
// invoked — the stub's log stays empty.
func TestQmdIndexWithNoComponentsWritesNothing(t *testing.T) {
	repo := harness.Bare(t)
	logPath := filepath.Join(t.TempDir(), "qmd.log")
	qmdEnv := harness.StubQmd(t, harness.QmdIndexingStub(logPath))

	code, _, stderr := harness.RunWith(t, repo, qmdEnv, "qmd", "index")
	if code == harness.ExitOK {
		t.Fatal("qmd index with no declared components was accepted")
	}
	result := harness.Decode[harness.Finding](t, stderr)
	if result.Code != "usage" {
		t.Errorf("code = %q, want usage", result.Code)
	}
	if _, err := os.Stat(filepath.Join(repo, ".openrecord", ".qmd")); err == nil {
		t.Error("qmd index wrote .openrecord/.qmd despite failing before any write")
	}
	if _, err := os.Stat(filepath.Join(repo, ".openrecord", ".gitignore")); err == nil {
		t.Error("qmd index wrote .openrecord/.gitignore despite failing before any write")
	}
	if _, err := os.Stat(logPath); err == nil {
		t.Error("qmd was called despite no components being declared")
	}
}
