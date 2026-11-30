package setup

import (
	"reflect"
	"strings"
	"testing"
)

func shipped(pairs ...string) []File {
	var files []File
	for index := 0; index < len(pairs); index += 2 {
		files = append(files, File{Path: pairs[index], Contents: []byte(pairs[index+1])})
	}
	return files
}

// deployTwice deploys first, then second, into the same in-memory target,
// and returns the second deploy's plan by path.
func deployTwice(t *testing.T, target *fakeTarget, first, second []File) map[string]Change {
	t.Helper()
	if first != nil {
		deploy(t, target, first)
	}
	return deploy(t, target, second)
}

func deploy(t *testing.T, target *fakeTarget, files []File) map[string]Change {
	t.Helper()
	changes := planDeploy(target, "/target", files)
	if err := applyDeploy(target, "/target", files, changes, "test"); err != nil {
		t.Fatal(err)
	}
	target.manifest = target.saved
	byPath := map[string]Change{}
	for _, change := range changes {
		byPath[change.Path] = change
	}
	return byPath
}

func TestAFirstDeployCreatesAndRecordsEveryFile(t *testing.T) {
	target := newTarget()
	got := deploy(t, target, shipped("a/SKILL.md", "one", "b/SKILL.md", "two"))
	if got["a/SKILL.md"].Action != ActionCreated || got["b/SKILL.md"].Action != ActionCreated {
		t.Fatalf("changes = %+v", got)
	}
	want := []ManifestEntry{{Path: "a/SKILL.md", Hash: contentHash([]byte("one"))}, {Path: "b/SKILL.md", Hash: contentHash([]byte("two"))}}
	if !reflect.DeepEqual(target.saved, want) {
		t.Errorf("manifest = %+v, want %+v", target.saved, want)
	}
}

func TestAnIdenticalFileIsUnchangedAndADifferentOneUpdated(t *testing.T) {
	target := newTarget()
	target.files["a/SKILL.md"] = []byte("one")
	target.files["b/SKILL.md"] = []byte("not ours yet")
	got := deploy(t, target, shipped("a/SKILL.md", "one", "b/SKILL.md", "two"))
	if got["a/SKILL.md"].Action != ActionUnchanged || got["b/SKILL.md"].Action != ActionUpdated {
		t.Errorf("changes = %+v", got)
	}
}

func TestAFileThisBuildNoLongerShipsIsRemoved(t *testing.T) {
	target := newTarget()
	got := deployTwice(t, target, shipped("kept/SKILL.md", "one", "dropped/SKILL.md", "two"), shipped("kept/SKILL.md", "one"))
	if got["dropped/SKILL.md"].Action != ActionRemoved || got["dropped/SKILL.md"].Note == "" {
		t.Fatalf("dropped = %+v", got["dropped/SKILL.md"])
	}
	if _, ok := target.files["dropped/SKILL.md"]; ok {
		t.Error("the dropped file is still there")
	}
}

func TestALocallyEditedOrphanIsKeptAndLeftOutOfTheManifest(t *testing.T) {
	target := newTarget()
	deploy(t, target, shipped("kept/SKILL.md", "one", "dropped/SKILL.md", "two"))
	target.files["dropped/SKILL.md"] = []byte("two, plus something of mine")

	got := deploy(t, target, shipped("kept/SKILL.md", "one"))
	if got["dropped/SKILL.md"].Action != ActionKept || got["dropped/SKILL.md"].Note == "" {
		t.Fatalf("edited orphan = %+v", got["dropped/SKILL.md"])
	}
	if string(target.files["dropped/SKILL.md"]) != "two, plus something of mine" {
		t.Error("the local edit was lost")
	}
	for _, entry := range target.saved {
		if entry.Path == "dropped/SKILL.md" {
			t.Error("a kept file is still claimed by the manifest")
		}
	}
}

func TestAFileNoDeployWroteNeverEntersThePlan(t *testing.T) {
	target := newTarget()
	target.files["someone-elses/SKILL.md"] = []byte("not ours")
	got := deploy(t, target, shipped("ours/SKILL.md", "one"))
	if _, ok := got["someone-elses/SKILL.md"]; ok {
		t.Fatalf("a foreign file entered the plan: %+v", got)
	}
	if string(target.files["someone-elses/SKILL.md"]) != "not ours" {
		t.Error("a foreign file was touched")
	}
}

func TestALocallyEditedShippedFileIsOverwrittenAndSaidSo(t *testing.T) {
	target := newTarget()
	deploy(t, target, shipped("a/SKILL.md", "one"))
	target.files["a/SKILL.md"] = []byte("edited")
	got := deploy(t, target, shipped("a/SKILL.md", "one"))
	if got["a/SKILL.md"].Action != ActionOverwritten || got["a/SKILL.md"].Note == "" {
		t.Errorf("edited shipped file = %+v", got["a/SKILL.md"])
	}
}

func TestPlanningTouchesNothing(t *testing.T) {
	target := newTarget()
	planDeploy(target, "/target", shipped("a/SKILL.md", "one"))
	if len(target.calls) != 0 {
		t.Errorf("planning called %v", target.calls)
	}
}

func TestAnOrphanAlreadyGoneIsNotPlanned(t *testing.T) {
	target := newTarget()
	target.manifest = []ManifestEntry{{Path: "gone/SKILL.md", Hash: contentHash([]byte("x"))}}
	got := deploy(t, target, shipped("a/SKILL.md", "one"))
	if _, ok := got["gone/SKILL.md"]; ok {
		t.Errorf("a file already gone was planned: %+v", got["gone/SKILL.md"])
	}
}

func TestADeployThatWritesNothingSavesNoEntries(t *testing.T) {
	target := newTarget()
	deploy(t, target, nil)
	if target.saved != nil {
		t.Errorf("manifest entries = %#v, want nil", target.saved)
	}
}

// A manifest entry is only ever a path under the target. One that is
// absolute or climbs out with `..` — a hand-edited or forged manifest — is
// never read, removed or kept in the manifest, whatever its hash says.
func TestAManifestEntryOutsideTheTargetIsNeverTouched(t *testing.T) {
	for _, path := range []string{"../escape.md", "skills/../../escape.md", "/etc/escape.md", ""} {
		t.Run(path, func(t *testing.T) {
			target := newTarget()
			target.files[path] = []byte("theirs")
			target.manifest = []ManifestEntry{{Path: path, Hash: contentHash([]byte("theirs"))}}

			got := deploy(t, target, shipped("a/SKILL.md", "one"))

			if string(target.files[path]) != "theirs" {
				t.Fatalf("a file outside the target was removed")
			}
			for _, call := range target.calls {
				if call == "remove "+path {
					t.Fatalf("deploy asked to remove %q", path)
				}
			}
			change, ok := got[path]
			if !ok || change.Action != ActionKept || !strings.Contains(change.Note, "not a path under the target") {
				t.Errorf("change = %+v, want it kept and reported as outside the target", change)
			}
			for _, entry := range target.saved {
				if entry.Path == path {
					t.Error("the entry is still in the manifest")
				}
			}
		})
	}
}
