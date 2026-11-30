package records

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/infra/git"
)

func TestWriteASpecReportsAnchorsAndServedBy(t *testing.T) {
	repo := fixtureStore(t)
	written := writeOK(t, repo, WriteInput{Target: decision, Fields: Fields{
		Title: "t", Description: "where files live", Status: "accepted", Serves: []string{flowSpec},
	}, Body: decisionBody})
	if written.Spec || written.Anchors != nil || written.ServedBy != nil {
		t.Errorf("a decision reported as a spec: %#v", written)
	}

	spec := writeOK(t, repo, WriteInput{Target: flowSpec, Fields: Fields{
		Title: "t", Description: "upload a file again", Status: "accepted", Components: []string{"api"}, InitiatedBy: []string{"visitor"},
	}, Body: flowBody})
	if !spec.Spec || spec.Path != flowSpec {
		t.Fatalf("spec = %#v", spec)
	}
	if !reflect.DeepEqual(spec.ServedBy, []string{decision}) {
		t.Errorf("served_by = %v, want [%s]", spec.ServedBy, decision)
	}
	if len(spec.Anchors) == 0 {
		t.Errorf("a flow with a main flow and a branch reported no anchors")
	}
	if !strings.Contains(read(t, repo, flowSpec), "upload a file again") {
		t.Errorf("the spec was not rewritten")
	}
}

func TestWriteRejectedByAnErrorLeavesTheStoreUnchanged(t *testing.T) {
	repo := fixtureStore(t)
	before := snapshot(t, repo)
	// A flow must name the actor that starts it.
	written, rejected, err := Write(repo, WriteInput{Target: "specs/flow/other.md", Fields: Fields{
		Title: "t", Description: "d", Status: "accepted", Components: []string{"api"},
	}, Body: flowBody})
	if err != nil {
		t.Fatal(err)
	}
	if !finding.HasError(rejected) || written.Path != "specs/flow/other.md" {
		t.Fatalf("rejected = %v, path %q", rejected, written.Path)
	}
	assertUnchanged(t, before, snapshot(t, repo))
}

func TestWriteRefusesToReplaceATamperedRecord(t *testing.T) {
	repo := fixtureStore(t)
	tamper(t, repo, decision, "## Decision\n\nx", "## Decision\n\nedited by hand")
	before := snapshot(t, repo)
	_, rejected, err := Write(repo, WriteInput{Target: decision, Fields: Fields{Title: "t", Description: "d", Status: "accepted"}, Body: decisionBody})
	if err != nil {
		t.Fatal(err)
	}
	if len(rejected) != 1 || rejected[0].Code != finding.CodeBodyHashMismatch {
		t.Fatalf("rejected = %v, want one body hash mismatch", rejected)
	}
	assertUnchanged(t, before, snapshot(t, repo))
}

func TestEditReplacesOneSectionAndTheGivenFields(t *testing.T) {
	repo := fixtureStore(t)
	written, rejected, err := Edit(repo, EditInput{
		Target: decision, Section: "Alternatives", ReadBody: body("none worth it"),
		Fields: Fields{Description: "where uploads live"},
	})
	if err != nil || rejected != nil {
		t.Fatalf("err %v, rejected %v", err, rejected)
	}
	if written.Path != decision || written.Spec {
		t.Errorf("written = %#v", written)
	}
	content := read(t, repo, decision)
	if !strings.Contains(content, "## Alternatives\n\nnone worth it\n\n## Consequences\n\nx\n") {
		t.Errorf("section not replaced in place:\n%s", content)
	}
	if !strings.Contains(content, "where uploads live") || !strings.Contains(content, "title: t") {
		t.Errorf("fields not applied, or an unset field changed:\n%s", content)
	}
}

func TestEditRefusals(t *testing.T) {
	bodyErr := errors.New("read body: no such file")
	cases := []struct {
		name string
		in   EditInput
		want string
	}{
		{"unknown section", EditInput{Target: decision, Section: "Nope", ReadBody: body("x")}, `"## Nope" is not a section of this record; it has ## Alternatives, ## Consequences, ## Context, ## Decision`},
		{"section without a body", EditInput{Target: decision, Section: "Context"}, "--section needs --body or --body-file"},
		{"body without a section", EditInput{Target: decision, ReadBody: body("x")}, "--body/--body-file needs --section"},
		{"missing record", EditInput{Target: "decisions/api/data/missing.md", ReadBody: bodyFails(bodyErr)}, "read decisions/api/data/missing.md"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := fixtureStore(t)
			before := snapshot(t, repo)
			_, _, err := Edit(repo, c.in)
			usage(t, err, c.want)
			assertUnchanged(t, before, snapshot(t, repo))
		})
	}
}

func TestEditReportsABodyErrorOnlyOnceTheRecordIsTrusted(t *testing.T) {
	repo := fixtureStore(t)
	bodyErr := finding.Errorf(finding.CodeUsage, "read body: gone")
	_, _, err := Edit(repo, EditInput{Target: decision, Section: "Context", ReadBody: bodyFails(bodyErr)})
	if !errors.Is(err, bodyErr) {
		t.Errorf("err = %v, want the body error", err)
	}

	tamper(t, repo, decision, "## Context\n\nx", "## Context\n\nhand")
	_, rejected, err := Edit(repo, EditInput{Target: decision, Section: "Context", ReadBody: bodyFails(bodyErr)})
	if err != nil || len(rejected) != 1 || rejected[0].Code != finding.CodeBodyHashMismatch {
		t.Errorf("tampered record: err %v, rejected %v; want the hash mismatch before the body error", err, rejected)
	}
}

func TestEditRejectedByRevalidationLeavesTheStoreUnchanged(t *testing.T) {
	repo := fixtureStore(t)
	before := snapshot(t, repo)
	_, rejected, err := Edit(repo, EditInput{Target: flowSpec, Fields: Fields{InitiatedBy: []string{"ghost"}}})
	if err != nil {
		t.Fatal(err)
	}
	if !finding.HasError(rejected) {
		t.Fatalf("an undeclared initiator was accepted: %v", rejected)
	}
	assertUnchanged(t, before, snapshot(t, repo))
}

func TestReplaceSectionRefusesADuplicatedHeading(t *testing.T) {
	_, err := replaceSection("## A\n\nx\n\n## A\n\ny\n", "A", "z")
	usage(t, err, `"## A" appears 2 times in this record`)
}

func TestValidate(t *testing.T) {
	repo := fixtureStore(t)
	report, err := Validate(git.Runner{}, repo, "specs")
	if err != nil {
		t.Fatal(err)
	}
	if report.For != "specs" || report.Findings == nil {
		t.Errorf("report = %#v, want for specs and a non-nil finding list", report)
	}

	tamper(t, repo, decision, "## Decision\n\nx", "## Decision\n\nhand")
	report, err = Validate(git.Runner{}, repo, "")
	if err != nil {
		t.Fatal(err)
	}
	if !finding.HasError(report.Findings) {
		t.Errorf("a tampered record validated: %v", report.Findings)
	}

	if _, err := Validate(git.Runner{}, repo, "nowhere"); err == nil {
		t.Errorf("an unknown coordinate validated")
	}
}

func TestEditReadsTheBodyOnlyOnceTheRecordIsTrusted(t *testing.T) {
	repo := fixtureStore(t)
	read := false
	_, _, err := Edit(repo, EditInput{
		Target: "decisions/api/data/missing.md", Section: "Context",
		ReadBody: func() (string, bool, error) { read = true; return "x", true, nil },
	})
	usage(t, err, "read decisions/api/data/missing.md")
	if read {
		t.Error("the body was read before the record was found; a --body-file that never ends would block the edit")
	}
}

func body(text string) func() (string, bool, error) {
	return func() (string, bool, error) { return text, true, nil }
}

func bodyFails(err error) func() (string, bool, error) {
	return func() (string, bool, error) { return "", false, err }
}
