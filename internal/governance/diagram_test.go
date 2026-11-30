package governance

import (
	"errors"
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

func TestRenderDiagramDrawsAFlowAsAFlowchart(t *testing.T) {
	repo := governedStore(t)
	diagram, err := RenderDiagram(repo, flowSpec)
	if err != nil {
		t.Fatal(err)
	}
	want := "flowchart TD\n" +
		"    S1[\"@actor:visitor sends the file.\"]\n" +
		"    S2[\"The system stores it.\"]\n" +
		"    S1 --> S2\n" +
		"    B1[\"413, nothing is stored.\"]\n" +
		"    S2 -->|\"The file is too large\"| B1\n"
	if diagram.Mermaid != want || diagram.Path != flowSpec || diagram.Rejected != nil {
		t.Errorf("diagram = %#v, want mermaid:\n%s", diagram, want)
	}
}

func TestRenderDiagramRefusesWhatIsNotADrawing(t *testing.T) {
	repo := governedStore(t)
	for target, message := range map[string]string{
		qualitySpec:   "a quality spec has no diagram",
		childDecision: "only a spec renders as a diagram",
	} {
		_, err := RenderDiagram(repo, target)
		var reported finding.Finding
		if !errors.As(err, &reported) || reported.Code != finding.CodeUsage || !strings.Contains(reported.Message, message) {
			t.Errorf("%s: err = %v, want a usage finding saying %q", target, err, message)
		}
	}
}

func TestRenderDiagramRejectsASpecThatDoesNotHoldTogether(t *testing.T) {
	repo := governedStore(t)
	writeRecord(t, repo, "specs/flow/broken.md", store.Record{
		Title: "t", Description: "d", Status: "accepted", Components: []string{"api"},
		InitiatedBy: []string{"visitor"}, Body: "## Purpose\n\n@actor:visitor\n",
	})
	diagram, err := RenderDiagram(repo, "specs/flow/broken.md")
	if err != nil {
		t.Fatal(err)
	}
	if diagram.Mermaid != "" || diagram.Path != "specs/flow/broken.md" || !finding.HasError(diagram.Rejected) {
		t.Errorf("diagram = %#v, want only rejecting findings", diagram)
	}
}

func TestStateDiagramAliasesNamesMermaidCannotUse(t *testing.T) {
	got := stateDiagram([]string{
		"- Draft → In review (submitted)",
		"- In review -> Draft",
		"not a transition",
	})
	want := "stateDiagram-v2\n" +
		"    state \"In review\" as In_review\n" +
		"    Draft --> In_review: submitted\n" +
		"    In_review --> Draft\n"
	if got != want {
		t.Errorf("stateDiagram:\n got %q\nwant %q", got, want)
	}
}

func TestDiagramSectionsFoldsWrappedLinesIntoTheirItem(t *testing.T) {
	sections := diagramSections("## Main flow\n\n1. The visitor\n   sends the file.\n2. Next.\n   - nested\n")
	want := []string{"1. The visitor sends the file.", "2. Next.", "   - nested"}
	got := sections["## Main flow"]
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("sections = %q, want %q", got, want)
	}
}

func TestMermaidTextEscapesWhatWouldBreakADiagram(t *testing.T) {
	if got, want := mermaidText(` a "b" [c] (d) <e> |f| {g} `), `"a #quot;b#quot; #91;c#93; #40;d#41; #lt;e#gt; #124;f#124; #123;g#125;"`; got != want {
		t.Errorf("mermaidText = %s, want %s", got, want)
	}
	if got := mermaidID("42", 3); got != "s3" {
		t.Errorf("mermaidID of a leading digit = %s, want s3", got)
	}
}
