package main

import (
	"fmt"
	"testing"
)

func TestSemanticScores_scoresEveryRecordOutsideTheExcludedScope(t *testing.T) {
	body := "---\ntitle: %s\ndescription: d\n---\n## Context\n\nSome text.\n"
	records := map[string]record{
		"decisions/a/x/kept.md":   {Path: "decisions/a/x/kept.md", Raw: fmt.Sprintf(body, "Kept")},
		"decisions/a/x/also.md":   {Path: "decisions/a/x/also.md", Raw: fmt.Sprintf(body, "Also")},
		"decisions/b/x/inside.md": {Path: "decisions/b/x/inside.md", Raw: fmt.Sprintf(body, "Inside")},
	}

	scores, parts, err := semanticScores(flatEmbedder{}, records, set([]string{"decisions/b/x/inside.md"}), []string{"a question"})
	if err != nil {
		t.Fatal(err)
	}

	if len(scores) != 2 || len(parts) != 2 {
		t.Fatalf("scores = %v, parts = %v, want the two records outside the scope", scores, parts)
	}
	if _, ok := scores["decisions/b/x/inside.md"]; ok {
		t.Fatal("an excluded record was scored")
	}
	if parts["decisions/a/x/kept.md"] == "" {
		t.Fatal("a scored record has no part")
	}
}
