package setup

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"testing/fstest"
)

func bundle() fstest.MapFS {
	return fstest.MapFS{
		"skills/one/SKILL.md":   {Data: []byte("read {{OPENRECORD_SHARED}}/design.md")},
		"skills/one/extra.md":   {Data: []byte("not shipped")},
		"skills/loose.md":       {Data: []byte("not a skill directory")},
		"agents/helper.md":      {Data: []byte("agent at {{OPENRECORD_SHARED}}")},
		"_shared/design.md":     {Data: []byte("shared")},
		"_shared/nested/x.md":   {Data: []byte("a directory under _shared is not shipped")},
		"elsewhere/ignored.txt": {Data: []byte("x")},
	}
}

// Deploy ships each skill directory's SKILL.md, every agent file and every
// shared file, with the placeholder replaced by the target's absolute
// _shared directory, and records the build that wrote them.
func TestDeployShipsTheBundleWithTheSharedPathResolved(t *testing.T) {
	into := t.TempDir()
	target := newTarget()
	report, err := Deploy(Deps{Bundle: bundle(), Target: target}, DeployInput{Into: into, Version: "1.2.3"})
	if err != nil {
		t.Fatal(err)
	}
	shared := filepath.ToSlash(filepath.Join(into, SharedDir))
	want := map[string][]byte{
		"skills/one/SKILL.md": []byte("read " + shared + "/design.md"),
		"agents/helper.md":    []byte("agent at " + shared),
		"_shared/design.md":   []byte("shared"),
	}
	if !reflect.DeepEqual(target.files, want) {
		t.Errorf("files = %q, want %q", target.files, want)
	}
	if target.dir != into || target.emitter != "openrecord 1.2.3" {
		t.Errorf("deployed into %q as %q, want %q as %q", target.dir, target.emitter, into, "openrecord 1.2.3")
	}
	if report.Into != into || len(report.Changes) != 3 {
		t.Errorf("report = %+v", report)
	}
	if want := map[string]int{"created": 3}; !reflect.DeepEqual(report.Counts, want) {
		t.Errorf("counts = %v, want %v", report.Counts, want)
	}
}

// A relative target is made absolute before anything is resolved against it.
func TestDeployMakesTheTargetAbsolute(t *testing.T) {
	target := newTarget()
	report, err := Deploy(Deps{Bundle: bundle(), Target: target}, DeployInput{Into: "relative/target"})
	if err != nil {
		t.Fatal(err)
	}
	want, _ := filepath.Abs("relative/target")
	if report.Into != want || target.dir != want {
		t.Errorf("into = %q (deployed %q), want %q", report.Into, target.dir, want)
	}
}

// A write that fails stops the deploy before the manifest is saved, so the
// previous manifest still describes the target.
func TestDeployReportsAFailedWriteAndSavesNoManifest(t *testing.T) {
	into := t.TempDir()
	target := newTarget()
	target.writeErr = errors.New("disk full")
	_, err := Deploy(Deps{Bundle: bundle(), Target: target}, DeployInput{Into: into})
	wantUsage(t, err, "deploy into "+into+": disk full")
	for _, call := range target.calls {
		if call == "manifest" {
			t.Error("the manifest was saved after a failed write")
		}
	}
}

func TestDeployRefusesABundleWithoutItsDirectories(t *testing.T) {
	target := newTarget()
	_, err := Deploy(Deps{Bundle: fstest.MapFS{}, Target: target}, DeployInput{Into: t.TempDir()})
	wantUsage(t, err, "read bundled skills")
	if len(target.calls) != 0 || target.dir != "" {
		t.Errorf("the target was touched although the bundle could not be read: %v", target.calls)
	}

	onlySkills := fstest.MapFS{"skills/one/SKILL.md": {Data: []byte("x")}}
	_, err = Deploy(Deps{Bundle: onlySkills, Target: target}, DeployInput{Into: t.TempDir()})
	wantUsage(t, err, "read bundled agents")
}
