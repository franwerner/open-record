// Command docsindex writes docs/INVENTORY.md: one line per document under
// docs/, taken from the document's own `<!-- summary: ... -->` line. Run it
// from the repository root after adding, removing or re-summarising a doc;
// TestCommittedInventoryIsFresh fails until the result is committed.
//
// Usage: go run ./tools/docsindex
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	inventory, err := Inventory("docs", "docs")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(filepath.Join("docs", InventoryFile), []byte(inventory), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
