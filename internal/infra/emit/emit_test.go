package emit

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestTheManifestRoundTrips(t *testing.T) {
	dir := t.TempDir()
	entries := []Entry{{Path: "a/SKILL.md", Hash: "h1"}}
	if err := SaveManifest(dir, entries, "test"); err != nil {
		t.Fatal(err)
	}
	got := LoadManifest(dir)
	if got.Version != manifestVersion || got.Emitter != "test" || !reflect.DeepEqual(got.Entries, entries) {
		t.Errorf("manifest = %+v", got)
	}
	if _, err := os.Stat(filepath.Join(dir, ManifestName+".tmp")); err == nil {
		t.Error("the temporary manifest was left behind")
	}
}

// A manifest written by a build that still had the `with_qmd` field decodes
// cleanly: encoding/json ignores an unknown field.
func TestAManifestWithTheRetiredWithQmdFieldStillLoads(t *testing.T) {
	dir := t.TempDir()
	old := `{"version":1,"emitter":"test","with_qmd":true,"entries":[{"path":"dropped/SKILL.md","hash":"h"}]}`
	if err := os.WriteFile(filepath.Join(dir, ManifestName), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := LoadManifest(dir).Entries; !reflect.DeepEqual(got, []Entry{{Path: "dropped/SKILL.md", Hash: "h"}}) {
		t.Errorf("entries = %+v", got)
	}
}

// The worst outcome of distrusting a manifest is a stale file nobody
// removes, which beats deleting from a record we cannot trust.
func TestAnUnreadableOrUnknownManifestIsTreatedAsAbsent(t *testing.T) {
	for _, raw := range []string{"{ truncated", `{"version":99,"entries":[{"path":"a","hash":"h"}]}`} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, ManifestName), []byte(raw), 0o644); err != nil {
			t.Fatal(err)
		}
		if entries := LoadManifest(dir).Entries; len(entries) != 0 {
			t.Errorf("%q was trusted: %+v", raw, entries)
		}
	}
}

func TestWriteCreatesDirectoriesAndReadReturnsTheContents(t *testing.T) {
	dir := t.TempDir()
	if err := Write(dir, "a/b/SKILL.md", []byte("one")); err != nil {
		t.Fatal(err)
	}
	if got, ok := Read(dir, "a/b/SKILL.md"); !ok || string(got) != "one" {
		t.Errorf("read = %q, %v", got, ok)
	}
	if _, ok := Read(dir, "missing"); ok {
		t.Error("a missing file read as present")
	}
}

func TestRemovePrunesEmptyParentsButNeverTheRoot(t *testing.T) {
	dir := t.TempDir()
	if err := Write(dir, "a/b/SKILL.md", []byte("one")); err != nil {
		t.Fatal(err)
	}
	if err := Write(dir, "a/other.md", []byte("two")); err != nil {
		t.Fatal(err)
	}
	if err := Remove(dir, "a/b/SKILL.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "a", "b")); err == nil {
		t.Error("the empty directory was left behind")
	}
	if _, err := os.Stat(filepath.Join(dir, "a", "other.md")); err != nil {
		t.Error("a non-empty parent was removed")
	}
	if err := Remove(dir, "a/other.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Error("the root was removed")
	}
	if err := Remove(dir, "never/there.md"); err != nil {
		t.Errorf("removing a missing file failed: %v", err)
	}
}

func TestWriteAndRemoveRefuseAPathOutsideTheDirectory(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "target")
	outside := filepath.Join(parent, "escape.md")
	if err := os.WriteFile(outside, []byte("theirs"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"../escape.md", outside, ""} {
		if err := Remove(dir, path); !errors.Is(err, errOutside) {
			t.Errorf("Remove(%q) = %v, want it refused", path, err)
		}
		if err := Write(dir, path, []byte("ours")); !errors.Is(err, errOutside) {
			t.Errorf("Write(%q) = %v, want it refused", path, err)
		}
	}
	if raw, err := os.ReadFile(outside); err != nil || string(raw) != "theirs" {
		t.Errorf("the file outside was touched: %q %v", raw, err)
	}
}
