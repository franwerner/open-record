package setup

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// A usable qmd is left alone without --force, pinned or not.
func TestQmdInstallLeavesAUsableQmdAlone(t *testing.T) {
	for _, pinned := range []bool{true, false} {
		project := &fakeProject{probe: QmdState{Installed: true, Usable: usable(true), Path: "/bin/qmd", Version: "v", Pinned: pinned}}
		q := &fakeQmd{node: true, project: project}
		report, err := QmdInstall(Deps{Qmd: q}, QmdInstallInput{})
		if err != nil {
			t.Fatal(err)
		}
		if q.installs != 0 {
			t.Errorf("pinned=%v: installed over a usable qmd without --force", pinned)
		}
		note, _ := report["note"].(string)
		if pinned && note != "already installed and it is the pinned version; nothing to do" {
			t.Errorf("pinned: note = %q", note)
		}
		if !pinned && !strings.Contains(note, "re-run with --force to install 9.9.9") {
			t.Errorf("not pinned: note = %q", note)
		}
		if report["usable"] != true || report["path"] != "/bin/qmd" || report["pinned_version"] != "9.9.9" {
			t.Errorf("report = %v", report)
		}
	}
}

// Absent, broken, or forced: it installs, and reports what is there after.
func TestQmdInstallInstallsAndReportsWhatIsThereAfter(t *testing.T) {
	states := map[string]QmdState{
		"absent": {},
		"broken": {Installed: true, Usable: usable(false)},
		"forced": {Installed: true, Usable: usable(true), Pinned: true},
	}
	for name, state := range states {
		project := &fakeProject{probe: state, check: QmdState{Installed: true, Path: "/new/qmd", Version: "9.9.9"}}
		q := &fakeQmd{node: true, project: project}
		report, err := QmdInstall(Deps{Qmd: q}, QmdInstallInput{Force: name == "forced"})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if q.installs != 1 {
			t.Errorf("%s: installs = %d, want 1", name, q.installs)
		}
		if report["path"] != "/new/qmd" || report["next"] != "re-deploy the skills with `openrecord deploy`" {
			t.Errorf("%s: report = %v", name, report)
		}
		if _, has := report["usable"]; has {
			t.Errorf("%s: report carries usable, which nothing asked after the install", name)
		}
	}
}

func TestQmdInstallFailures(t *testing.T) {
	_, err := QmdInstall(Deps{Qmd: &fakeQmd{project: &fakeProject{}}}, QmdInstallInput{})
	wantUsage(t, err, "npm is required to install qmd.tgz and is not on the PATH")

	_, err = QmdInstall(Deps{Qmd: &fakeQmd{node: true, installErr: errors.New("exit 1"), project: &fakeProject{}}}, QmdInstallInput{})
	wantUsage(t, err, "installing qmd.tgz failed: exit 1")

	_, err = QmdInstall(Deps{Qmd: &fakeQmd{node: true, project: &fakeProject{}}}, QmdInstallInput{})
	wantUsage(t, err, "the install reported success but qmd is not on the PATH")
}

// The directory is made ready before the probe that decides whether to
// install; one that cannot be prepared stops before qmd or npm runs.
func TestQmdInstallPreparesTheDirectoryBeforeProbing(t *testing.T) {
	project := &fakeProject{probe: QmdState{Installed: true, Usable: usable(true), Pinned: true}}
	if _, err := QmdInstall(Deps{Qmd: &fakeQmd{node: true, project: project}}, QmdInstallInput{}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(project.calls, []string{"prepare", "probe"}) {
		t.Errorf("calls = %v, want prepare then probe", project.calls)
	}

	broken := &fakeProject{dir: "/abs/.qmd", prepareErr: errors.New("read-only file system")}
	q := &fakeQmd{node: true, project: broken}
	_, err := QmdInstall(Deps{Qmd: q}, QmdInstallInput{Force: true})
	wantUsage(t, err, "preparing /abs/.qmd: read-only file system")
	if !reflect.DeepEqual(broken.calls, []string{"prepare"}) || q.installs != 0 {
		t.Errorf("calls = %v, installs = %d; want only prepare and no install", broken.calls, q.installs)
	}

	resolveErr := errors.New("resolving --repo: boom")
	if _, err := QmdInstall(Deps{Qmd: &fakeQmd{projectErr: resolveErr}}, QmdInstallInput{}); !errors.Is(err, resolveErr) {
		t.Errorf("err = %v, want the project's own error unchanged", err)
	}
}
