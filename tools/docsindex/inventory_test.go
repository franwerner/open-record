package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// docsDir is the repository's docs/ folder, seen from this package.
const docsDir = "../../docs"

func writeDoc(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestInventoryListsEveryDocByFolderWithItsSummary(t *testing.T) {
	root := t.TempDir()
	writeDoc(t, root, "README.md", "# Docs\n\n<!-- summary: Where to start. -->\n")
	writeDoc(t, root, "flows/b.md", "# B\n<!-- summary: Second flow. -->\n")
	writeDoc(t, root, "flows/a.md", "# A\n<!-- summary: First flow. -->\nbody\n")
	writeDoc(t, root, "INVENTORY.md", "stale")
	writeDoc(t, root, "walkthroughs/page.html", "<html></html>")

	got, err := Inventory(root, "docs")
	if err != nil {
		t.Fatal(err)
	}
	want := header +
		"\n## docs/\n\n" +
		"- `docs/README.md` — Where to start.\n" +
		"\n## docs/flows/\n\n" +
		"- `docs/flows/a.md` — First flow.\n" +
		"- `docs/flows/b.md` — Second flow.\n"
	if got != want {
		t.Fatalf("inventory:\n%s\nwant:\n%s", got, want)
	}
}

func TestInventoryRefusesADocWithoutASummary(t *testing.T) {
	root := t.TempDir()
	writeDoc(t, root, "flows/a.md", "# A\nno summary here\n")

	_, err := Inventory(root, "docs")
	if err == nil || !strings.Contains(err.Error(), "docs/flows/a.md") {
		t.Fatalf("error = %v, want one naming docs/flows/a.md", err)
	}
}

func TestInventoryRefusesADocWithTwoSummaries(t *testing.T) {
	root := t.TempDir()
	writeDoc(t, root, "a.md", "# A\n<!-- summary: One. -->\n<!-- summary: Two. -->\n")

	if _, err := Inventory(root, "docs"); err == nil {
		t.Fatal("want an error for two summaries")
	}
}

// TestCommittedInventoryIsFresh fails when a doc was added, removed or had its
// summary changed without regenerating docs/INVENTORY.md.
func TestCommittedInventoryIsFresh(t *testing.T) {
	want, err := Inventory(docsDir, "docs")
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(docsDir, InventoryFile))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("docs/%s is stale: run `go run ./tools/docsindex` and commit the result", InventoryFile)
	}
}
