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

// module is the import path every package of this repository starts with.
const module = "github.com/franwerner/open-record/"

// featureAllowedImports is the dependency table in docs/ARCHITECTURE.md: for
// each feature package, the other features it may import. A feature missing
// from the table, or a pair missing from its row, is forbidden — so a new
// feature starts with no allowance until the table says otherwise.
var featureAllowedImports = map[string][]string{
	"records":    nil,
	"governance": nil,
	"search":     nil,
	"verify":     {"governance"},
	"runs":       {"verify", "governance"},
	"guard":      {"runs"},
	"setup":      nil,
}

func TestFeaturesImportOnlyAllowedFeatures(t *testing.T) {
	for file, imports := range nonTestImports(t, "internal") {
		feature := featureOf(file)
		if feature == "" {
			continue
		}
		allowed := map[string]bool{feature: true}
		for _, other := range featureAllowedImports[feature] {
			allowed[other] = true
		}
		for imported := range imports {
			target, isFeature := importedFeature(imported)
			if isFeature && !allowed[target] {
				t.Errorf("%s imports feature %s; docs/ARCHITECTURE.md lets %s use only %v",
					file, target, feature, featureAllowedImports[feature])
			}
		}
	}
}

// outsideWorldImports are the standard packages that reach the outside
// world on their own. A feature declares a port for what it needs and cli
// wires an adapter from internal/infra in (rule 3), so a feature importing
// one of these has bypassed its ports.
var outsideWorldImports = []string{"os/exec", "net/http"}

func TestFeaturesReachTheOutsideWorldOnlyThroughPorts(t *testing.T) {
	for file, imports := range nonTestImports(t, "internal") {
		feature := featureOf(file)
		if feature == "" {
			continue
		}
		for _, forbidden := range outsideWorldImports {
			if imports[forbidden] {
				t.Errorf("%s imports %s; feature %s must declare a port in its ports.go and receive an adapter from internal/infra",
					file, forbidden, feature)
			}
		}
	}
}

// sharedPackages sit below the features (docs/ARCHITECTURE.md, "The
// layers"): every feature may use them, so none of them may reach the
// outside world itself — a feature's port is the only way in, and a shared
// package that ran git would carry that call into every feature using it.
var sharedPackages = []string{
	"internal/check/", "internal/annotation/", "internal/store/", "internal/finding/",
	"internal/frontmatter/", "internal/catalogue/", "internal/verification/", "internal/projectenv/",
}

func TestSharedPackagesReachNoAdapter(t *testing.T) {
	for file, imports := range nonTestImports(t, "internal") {
		if !underAny(file, sharedPackages) {
			continue
		}
		for imported := range imports {
			if imported == "os/exec" || imported == "net/http" || strings.HasPrefix(imported, module+"internal/infra/") ||
				imported == module+"internal/qmd" || imported == module+"internal/jev" || imported == module+"internal/emit" {
				t.Errorf("%s imports %s; a shared package receives what it needs from the outside world from its caller", file, imported)
			}
		}
	}
}

func TestNothingImportsCli(t *testing.T) {
	for file, imports := range nonTestImports(t, "internal") {
		if strings.HasPrefix(file, "internal/cli/") {
			continue
		}
		if imports[module+"internal/cli"] {
			t.Errorf("%s imports internal/cli; cli is the outermost layer and nothing below it may depend on it", file)
		}
	}
}

// featureOf names the feature package file belongs to, or "" when it belongs
// to no feature.
func featureOf(file string) string {
	rest, ok := strings.CutPrefix(file, "internal/")
	if !ok {
		return ""
	}
	name, _, _ := strings.Cut(rest, "/")
	if _, isFeature := featureAllowedImports[name]; isFeature {
		return name
	}
	return ""
}

// importedFeature names the feature an import path points into, if any.
func importedFeature(imported string) (string, bool) {
	rest, ok := strings.CutPrefix(imported, module+"internal/")
	if !ok {
		return "", false
	}
	name, _, _ := strings.Cut(rest, "/")
	_, isFeature := featureAllowedImports[name]
	return name, isFeature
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
