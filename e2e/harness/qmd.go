package harness

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/infra/qmd"
)

// StubQmd writes a fake qmd onto a PATH of its own and returns an environment
// that finds it and nothing else.
//
// Everything openrecord says about semantic search is a claim about another
// program. A test that cannot choose which program that is can only assert that
// we call something — which is how "installed" came to mean "answers
// --version", a question the one broken install in the wild happens to answer.
func StubQmd(t *testing.T, script string) []string {
	t.Helper()
	dir := t.TempDir()
	if script != "" {
		path := filepath.Join(dir, "qmd")
		// /bin/sh by absolute path, and a body of nothing but builtins: the PATH
		// below holds only this stub, so anything the script had to look up —
		// including its own interpreter — would not be found.
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// A PATH holding only the stub: the machine running the tests may well have
	// a real qmd, and a test whose result depends on that is not a test.
	return []string{"PATH=" + dir, "HOME=" + t.TempDir()}
}

// WorkingQmdWithEmbeddings is workingQmd plus a `capabilities` arm reporting
// the embedding model reachable, and a `collection list` arm reporting
// exactly the collections components derives as already registered — the
// D8 "is this project indexed" check search runs before capabilities or
// query. Passing no components registers only the specs collection, which
// is how a caller builds the "not indexed yet" case for a decisions scope.
// This is the happy path every search test that is not itself about qmd's
// own failure modes, or about D8 itself, builds on.
func WorkingQmdWithEmbeddings(repo string, components ...string) string {
	project := filepath.Base(repo)
	names := qmd.Collections(project, components)
	entries := make([]string, len(names))
	for index, name := range names {
		entries[index] = fmt.Sprintf(`{"name":%q}`, name)
	}
	collections := fmt.Sprintf(`{"schemaVersion":1,"collections":[%s]}`, strings.Join(entries, ","))
	return fmt.Sprintf(`
case "$1 $2" in
  "collection list") echo '%s'; exit 0 ;;
esac
case "$1" in
  --version|-v) echo "qmd 2.8.3-mate.7"; exit 0 ;;
  status) echo "QMD Status"; exit 0 ;;
  capabilities) echo '{"schemaVersion":1,"embed":{"available":true}}'; exit 0 ;;
  query) echo "[]"; exit 0 ;;
  *) exit 0 ;;
esac
`, collections)
}

// QmdIndexingStub is a qmd double rich enough to drive `qmd index`, `qmd
// status` and `search` end to end. Every call appends one line to logPath:
// $1 $QMD_CONFIG_DIR $INDEX_PATH $QMD_EMBED_MODEL $QMD_RERANK_URL and
// whichever cache variable it saw — the evidence scenario (a) checks every
// subcommand against. Registration is tracked in a file under
// QMD_CONFIG_DIR, the same directory a real qmd's own index.yml would live
// in, so it persists across the several calls one `qmd index` run makes and
// across repeated invocations, and is wiped exactly when --rebuild deletes
// that directory — the same as the real thing.
func QmdIndexingStub(logPath string) string {
	return `
printf '%s %s %s %s %s %s\n' "$1" "$QMD_CONFIG_DIR" "$INDEX_PATH" "$QMD_EMBED_MODEL" "$QMD_RERANK_URL" "${XDG_CACHE_HOME-<unset>}" >> "` + logPath + `"
registry="$QMD_CONFIG_DIR/registry.txt"
case "$1 $2" in
  "collection list")
    printf '{"schemaVersion":1,"collections":['
    first=1
    if [ -f "$registry" ]; then
      while IFS= read -r name; do
        [ -z "$name" ] && continue
        [ "$first" = 1 ] || printf ','
        first=0
        printf '{"name":"%s"}' "$name"
      done < "$registry"
    fi
    printf ']}\n'
    exit 0 ;;
  "collection add")
    echo "$5" >> "$registry"
    exit 0 ;;
esac
case "$1" in
  --version|-v) echo "qmd 2.8.3-mate.7"; exit 0 ;;
  status) echo "QMD Status"; exit 0 ;;
  capabilities) echo '{"schemaVersion":1,"embed":{"available":true}}'; exit 0 ;;
  update) exit 0 ;;
  embed) exit 0 ;;
  query) echo "[]"; exit 0 ;;
  *) exit 0 ;;
esac
`
}

// QmdLogLines splits logPath's content into its non-empty lines, each one
// field in the "$1 $QMD_CONFIG_DIR $INDEX_PATH ..." shape qmdIndexingStub
// writes.
func QmdLogLines(t *testing.T, logPath string) []string {
	t.Helper()
	raw, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("reading the qmd call log: %v", err)
	}
	var lines []string
	for _, line := range strings.Split(string(raw), "\n") {
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}
