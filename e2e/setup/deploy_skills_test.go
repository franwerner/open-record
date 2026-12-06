package setup

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

// fingerprint is every file under a directory and what is in it, so "touched
// nothing" can be asserted rather than assumed.
func fingerprint(t *testing.T, dir string) string {
	t.Helper()
	var lines []string
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		sum := sha256.Sum256(raw)
		lines = append(lines, path+" "+hex.EncodeToString(sum[:]))
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}

// deploy takes no flags, so the dry run --emit had is gone: asking for one
// is refused and leaves the target untouched.
func TestDeployRefusesADryRunAndTouchesNothing(t *testing.T) {
	repo := harness.Project(t)
	into := filepath.Join(t.TempDir(), "claude")

	harness.MustRun(t, repo, "deploy", into)
	before := fingerprint(t, into)

	if code, _, _ := harness.Run(t, repo, "deploy", into, "--dry-run"); code == harness.ExitOK {
		t.Error("deploy accepted --dry-run")
	}
	if fingerprint(t, into) != before {
		t.Error("a refused dry run changed the directory")
	}

	applied := harness.Decode[deployReport](t, harness.MustRun(t, repo, "deploy", into))
	if applied.Counts["unchanged"] != len(applied.Changes) {
		t.Errorf("a second real run reported work beyond unchanged: %+v", applied.Counts)
	}
}

// A fresh deploy is every bundled skill, setup-search included, with no
// qmd:start/qmd:end marker left in the output.
func TestDeployEveryBundledSkillWithNoMarkers(t *testing.T) {
	repo := harness.Project(t)
	target := filepath.Join(t.TempDir(), "claude")
	harness.MustRun(t, repo, "deploy", target)
	into := filepath.Join(target, "skills")

	entries, err := os.ReadDir(into)
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		found[entry.Name()] = true
		raw, err := os.ReadFile(filepath.Join(into, entry.Name(), "SKILL.md"))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), "qmd:start") || strings.Contains(string(raw), "qmd:end") {
			t.Errorf("%s still carries a qmd marker", entry.Name())
		}
	}
	if !found["openrecord-setup-search"] {
		t.Error("openrecord-setup-search was not emitted — there is only one variant now")
	}
}

// --with-qmd no longer exists, and deploy takes no flags: passing it is a
// usage failure.
func TestDeployWithQmdIsAUsageFailure(t *testing.T) {
	repo := harness.Project(t)
	into := filepath.Join(repo, ".claude")
	code, _, stderr := harness.Run(t, repo, "deploy", into, "--with-qmd")
	if code == harness.ExitOK {
		t.Fatal("--with-qmd was accepted")
	}
	result := harness.Decode[harness.Finding](t, stderr)
	if result.Code != "usage" {
		t.Errorf("code = %q, want usage", result.Code)
	}
}

// What gets emitted does not depend on the environment it runs in: there is
// one variant, whether or not search's key and endpoints are set.
func TestWhatIsEmittedDoesNotDependOnTheEnvironment(t *testing.T) {
	repo := harness.Project(t)

	configured := filepath.Join(t.TempDir(), "a")
	configuredEnv := []string{
		"HOME=" + t.TempDir(),
		"OPENROUTER_API_KEY=a-key",
		"OPENRECORD_EMBEDDINGS_ENDPOINT=http://127.0.0.1:1",
	}
	harness.RunWith(t, repo, configuredEnv, "deploy", configured)

	bare := filepath.Join(t.TempDir(), "b")
	harness.RunWith(t, repo, []string{"HOME=" + t.TempDir()}, "deploy", bare)

	if normalizedTree(t, configured) != normalizedTree(t, bare) {
		t.Error("the same command emitted different files depending on the environment")
	}
}

// normalizedTree is every file under dir, by its path relative to dir, with
// dir itself replaced in the contents: a deploy writes the absolute path of
// its own `_shared` directory, which differs between two targets. The
// manifest is left out: it holds the hashes of those path-bearing files.
func normalizedTree(t *testing.T, dir string) string {
	t.Helper()
	var lines []string
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || entry.Name() == ".openrecord-emitted.json" {
			return err
		}
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		relative, _ := filepath.Rel(dir, path)
		contents := strings.ReplaceAll(string(raw), dir, "<target>")
		sum := sha256.Sum256([]byte(contents))
		lines = append(lines, relative+" "+hex.EncodeToString(sum[:]))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}
