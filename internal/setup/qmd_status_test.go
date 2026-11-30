package setup

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/projectenv"
)

func statusOf(t *testing.T, repo string, state QmdState, registered ...string) (QmdReport, *fakeProject) {
	t.Helper()
	project := &fakeProject{dir: "/abs/.qmd", probe: state, registered: registered}
	report, err := QmdStatus(Deps{Qmd: &fakeQmd{project: project}}, QmdStatusInput{Repo: repo, Vars: projectenv.Merge(nil, nil)})
	if err != nil {
		t.Fatal(err)
	}
	return report, project
}

func TestQmdStatusListsMissingCollectionsWhenQmdRuns(t *testing.T) {
	repo := declaredRepo(t, []string{"api", "web"})
	report, _ := statusOf(t, repo, QmdState{Installed: true, Usable: usable(true), Version: "9.9.9", Pinned: true}, "proj-decisions-api")
	if want := []string{"proj-decisions-api", "proj-decisions-web", "proj-specs"}; !reflect.DeepEqual(report.Needs, want) {
		t.Errorf("needs = %v, want %v", report.Needs, want)
	}
	if want := []string{"proj-decisions-web", "proj-specs"}; !reflect.DeepEqual(report.Missing, want) {
		t.Errorf("missing = %v, want %v", report.Missing, want)
	}
	if report.Project != "proj" || report.ProjectIndexDir != "/abs/.qmd" || report.Pinned != "9.9.9" || report.Note != "" {
		t.Errorf("report = %+v", report)
	}
}

// The project's qmd directory is made ready before qmd is probed against
// it: a probe against a missing directory would report a working qmd as
// broken.
func TestQmdStatusPreparesTheDirectoryBeforeProbing(t *testing.T) {
	_, project := statusOf(t, declaredRepo(t, []string{"api"}), QmdState{Installed: true, Usable: usable(true), Pinned: true})
	if len(project.calls) < 2 || project.calls[0] != "prepare" || project.calls[1] != "probe" {
		t.Errorf("calls = %v, want prepare then probe first", project.calls)
	}
}

// A directory that cannot be prepared, or a project that cannot be
// resolved, stops the command before qmd runs at all.
func TestQmdStatusFailsBeforeProbingWhenTheDirectoryIsNotReady(t *testing.T) {
	project := &fakeProject{dir: "/abs/.qmd", prepareErr: errors.New("permission denied")}
	_, err := QmdStatus(Deps{Qmd: &fakeQmd{project: project}}, QmdStatusInput{Repo: t.TempDir(), Vars: projectenv.Merge(nil, nil)})
	wantUsage(t, err, "preparing /abs/.qmd: permission denied")
	if !reflect.DeepEqual(project.calls, []string{"prepare"}) {
		t.Errorf("calls = %v, want only prepare", project.calls)
	}

	resolveErr := errors.New("resolving --repo: boom")
	_, err = QmdStatus(Deps{Qmd: &fakeQmd{projectErr: resolveErr}}, QmdStatusInput{Repo: t.TempDir(), Vars: projectenv.Merge(nil, nil)})
	if !errors.Is(err, resolveErr) {
		t.Errorf("err = %v, want the project's own error unchanged", err)
	}
}

// Each note names the one thing between the caller and a working search,
// the most specific first.
func TestQmdStatusNotes(t *testing.T) {
	declared := declaredRepo(t, []string{"api"})
	cases := []struct {
		name  string
		repo  string
		state QmdState
		note  string
	}{
		{"not installed", declared, QmdState{}, "not installed"},
		{"not installed and undeclared", t.TempDir(), QmdState{}, "not installed"},
		{"does not run", declared, QmdState{Installed: true, Usable: usable(false)}, "does not run"},
		{"not pinned", declared, QmdState{Installed: true, Usable: usable(true), Version: "1.0"}, "not the version openrecord was built against (9.9.9)"},
		{"undeclared", t.TempDir(), QmdState{Installed: true, Usable: usable(true), Pinned: true}, "no components declared yet"},
	}
	for _, c := range cases {
		report, project := statusOf(t, c.repo, c.state)
		if !strings.Contains(report.Note, c.note) {
			t.Errorf("%s: note = %q, want it to contain %q", c.name, report.Note, c.note)
		}
		if c.state.Usable == nil || !*c.state.Usable {
			for _, call := range project.calls {
				if call == "list" {
					t.Errorf("%s: listed collections of a qmd that does not run", c.name)
				}
			}
		}
	}
}

// A listing that fails leaves Missing unknown rather than everything.
func TestQmdStatusLeavesMissingOutWhenListingFails(t *testing.T) {
	repo := declaredRepo(t, []string{"api"})
	project := &fakeProject{probe: QmdState{Installed: true, Usable: usable(true), Pinned: true}, listErr: errors.New("boom")}
	report, err := QmdStatus(Deps{Qmd: &fakeQmd{project: project}}, QmdStatusInput{Repo: repo, Vars: projectenv.Merge(nil, nil)})
	if err != nil {
		t.Fatal(err)
	}
	if report.Missing != nil {
		t.Errorf("missing = %v, want none when the listing failed", report.Missing)
	}
}

// Every fixed key has a source even when unset; another QMD_* key appears
// only when a layer sets it; QMD_CONFIG_DIR never does.
func TestQmdSources(t *testing.T) {
	vars := projectenv.Merge(
		[]string{"QMD_EMBED_MODEL=e", "QMD_EXTRA=x", "OTHER=y"},
		map[string]string{"QMD_OPENAI_API_KEY": "k", "QMD_CONFIG_DIR": "/elsewhere"},
	)
	sources := qmdSources(vars)
	want := map[string]string{
		"QMD_EMBED_MODEL": "env", "QMD_RERANK_MODEL": "unset", "QMD_GENERATE_MODEL": "unset",
		"QMD_OPENAI_BASE_URL": "unset", "QMD_OPENAI_API_KEY": "dotenv", "QMD_RERANK_URL": "unset",
		"QMD_RERANK_API_KEY": "unset", "QMD_FORCE_CPU": "unset", "QMD_LLAMA_GPU": "unset",
		"QMD_EXTRA": "env",
	}
	if !reflect.DeepEqual(sources, want) {
		t.Errorf("sources = %v, want %v", sources, want)
	}
}
