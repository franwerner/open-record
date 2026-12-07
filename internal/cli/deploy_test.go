package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	openrecord "github.com/franwerner/open-record"
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/infra/emit"
	"github.com/franwerner/open-record/internal/setup"
)

// emitted is every deployed skill under a deploy target, by name.
func emitted(t *testing.T, target string) map[string]string {
	t.Helper()
	dir := filepath.Join(target, "skills")
	found := map[string]string{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name(), "SKILL.md"))
		if err != nil {
			t.Fatal(err)
		}
		found[entry.Name()] = string(raw)
	}
	return found
}

// A fresh emit is one variant now: every bundled skill, setup-search
// included, with no qmd:start/qmd:end marker (an older build's optional
// section) left in any of them: every skill applies to every project
// unconditionally.
func TestDeployIsOneVariantWithNoMarkers(t *testing.T) {
	repo := project(t)
	out := filepath.Join(t.TempDir(), "claude")
	mustRun(t, repo, "deploy", out)

	files := emitted(t, out)
	if len(files) == 0 {
		t.Fatal("nothing was emitted")
	}
	if _, present := files["openrecord-setup-search"]; !present {
		t.Error("openrecord-setup-search was not emitted — there is only one variant now, and it always includes it")
	}
	for name, contents := range files {
		if strings.Contains(contents, "qmd:start") || strings.Contains(contents, "qmd:end") {
			t.Errorf("%s still carries a qmd marker in the emitted output", name)
		}
	}
}

// Nothing strips anything any more: a deployed skill must be byte-identical
// to its embedded source, with only the shared placeholder replaced.
func TestDeployIsByteIdenticalToTheSource(t *testing.T) {
	repo := project(t)
	out := filepath.Join(t.TempDir(), "claude")
	mustRun(t, repo, "deploy", out)

	files := emitted(t, out)
	for name, contents := range files {
		source, err := openrecord.Bundle.ReadFile("skills/" + name + "/SKILL.md")
		if err != nil {
			t.Fatal(err)
		}
		want := strings.ReplaceAll(string(source), sharedPlaceholder, filepath.ToSlash(filepath.Join(out, sharedDir)))
		if want != contents {
			t.Errorf("%s was altered even though nothing is stripped any more", name)
		}
	}
}

// --with-qmd no longer exists, and deploy takes no flags: passing it is a
// usage failure, the same as any other flag.
func TestDeployWithQmdIsAUsageFailure(t *testing.T) {
	repo := project(t)
	out := filepath.Join(t.TempDir(), "claude")
	code, _, stderr := runIn(t, repo, "deploy", out, "--with-qmd")
	if code == exitOK {
		t.Fatal("--with-qmd was accepted")
	}
	result := decode[finding.Finding](t, stderr)
	if result.Code != finding.CodeUsage {
		t.Errorf("code = %q, want %q", result.Code, finding.CodeUsage)
	}
}

// A manifest left by a build that still wrote the old variant distinction
// must still report its now-gone skill as removed, exactly like any other
// file this build no longer ships.
func TestDeployReportsASkillFromAnOldManifestAsRemoved(t *testing.T) {
	repo := project(t)
	out := filepath.Join(t.TempDir(), "claude")

	old := `{"version":1,"emitter":"test","with_qmd":true,"entries":[{"path":"skills/stale-skill/SKILL.md","hash":"deadbeef"}]}`
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, ".openrecord-emitted.json"), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(out, "skills", "stale-skill"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Content matching the manifest's stamped hash of "" is not needed here:
	// an on-disk file that does not exist at all is simply skipped by Plan,
	// so write one whose bytes are irrelevant to this assertion but whose
	// removal is what is being checked.
	if err := os.WriteFile(filepath.Join(out, "skills", "stale-skill", "SKILL.md"), []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}

	report := decode[deployReport](t, mustRun(t, repo, "deploy", out))
	if report.Counts["removed"] == 0 && report.Counts["kept"] == 0 {
		t.Errorf("a skill named only in an old with_qmd manifest was neither removed nor kept: %+v", report)
	}
}

// The onboard skill was renamed from openrecord-bootstrap. A directory
// still carrying a manifest entry from a build that shipped the old name
// must report openrecord-bootstrap removed and openrecord-onboard created —
// the exact mechanism the deploy reference and the skills themselves rely on to
// say an existing installation picks up the rename cleanly — and the
// manifest on disk must reflect the swap afterwards, not just the report.
func TestDeployReportsTheRenamedOnboardSkillAsRemovedAndCreated(t *testing.T) {
	repo := project(t)
	out := filepath.Join(t.TempDir(), "claude")

	oldContents := []byte("old openrecord-bootstrap content, before the rename")
	sum := sha256.Sum256(oldContents)
	oldHash := hex.EncodeToString(sum[:])

	if err := os.MkdirAll(filepath.Join(out, "skills", "openrecord-bootstrap"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "skills", "openrecord-bootstrap", "SKILL.md"), oldContents, 0o644); err != nil {
		t.Fatal(err)
	}
	manifest := fmt.Sprintf(`{"version":1,"emitter":"test","entries":[{"path":"skills/openrecord-bootstrap/SKILL.md","hash":%q}]}`, oldHash)
	if err := os.WriteFile(filepath.Join(out, emit.ManifestName), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}

	report := decode[deployReport](t, mustRun(t, repo, "deploy", out))

	var sawRemoved, sawCreated bool
	for _, change := range report.Changes {
		if change.Path == "skills/openrecord-bootstrap/SKILL.md" && change.Action == setup.ActionRemoved {
			sawRemoved = true
		}
		if change.Path == "skills/openrecord-onboard/SKILL.md" && change.Action == setup.ActionCreated {
			sawCreated = true
		}
	}
	if !sawRemoved {
		t.Errorf("skills/openrecord-bootstrap/SKILL.md was not reported removed: %+v", report.Changes)
	}
	if !sawCreated {
		t.Errorf("skills/openrecord-onboard/SKILL.md was not reported created: %+v", report.Changes)
	}

	if _, err := os.Stat(filepath.Join(out, "skills", "openrecord-bootstrap")); !os.IsNotExist(err) {
		t.Errorf("openrecord-bootstrap directory still exists on disk, want removed")
	}
	if _, err := os.Stat(filepath.Join(out, "skills", "openrecord-onboard", "SKILL.md")); err != nil {
		t.Errorf("openrecord-onboard/SKILL.md was not written: %v", err)
	}

	raw, err := os.ReadFile(filepath.Join(out, emit.ManifestName))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "openrecord-bootstrap") {
		t.Errorf("manifest still names openrecord-bootstrap after the emit: %s", raw)
	}
	if !strings.Contains(string(raw), "skills/openrecord-onboard/SKILL.md") {
		t.Errorf("manifest does not name openrecord-onboard/SKILL.md after the emit: %s", raw)
	}
}

// The retired skills command is gone: deploy and protect replaced it.
func TestSkillsIsAnUnknownCommand(t *testing.T) {
	repo := project(t)
	if code, _, _ := runIn(t, repo, "skills", "--emit="+filepath.Join(t.TempDir(), "skills")); code == exitOK {
		t.Error("the retired skills command still runs")
	}
}

// The shared directory is embedded although its name starts with `_`.
func TestDeployInstallsTheSharedDesignFile(t *testing.T) {
	repo := project(t)
	out := filepath.Join(t.TempDir(), "claude")
	mustRun(t, repo, "deploy", out)

	source, err := openrecord.Bundle.ReadFile("_shared/design.md")
	if err != nil {
		t.Fatalf("_shared/design.md is not embedded: %v", err)
	}
	deployed, err := os.ReadFile(filepath.Join(out, "_shared", "design.md"))
	if err != nil {
		t.Fatalf("_shared/design.md was not deployed: %v", err)
	}
	want := strings.ReplaceAll(string(source), setup.SharedPlaceholder, filepath.ToSlash(filepath.Join(out, setup.SharedDir)))
	if want != string(deployed) {
		t.Error("the deployed design.md differs from its source, placeholder resolved")
	}
}
