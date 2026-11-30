package setup

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func indexQmd() (*fakeQmd, *fakeProject) {
	project := &fakeProject{dir: "/abs/.qmd", probe: QmdState{Installed: true, Usable: usable(true)}}
	return &fakeQmd{installed: true, project: project}, project
}

// Nothing is touched before the store is declared and qmd is on the PATH.
func TestQmdIndexRefusesBeforeWritingAnything(t *testing.T) {
	q, project := indexQmd()
	undeclared := t.TempDir()
	_, err := QmdIndex(Deps{Qmd: q}, QmdIndexInput{Repo: undeclared})
	wantUsage(t, err, "")
	if len(project.calls) != 0 {
		t.Errorf("calls = %v on an undeclared store", project.calls)
	}

	repo := declaredRepo(t, []string{"api"})
	q.installed = false
	_, err = QmdIndex(Deps{Qmd: q}, QmdIndexInput{Repo: repo})
	wantUsage(t, err, "qmd is not installed; install it with `openrecord qmd install`")
	if len(project.calls) != 0 {
		t.Errorf("calls = %v with qmd absent", project.calls)
	}
	if _, statErr := os.Stat(filepath.Join(repo, ".openrecord", ".gitignore")); statErr == nil {
		t.Error("protected .env although qmd is absent")
	}
}

func TestQmdIndexRefusesAQmdThatDoesNotRun(t *testing.T) {
	q, project := indexQmd()
	project.probe = QmdState{Installed: true, Usable: usable(false)}
	_, err := QmdIndex(Deps{Qmd: q}, QmdIndexInput{Repo: declaredRepo(t, []string{"api"})})
	wantUsage(t, err, "qmd is on the PATH but does not run")
	if want := []string{"prepare", "probe"}; !reflect.DeepEqual(project.calls, want) {
		t.Errorf("calls = %v, want %v", project.calls, want)
	}
}

// Adds what is missing and has a source directory, skips what has none,
// keeps what is registered (then updates it), reports the rest as
// unmanaged, and always embeds last.
func TestQmdIndexRegistersExactlyWhatIsMissing(t *testing.T) {
	q, project := indexQmd()
	project.registered = []string{"zz-foreign", "proj-decisions-api", "aa-foreign"}
	repo := declaredRepo(t, []string{"api", "web", "cli"}, "web")
	report, err := QmdIndex(Deps{Qmd: q}, QmdIndexInput{Repo: repo})
	if err != nil {
		t.Fatal(err)
	}
	want := QmdIndexReport{
		Project: "proj", ProjectIndexDir: "/abs/.qmd",
		Added:     []string{"proj-decisions-web"},
		Kept:      []string{"proj-decisions-api"},
		Skipped:   []QmdIndexSkip{{Collection: "proj-decisions-cli", Reason: "the source directory does not exist"}},
		Unmanaged: []string{"aa-foreign", "zz-foreign"},
		Embedded:  true,
	}
	// The specs directory exists only once a spec is written.
	if _, err := os.Stat(filepath.Join(repo, ".openrecord", "specs")); err != nil {
		want.Skipped = append(want.Skipped, QmdIndexSkip{Collection: "proj-specs", Reason: "the source directory does not exist"})
	} else {
		want.Added = append(want.Added, "proj-specs")
	}
	if !reflect.DeepEqual(report, want) {
		t.Errorf("report = %+v\nwant     %+v", report, want)
	}
	if wantCalls := []string{"prepare", "probe", "list", "add proj-decisions-web", "update", "embed"}; !reflect.DeepEqual(project.calls, wantCalls) {
		t.Errorf("calls = %v, want %v", project.calls, wantCalls)
	}
	ignore, err := os.ReadFile(filepath.Join(repo, ".openrecord", ".gitignore"))
	if err != nil || string(ignore) == "" {
		t.Errorf(".openrecord/.gitignore = %q, %v; want the .env protected", ignore, err)
	}
}

// --rebuild destroys the directory first; with nothing kept there is no
// update, and the report says it was rebuilt with empty lists, never null.
func TestQmdIndexRebuild(t *testing.T) {
	q, project := indexQmd()
	report, err := QmdIndex(Deps{Qmd: q}, QmdIndexInput{Repo: declaredRepo(t, []string{"api"}), Rebuild: true})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"reset", "prepare", "probe", "list", "embed"}; !reflect.DeepEqual(project.calls, want) {
		t.Errorf("calls = %v, want %v", project.calls, want)
	}
	if !report.Rebuilt || report.Added == nil || report.Kept == nil || report.Unmanaged == nil {
		t.Errorf("report = %+v", report)
	}
}
