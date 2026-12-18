package openrecord

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The layering rules in docs/ARCHITECTURE.md that a machine can check live
// here, so a change that breaks one fails `go test` instead of waiting for a
// reviewer to notice.

// processAdapters are the only packages allowed to start processes: every git
// or `sh -c` invocation goes through one of them, so the code that decides
// what to do never also decides how a process is run.
var processAdapters = []string{"internal/infra/"}

// processStarts are the calls outside os/exec that start or replace a
// process.
var processStarts = map[string]bool{"os.StartProcess": true, "syscall.Exec": true, "syscall.ForkExec": true, "syscall.StartProcess": true}

func TestOnlyInfraAdaptersStartProcesses(t *testing.T) {
	for _, root := range []string{"internal", "cmd"} {
		for file, imports := range nonTestImports(t, root) {
			if imports["os/exec"] && !underAny(file, processAdapters) {
				t.Errorf("%s imports os/exec; run processes through an adapter under internal/infra (git, shell)", file)
			}
		}
		for file, calls := range nonTestCalls(t, root) {
			if underAny(file, processAdapters) {
				continue
			}
			for _, call := range calls {
				if processStarts[call] {
					t.Errorf("%s calls %s; run processes through an adapter under internal/infra", file, call)
				}
			}
		}
	}
}

// module is the import path every package of this repository starts with.
const module = "github.com/franwerner/open-record/"

// featureAllowedImports is the dependency table in docs/ARCHITECTURE.md: for
// each feature package, the other features it may import. Its keys are also
// what makes a package a feature: a new internal/ package is refused by
// TestEveryInternalPackageHasALayer until it is placed here (as a feature,
// with no allowance until its row says otherwise) or in layers.
var featureAllowedImports = map[string][]string{
	"records":    nil,
	"governance": {"search"},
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

// reachesOutside reports whether an import reaches the outside world on its
// own: a process, the network, or any adapter under internal/infra/ (Jev,
// embeddings and bundle emitting included, and adapters added later). A feature declares
// a port for what it needs and cli wires the adapter in (rule 3); a shared
// package receives it from its caller.
func reachesOutside(imported string) bool {
	switch imported {
	case "os/exec", "net/http":
		return true
	}
	return strings.HasPrefix(imported, module+"internal/infra/")
}

func TestFeaturesReachTheOutsideWorldOnlyThroughPorts(t *testing.T) {
	for file, imports := range nonTestImports(t, "internal") {
		feature := featureOf(file)
		if feature == "" {
			continue
		}
		for imported := range imports {
			if reachesOutside(imported) {
				t.Errorf("%s imports %s; feature %s must declare a port in its ports.go and receive an adapter from internal/infra",
					file, imported, feature)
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
			if reachesOutside(imported) {
				t.Errorf("%s imports %s; a shared package receives what it needs from the outside world from its caller", file, imported)
			}
		}
	}
}

// environmentCalls read or change the process environment. A feature
// receives the values it needs from cli, which merges .openrecord/.env in
// (internal/projectenv), so a feature reading the environment itself would
// see a different answer than the command that called it.
var environmentCalls = map[string]bool{
	"os.Getenv": true, "os.LookupEnv": true, "os.Environ": true, "os.Setenv": true, "os.Unsetenv": true, "os.ExpandEnv": true,
	"syscall.Getenv": true, "syscall.Environ": true, "syscall.Setenv": true, "syscall.Unsetenv": true,
}

func TestFeaturesNeverReadTheEnvironment(t *testing.T) {
	for file, calls := range nonTestCalls(t, "internal") {
		feature := featureOf(file)
		if feature == "" {
			continue
		}
		for _, call := range calls {
			if environmentCalls[call] {
				t.Errorf("%s calls %s; feature %s receives environment values from cli", file, call, feature)
			}
		}
	}
}

// clockCalls read the wall clock or wait on it. Features take a Clock port
// (rule 3) and shared packages take the time as a parameter, so a test can
// fix it.
var clockCalls = map[string]bool{
	"time.Now": true, "time.Since": true, "time.Until": true, "time.Sleep": true, "time.After": true,
	"time.Tick": true, "time.NewTimer": true, "time.NewTicker": true, "time.AfterFunc": true,
}

func TestFeaturesAndSharedPackagesNeverReadTheClock(t *testing.T) {
	for file, calls := range nonTestCalls(t, "internal") {
		if featureOf(file) == "" && !underAny(file, sharedPackages) {
			continue
		}
		for _, call := range calls {
			if clockCalls[call] {
				t.Errorf("%s calls %s; take the time from a Clock port or as a parameter", file, call)
			}
		}
	}
}

// fileWrites are the standard functions that change the file system. A
// *os.File to write through can only come from os.Create or os.OpenFile,
// both listed.
var fileWrites = map[string]bool{
	"os.WriteFile": true, "os.Create": true, "os.CreateTemp": true, "os.OpenFile": true, "os.Mkdir": true,
	"os.MkdirAll": true, "os.MkdirTemp": true, "os.Remove": true, "os.RemoveAll": true, "os.Rename": true,
	"os.Chmod": true, "os.Chtimes": true, "os.Symlink": true, "os.Link": true, "os.Truncate": true,
	"ioutil.WriteFile": true, "ioutil.TempFile": true, "ioutil.TempDir": true,
}

// indirectWrites are the functions of projectenv and of this module's
// adapters that change the file system on the caller's behalf: the vector
// cache an embeddings Client writes while embedding (Client.Embed, matched by
// method name as ".Embed"), the emitted bundle and its manifest, and the
// `.env` ignore line. Calling one is writing, as surely as calling
// os.WriteFile.
var indirectWrites = map[string]bool{
	"projectenv.EnsureIgnored": true,
	".Embed":                   true,
	"emit.Write":               true, "emit.Remove": true, "emit.SaveManifest": true,
}

// cliWriteAllowed is where cli may still call an indirect write: its
// composition root — the *_deps.go files, whose adapter wrappers a use case
// calls through its ports, so the use case decides when — and cli.go's
// housekeeping before and after every dispatched command, which keeps
// `.openrecord/.env` out of git whatever the command was.
func cliWriteAllowed(file, call string) bool {
	if strings.HasSuffix(file, "_deps.go") {
		return true
	}
	return file == "internal/cli/cli.go" && call == "projectenv.EnsureIgnored"
}

// TestCliWritesNoFile keeps cli an adapter: every write to the store or
// anywhere else happens in a feature (or store), never in argument parsing —
// neither directly nor through an adapter or projectenv, except where
// cliWriteAllowed says.
func TestCliWritesNoFile(t *testing.T) {
	for file, calls := range nonTestCalls(t, "internal/cli") {
		for _, call := range calls {
			if fileWrites[call] || call == ".Save" || (indirectWrites[call] && !cliWriteAllowed(file, call)) {
				t.Errorf("%s calls %s; cli only parses arguments, calls a use case and writes its result", file, call)
			}
		}
	}
}

// Layer ranks, lowest first (docs/ARCHITECTURE.md, "The layers"). A package
// may import only packages ranked below it, or of its own rank when that
// rank is a group of peers (data, shared rules). Features rank between the
// shared rules and cli, and import each other only as featureAllowedImports
// says. Adapters sit beside the stack: they may use only the base.
const (
	rankBase = iota
	rankData
	rankStore
	rankShared
	rankFeature
	rankCli
	rankAdapter
)

// layers places every package directly under internal/ (and every adapter
// under internal/infra/). A package missing from it fails
// TestEveryInternalPackageHasALayer, so a new package is placed — and a new
// feature added to featureAllowedImports — before any other rule can skip it.
var layers = map[string]int{
	"finding": rankBase, "frontmatter": rankBase,
	"catalogue": rankData, "verification": rankData,
	"store":      rankStore,
	"annotation": rankShared, "check": rankShared, "projectenv": rankShared,
	"cli":   rankCli,
	"infra": rankAdapter,
}

// peerRanks are the ranks whose packages may import one another.
var peerRanks = map[int]bool{rankData: true, rankShared: true}

// layerOf ranks an internal package by its first path segment.
func layerOf(pkg string) (int, bool) {
	name, _, _ := strings.Cut(pkg, "/")
	if _, isFeature := featureAllowedImports[name]; isFeature {
		return rankFeature, true
	}
	rank, ok := layers[name]
	return rank, ok
}

func TestEveryInternalPackageHasALayer(t *testing.T) {
	entries, err := os.ReadDir("internal")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if _, ok := layerOf(entry.Name()); !ok {
			t.Errorf("internal/%s has no layer: place it in docs/ARCHITECTURE.md and in layers (or, for a feature, featureAllowedImports) in architecture_test.go", entry.Name())
		}
	}
}

func TestDependenciesPointDown(t *testing.T) {
	for file, imports := range nonTestImports(t, "internal") {
		pkg := strings.TrimPrefix(filepath.ToSlash(filepath.Dir(file)), "internal/")
		from, ok := layerOf(pkg)
		if !ok || from == rankFeature || from == rankCli {
			continue // features: TestFeaturesImportOnlyAllowedFeatures; cli may use everything below it
		}
		for imported := range imports {
			target, isInternal := strings.CutPrefix(imported, module+"internal/")
			if !isInternal {
				continue
			}
			if strings.SplitN(target, "/", 2)[0] == strings.SplitN(pkg, "/", 2)[0] {
				continue // the same package, or a sub-package of it
			}
			to, ok := layerOf(target)
			if !ok {
				continue // reported by TestEveryInternalPackageHasALayer
			}
			allowed := to < from || (to == from && peerRanks[from])
			if from == rankAdapter {
				allowed = to == rankBase
			}
			if !allowed {
				t.Errorf("%s imports internal/%s; dependencies point down only (docs/ARCHITECTURE.md, rule 1)", file, target)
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

// TestEvalsImportNothingOfTheProduct keeps evals/ a black box test of the
// product: an eval drives the openrecord binary as the lab user orlab, so no
// package under evals/, tests included, may import internal/ (or the binary's
// own cmd/), where it would measure code instead of the product as it ships.
// The one exception is evals/tools/: measurements of the product's internal
// mechanisms (chunking, serving), which need its packages directly.
func TestEvalsImportNothingOfTheProduct(t *testing.T) {
	problems, checked, err := evalsImportProblems("evals")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
	if checked == 0 {
		t.Fatal("no Go files found under evals")
	}
}

// TestAnImportOfTheProductUnderEvalsIsCaught plants a file importing
// internal/ in the harness of a copy of evals/: the rule must report it.
func TestAnImportOfTheProductUnderEvalsIsCaught(t *testing.T) {
	root := plantImport(t, filepath.Join("evals", "harness", "planted.go"), "harness")
	problems, _, err := evalsImportProblems(filepath.Join(root, "evals"))
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 1 || !strings.Contains(problems[0], "planted.go imports "+module+"internal/search") {
		t.Errorf("want the planted import reported, got %q", problems)
	}
}

// TestEvalsToolsMayImportTheProduct plants the same import under evals/tools/:
// the rule allows it there.
func TestEvalsToolsMayImportTheProduct(t *testing.T) {
	root := plantImport(t, filepath.Join("evals", "tools", "bench", "planted.go"), "main")
	problems, checked, err := evalsImportProblems(filepath.Join(root, "evals"))
	if err != nil {
		t.Fatal(err)
	}
	if checked != 1 || len(problems) != 0 {
		t.Errorf("want evals/tools allowed to import internal/, got %d files checked and %q", checked, problems)
	}
}

// plantImport writes, under a temporary directory, a Go file at rel in package
// pkg that imports internal/search, and returns the directory.
func plantImport(t *testing.T, rel, pkg string) string {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	src := "package " + pkg + "\n\nimport _ \"" + module + "internal/search\"\n"
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	return root
}

// evalsImportProblems walks root, an evals/ directory, and reports every Go
// file outside its tools/ that imports internal/ or cmd/, and how many Go
// files it checked.
func evalsImportProblems(root string) ([]string, int, error) {
	files := token.NewFileSet()
	checked := 0
	var problems []string
	tools := filepath.Join(root, "tools")
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		parsed, err := parser.ParseFile(files, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		checked++
		if strings.HasPrefix(path, tools+string(filepath.Separator)) {
			return nil
		}
		for _, spec := range parsed.Imports {
			imported, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if strings.HasPrefix(imported, module+"internal/") || strings.HasPrefix(imported, module+"cmd/") {
				problems = append(problems, fmt.Sprintf("%s imports %s; evals test the product through the binary, never its packages (only evals/tools/ may)", filepath.ToSlash(path), imported))
			}
		}
		return nil
	})
	return problems, checked, err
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

// callPackages are the packages whose calls the checks above look for, by
// import path; a call is named after the path's last element ("os.Getenv",
// "ioutil.WriteFile", "emit.Write") whatever name the file imports it under.
var callPackages = map[string]string{
	"os": "os", "syscall": "syscall", "io/ioutil": "ioutil", "time": "time",
	module + "internal/projectenv": "projectenv", module + "internal/infra/emit": "emit",
}

// watchedMethods are the method names nonTestCalls records, as "."+name,
// whatever their receiver: Save, the store's persistence methods, and Embed,
// the embeddings Client's, which writes its vector cache. Without type
// information a method is known only by its name.
var watchedMethods = map[string]bool{"Save": true, "Embed": true}

// nonTestCalls maps every non-test Go file under root to the calls it makes
// into callPackages, plus "."+name for any method call named in
// watchedMethods.
func nonTestCalls(t *testing.T, root string) map[string][]string {
	t.Helper()
	result := map[string][]string{}
	files := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		parsed, err := parser.ParseFile(files, path, nil, 0)
		if err != nil {
			return err
		}
		local := map[string]string{}
		for _, spec := range parsed.Imports {
			imported, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			canonical, watched := callPackages[imported]
			if !watched {
				continue
			}
			name := filepath.Base(imported)
			if spec.Name != nil {
				name = spec.Name.Name
			}
			local[name] = canonical
		}
		var calls []string
		ast.Inspect(parsed, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			selector, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if ident, ok := selector.X.(*ast.Ident); ok && local[ident.Name] != "" {
				calls = append(calls, local[ident.Name]+"."+selector.Sel.Name)
			} else if watchedMethods[selector.Sel.Name] {
				calls = append(calls, "."+selector.Sel.Name)
			}
			return true
		})
		result[filepath.ToSlash(path)] = calls
		return nil
	})
	if err != nil {
		t.Fatal(err)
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
