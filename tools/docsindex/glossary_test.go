package main

import (
	"strings"
	"testing"
)

const sampleGlossary = `# Glossary

## Actors

| Term | In conversation | Meaning | Avoid | Explained in |
| --- | --- | --- | --- | --- |
| the person | la persona | Who uses openrecord. | "the human", "the operator" | x |
| subagent | subagente | A helper agent. | — | x |
`

func TestAvoidedTermsAreReadFromEveryGlossaryTable(t *testing.T) {
	got := AvoidedTerms(sampleGlossary)
	want := map[string]string{"the human": "the person", "the operator": "the person"}
	if len(got) != len(want) {
		t.Fatalf("avoided = %v, want %v", got, want)
	}
	for word, canonical := range want {
		if got[word] != canonical {
			t.Fatalf("avoided[%q] = %q, want %q", word, got[word], canonical)
		}
	}
}

func TestAvoidedTermsAreFoundAsWholeWordsOutsideCodeFences(t *testing.T) {
	root := t.TempDir()
	writeDoc(t, root, "GLOSSARY.md", sampleGlossary)
	writeDoc(t, root, "flows/a.md", "# A\nThen The Human decides.\n```\nthe human in a fence\n```\nthe humanity\n")
	writeDoc(t, root, "walkthroughs/index.md", "# W\nthe human\n")

	got, err := AvoidedUses(root, "docs")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !strings.Contains(got[0], "docs/flows/a.md:2") || !strings.Contains(got[0], "the person") {
		t.Fatalf("uses = %v, want one at docs/flows/a.md:2 pointing to the person", got)
	}
}

// TestDocsUseGlossaryTerms fails when a doc names a concept with a word the
// glossary lists under "Avoid".
func TestDocsUseGlossaryTerms(t *testing.T) {
	uses, err := AvoidedUses(docsDir, "docs")
	if err != nil {
		t.Fatal(err)
	}
	if len(uses) > 0 {
		t.Fatalf("docs use words docs/GLOSSARY.md avoids:\n%s", strings.Join(uses, "\n"))
	}
}
