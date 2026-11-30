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
	emitter := &fakeEmitter{changes: []Change{
		{Path: "agents/helper.md", Action: "created"},
		{Path: "skills/one/SKILL.md", Action: "created"},
		{Path: "skills/old/SKILL.md", Action: "removed", Note: "no longer shipped by this build"},
	}}
	report, err := Deploy(Deps{Bundle: bundle(), Emitter: emitter}, DeployInput{Into: into, Version: "1.2.3"})
	if err != nil {
		t.Fatal(err)
	}
	shared := filepath.ToSlash(filepath.Join(into, SharedDir))
	want := []File{
		{Path: "skills/one/SKILL.md", Contents: []byte("read " + shared + "/design.md")},
		{Path: "agents/helper.md", Contents: []byte("agent at " + shared)},
		{Path: "_shared/design.md", Contents: []byte("shared")},
	}
	if !reflect.DeepEqual(emitter.files, want) {
		t.Errorf("files = %q, want %q", emitter.files, want)
	}
	if emitter.dir != into || emitter.emitter != "openrecord 1.2.3" {
		t.Errorf("emitted into %q as %q, want %q as %q", emitter.dir, emitter.emitter, into, "openrecord 1.2.3")
	}
	if report.Into != into || !reflect.DeepEqual(report.Changes, emitter.changes) {
		t.Errorf("report = %+v", report)
	}
	if want := map[string]int{"created": 2, "removed": 1}; !reflect.DeepEqual(report.Counts, want) {
		t.Errorf("counts = %v, want %v", report.Counts, want)
	}
}

// A relative target is made absolute before anything is resolved against
// it, and an emit that changes nothing still reports empty counts.
func TestDeployMakesTheTargetAbsolute(t *testing.T) {
	emitter := &fakeEmitter{}
	report, err := Deploy(Deps{Bundle: bundle(), Emitter: emitter}, DeployInput{Into: "relative/target"})
	if err != nil {
		t.Fatal(err)
	}
	want, _ := filepath.Abs("relative/target")
	if report.Into != want || emitter.dir != want {
		t.Errorf("into = %q (emitted %q), want %q", report.Into, emitter.dir, want)
	}
	if report.Counts == nil || len(report.Counts) != 0 {
		t.Errorf("counts = %#v, want an empty map", report.Counts)
	}
}

func TestDeployReportsAFailedEmit(t *testing.T) {
	into := t.TempDir()
	emitter := &fakeEmitter{err: errors.New("disk full")}
	_, err := Deploy(Deps{Bundle: bundle(), Emitter: emitter}, DeployInput{Into: into})
	wantUsage(t, err, "deploy into "+into+": disk full")
}

func TestDeployRefusesABundleWithoutItsDirectories(t *testing.T) {
	emitter := &fakeEmitter{}
	_, err := Deploy(Deps{Bundle: fstest.MapFS{}, Emitter: emitter}, DeployInput{Into: t.TempDir()})
	wantUsage(t, err, "read bundled skills")
	if emitter.dir != "" {
		t.Errorf("emitted into %q although the bundle could not be read", emitter.dir)
	}

	onlySkills := fstest.MapFS{"skills/one/SKILL.md": {Data: []byte("x")}}
	_, err = Deploy(Deps{Bundle: onlySkills, Emitter: emitter}, DeployInput{Into: t.TempDir()})
	wantUsage(t, err, "read bundled agents")
}
