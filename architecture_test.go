package openrecord

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The layering rules in docs/ARCHITECTURE.md that a machine can check live
// here, so a change that breaks one fails `go test` instead of waiting for a
// reviewer to notice.

// processAdapters are the only packages allowed to start processes: every git,
// `sh -c` or qmd invocation goes through one of them, so the code that decides
// what to do never also decides how a process is run.
var processAdapters = []string{"internal/infra/", "internal/qmd/"}

func TestOnlyInfraAdaptersStartProcesses(t *testing.T) {
	for file, imports := range nonTestImports(t, "internal") {
		if !imports["os/exec"] || underAny(file, processAdapters) {
			continue
		}
		t.Errorf("%s imports os/exec; run processes through internal/infra (git, shell) or internal/qmd", file)
	}
}

// nonTestImports maps every non-test Go file under root to the set of
// packages it imports.
func nonTestImports(t *testing.T, root string) map[string]map[string]bool {
	t.Helper()
	result := map[string]map[string]bool{}
	files := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		parsed, err := parser.ParseFile(files, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		imports := map[string]bool{}
		for _, spec := range parsed.Imports {
			value, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			imports[value] = true
		}
		result[filepath.ToSlash(path)] = imports
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result) == 0 {
		t.Fatalf("no Go files found under %s", root)
	}
	return result
}

func underAny(file string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(file, prefix) {
			return true
		}
	}
	return false
}
