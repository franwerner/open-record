package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

// The flags a caller could not find. `--components` is mandatory for every
// spec and the write fails without it. It appeared in no help output.
func TestHelpNamesTheFlagsACallerNeeds(t *testing.T) {
	repo := harness.Project(t)

	for _, want := range []struct {
		command []string
		flag    string
	}{
		{[]string{"record", "write", "--help"}, "--components"},
		{[]string{"record", "write", "--help"}, "--body-file"},
		{[]string{"deploy", "--help"}, "takes no flags"},
		{[]string{"protect", "--help"}, "takes no flags"},
		{[]string{"level", "add", "--help"}, "--description"},
	} {
		t.Run(strings.Join(want.command, " ")+" "+want.flag, func(t *testing.T) {
			out := harness.MustRun(t, repo, want.command...)
			if !strings.Contains(out, want.flag) {
				t.Errorf("%s never mentions %s:\n%s", strings.Join(want.command, " "), want.flag, out)
			}
		})
	}
}

// A failure envelope keyed under the wrong verb tells a caller watching for
// `edited` neither that it worked nor that it failed.
func TestARejectedEditReportsItselfAsAnEdit(t *testing.T) {
	repo := harness.Project(t)
	target := "decisions/api/contracts/versioning.md"
	full := filepath.Join(repo, ".openrecord", filepath.FromSlash(target))

	before, err := os.ReadFile(full)
	if err != nil {
		t.Fatal(err)
	}

	// A section that is fine on its own and not one a decision record has.
	replacement := filepath.Join(t.TempDir(), "body.md")
	if err := os.WriteFile(replacement, []byte("## Rule\n\nnope\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	code, stdout, _ := harness.Run(t, repo, "record", "edit", target, "--section", "## Decision", "--body-file", replacement)
	if code == harness.ExitOK {
		t.Fatal("an edit that breaks the record was accepted")
	}

	// Decoded as raw keys, not into a struct: `"written": null` and no `written`
	// key at all are the same value once unmarshalled, and the difference
	// between them is the entire finding.
	envelope := harness.Decode[map[string]any](t, stdout)
	if _, present := envelope["written"]; present {
		t.Errorf("a failed edit reports itself under `written`: %s", stdout)
	}
	if _, present := envelope["edited"]; !present {
		t.Errorf("a failed edit does not report under `edited` either, so a caller "+
			"watching for it sees neither success nor failure: %s", stdout)
	}
	if findings, _ := envelope["findings"].([]any); len(findings) == 0 {
		t.Errorf("nothing says why: %s", stdout)
	}

	after, err := os.ReadFile(full)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Error("the rejected edit was written anyway")
	}
}

// `"warnings": []` on a successful write reads as "the store is clean" and does
// not mean it. A write is checked against the record it writes; everything about
// the store as a whole comes from validate and from nothing else.
//
// This is the one pinned end to end because it is what falsified two specs
// written against this tool: both asserted a warning on the write path that the
// write path does not and should not produce.
func TestWarningsOnWriteAreScopedToTheRecord(t *testing.T) {
	repo := harness.Project(t)

	// Two store-wide problems at once: a level grown flat, and a declared
	// surface whose directory is gone.
	body := filepath.Join(t.TempDir(), "body.md")
	if err := os.WriteFile(body, []byte(
		"## Context\n\nx\n\n## Decision\n\nx\n\n## Alternatives\n\nx\n\n## Consequences\n\nx\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, slug := range []string{"a", "b", "c", "d"} {
		harness.MustRun(t, repo, "record", "write", "decisions/api/runtime/"+slug+".md",
			"--title", slug, "--description", "d", "--status", "accepted", "--body-file", body)
	}
	if err := os.RemoveAll(filepath.Join(repo, "src", "web")); err != nil {
		t.Fatal(err)
	}

	// The fifth record makes the concern flat, and the surface is already
	// pointing at nothing. Neither is this record's problem.
	stdout := harness.MustRun(t, repo, "record", "write", "decisions/api/runtime/e.md",
		"--title", "e", "--description", "d", "--status", "accepted", "--body-file", body)
	written := harness.Decode[harness.WriteReport](t, stdout)
	if written.Written == nil {
		t.Fatalf("the record was not written: %s", stdout)
	}
	if len(written.Warnings) != 0 {
		t.Errorf("a write reported findings about the store: %+v", written.Warnings)
	}

	// validate is where they surface, and it must surface both.
	report := harness.Decode[harness.ValidateReport](t, func() string {
		_, out, _ := harness.Run(t, repo, "validate")
		return out
	}())
	codes := strings.Join(harness.FindingCodes(report.Findings), ",")
	for _, want := range []string{"concern-too-flat", "component-path-missing"} {
		if !strings.Contains(codes, want) {
			t.Errorf("validate does not report %s; it reported %s", want, codes)
		}
	}
}
