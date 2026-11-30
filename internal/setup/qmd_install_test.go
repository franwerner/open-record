package setup

import (
	"errors"
	"strings"
	"testing"
)

// A usable qmd is left alone without --force, pinned or not.
func TestQmdInstallLeavesAUsableQmdAlone(t *testing.T) {
	for _, pinned := range []bool{true, false} {
		q := &fakeQmd{node: true}
		project := &fakeProject{probe: QmdState{Installed: true, Usable: usable(true), Path: "/bin/qmd", Version: "v", Pinned: pinned}}
		report, err := QmdInstall(Deps{Qmd: q}, QmdInstallInput{Project: project})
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
		q := &fakeQmd{node: true}
		project := &fakeProject{probe: state, check: QmdState{Installed: true, Path: "/new/qmd", Version: "9.9.9"}}
		report, err := QmdInstall(Deps{Qmd: q}, QmdInstallInput{Force: name == "forced", Project: project})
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
	_, err := QmdInstall(Deps{Qmd: &fakeQmd{}}, QmdInstallInput{Project: &fakeProject{}})
	wantUsage(t, err, "npm is required to install qmd.tgz and is not on the PATH")

	_, err = QmdInstall(Deps{Qmd: &fakeQmd{node: true, installErr: errors.New("exit 1")}}, QmdInstallInput{Project: &fakeProject{}})
	wantUsage(t, err, "installing qmd.tgz failed: exit 1")

	_, err = QmdInstall(Deps{Qmd: &fakeQmd{node: true}}, QmdInstallInput{Project: &fakeProject{}})
	wantUsage(t, err, "the install reported success but qmd is not on the PATH")
}
