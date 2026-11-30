package cli

import (
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	openrecord "github.com/franwerner/open-record"
)

// repoPaths are directories that exist in THIS repository and not in a project
// the skills are emitted into.
//
// This test exists because of a real bug: a skill told an agent to read the
// concerns catalogue under `docs/`, which was here and nowhere else. Nothing
// caught it, because testing inside the repository is exactly where such a
// path resolves. Anything
// a skill needs must be reachable through a command.
var repoPaths = regexp.MustCompile(`(^|[^./\w])(docs|task|internal|cmd|skills|deploy)/`)

// TestDeployedFilesNameNoPathOfThisRepository covers everything deploy
// installs — skills, subagents and shared files — not only the skills.
func TestDeployedFilesNameNoPathOfThisRepository(t *testing.T) {
	err := fs.WalkDir(openrecord.Bundle, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		raw, err := fs.ReadFile(openrecord.Bundle, path)
		if err != nil {
			return err
		}
		for number, line := range strings.Split(string(raw), "\n") {
			// The emit target is the one repository-shaped path a skill may
			// name, because the caller passes it.
			if strings.Contains(line, "--emit") {
				continue
			}
			if match := repoPaths.FindString(line); match != "" {
				t.Errorf("%s:%d names %q, which does not exist in a project — reach it through a command instead:\n  %s",
					path, number+1, strings.TrimSpace(match), strings.TrimSpace(line))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSkillsOnlyInvokeCommandsThatExist(t *testing.T) {
	known := map[string]bool{}
	var walk func(prefix string, list []*Command)
	walk = func(prefix string, list []*Command) {
		for _, command := range list {
			name := strings.TrimSpace(prefix + " " + command.Name)
			known[name] = true
			walk(name, command.Sub)
		}
	}
	walk("", commands)

	// Only inside fenced blocks: prose mentions the tool by name constantly
	// ("openrecord works without it"), and matching that finds sentences rather
	// than invocations.
	invocation := regexp.MustCompile(`^openrecord ([a-z-]+)(?: ([a-z-]+))?`)
	entries, err := openrecord.Bundle.ReadDir("skills")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		raw, err := openrecord.Bundle.ReadFile("skills/" + entry.Name() + "/SKILL.md")
		if err != nil {
			t.Fatal(err)
		}
		fenced := false
		for number, line := range strings.Split(string(raw), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "```") {
				fenced = !fenced
				continue
			}
			if !fenced {
				continue
			}
			match := invocation.FindStringSubmatch(strings.TrimSpace(line))
			if match == nil {
				continue
			}
			// A skill that tells an agent to run something the binary does not
			// have sends it into an error it cannot act on.
			if known[match[1]+" "+match[2]] || known[match[1]] {
				continue
			}
			t.Errorf("%s:%d invokes `%s`, which is not a command", entry.Name(), number+1, strings.TrimSpace(match[0]))
		}
	}
}

// A skill is prose an agent follows literally, so a flag it omits is one the
// agent will not pass — and `--components` is mandatory for every spec. The
// check is per invocation: whatever a skill shows has to be enough for that
// command to get past its own argument checking.
func TestSkillsShowTheFlagsTheirExamplesNeed(t *testing.T) {
	// Commands whose examples must carry a flag, and which flag. Kept short and
	// explicit: the interesting cases are the mandatory ones, and a longer list
	// would start asserting style rather than correctness.
	required := map[string][]string{
		"record write": {"--body"}, // --body or --body-file: both contain it
		"grep":         {"--for"},
		"search":       {"--for"},
	}
	// A spec write additionally needs --components, and only a spec does — so it
	// is keyed on the path the example writes to rather than on the command.
	specTarget := regexp.MustCompile(`^openrecord record write specs/`)

	entries, err := openrecord.Bundle.ReadDir("skills")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		raw, err := openrecord.Bundle.ReadFile("skills/" + entry.Name() + "/SKILL.md")
		if err != nil {
			t.Fatal(err)
		}
		for _, block := range fencedBlocks(string(raw)) {
			line := strings.TrimSpace(block)
			if !strings.HasPrefix(line, "openrecord ") {
				continue
			}
			for command, flags := range required {
				if !strings.HasPrefix(line, "openrecord "+command+" ") {
					continue
				}
				for _, flag := range flags {
					if !strings.Contains(block, flag) {
						t.Errorf("%s: an example of `%s` does not pass %s:\n%s",
							entry.Name(), command, flag, block)
					}
				}
			}
			if specTarget.MatchString(line) && !strings.Contains(block, "--components") {
				t.Errorf("%s: an example writes a spec without --components, which is mandatory:\n%s",
					entry.Name(), block)
			}
		}
	}
}

// Every emitted skill is a directory in somebody else's skills folder, where it
// sits beside skills from every other source they use. An unprefixed name is one
// that can silently win or lose a collision, and the loser's behaviour simply
// stops being available.
func TestEverySkillNameIsNamespaced(t *testing.T) {
	entries, err := openrecord.Bundle.ReadDir("skills")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("no skills are bundled")
	}
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), "openrecord-") {
			t.Errorf("%q is not namespaced; it can collide with a skill from anywhere else", entry.Name())
		}
	}
}

// The invocation check above is anchored to `openrecord `, so no `qmd` line in
// any skill is checked by anything. That is how the skill whose whole subject is
// registering collections came to name only `qmd query`.
//
// The list is hand-maintained, unlike the command tree — qmd is a separate
// project and this binary cannot ask it what it supports.
func TestSkillsInvokeQmdCommandsThatExist(t *testing.T) {
	known := map[string]bool{
		"query": true, "search": true, "vsearch": true, "get": true, "multi-get": true,
		"collection": true, "context": true, "ls": true, "init": true, "status": true,
		"update": true, "embed": true, "pull": true, "cleanup": true, "doctor": true,
		"mcp": true,
	}
	invocation := regexp.MustCompile(`^qmd ([a-z-]+)`)

	entries, err := openrecord.Bundle.ReadDir("skills")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		raw, err := openrecord.Bundle.ReadFile("skills/" + entry.Name() + "/SKILL.md")
		if err != nil {
			t.Fatal(err)
		}
		for _, block := range fencedBlocks(string(raw)) {
			match := invocation.FindStringSubmatch(strings.TrimSpace(block))
			if match == nil {
				continue
			}
			if !known[match[1]] {
				t.Errorf("%s invokes `qmd %s`, which is not a qmd command", entry.Name(), match[1])
			}
		}
	}
}

// fencedBlocks yields each invocation inside a fenced code block. Prose mentions
// the tools by name constantly, so matching outside a fence finds sentences.
//
// A shell continuation is folded back into one invocation: an example split
// across five lines is one command, and reading it as five is how a check for
// "does this example pass --body-file" answers no about a line that was never
// going to carry it.
func fencedBlocks(source string) []string {
	var blocks []string
	fenced := false
	held := ""
	for _, line := range strings.Split(source, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fenced = !fenced
			if held != "" {
				blocks = append(blocks, held)
				held = ""
			}
			continue
		}
		if !fenced || strings.TrimSpace(line) == "" {
			continue
		}
		trimmed := strings.TrimSpace(line)
		if held != "" {
			held += " " + trimmed
		} else {
			held = trimmed
		}
		if !strings.HasSuffix(trimmed, `\`) {
			blocks = append(blocks, strings.ReplaceAll(held, `\ `, " "))
			held = ""
		}
	}
	if held != "" {
		blocks = append(blocks, held)
	}
	return blocks
}

// referenceDocs returns docs/reference/ as one text: the human account of this
// command surface (one file per area, each command under its own anchor),
// which ships in the release archive.
func referenceDocs(t *testing.T) string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "..", "docs", "reference", "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("docs/reference/ holds no files")
	}
	parts := make([]string, 0, len(files))
	for _, path := range files {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		parts = append(parts, string(raw))
	}
	return strings.Join(parts, "\n")
}

// docs/reference/ is the human account of this command surface, and it ships in
// the release archive. Nothing kept it in step with the tree, which is how it came
// to describe flags that had been renamed and outputs that had changed shape.
//
// This is the cheapest guard that catches the worst case: a command nobody
// documented, or one documented after it was removed.
func TestEveryCommandIsDocumented(t *testing.T) {
	documented := referenceDocs(t)

	var walk func(prefix string, list []*Command)
	walk = func(prefix string, list []*Command) {
		for _, command := range list {
			name := strings.TrimSpace(prefix + " " + command.Name)
			if !strings.Contains(documented, "`"+name+"`") && !strings.Contains(documented, "openrecord "+name) {
				t.Errorf("docs/reference/ never mentions `%s`", name)
			}
			walk(name, command.Sub)
		}
	}
	walk("", commands)
}

// A flag the documentation names and the binary does not have sends a reader
// into an error they cannot act on — the same failure the skills are checked
// for, in the document a person is more likely to read.
func TestDocumentedFlagsExist(t *testing.T) {
	raw := referenceDocs(t)

	known := map[string]bool{"--repo": true, "--help": true}
	var walk func(list []*Command)
	walk = func(list []*Command) {
		for _, command := range list {
			if command.Flags != nil {
				flags := flagSet(command.Name)
				command.Flags(flags)
				flags.VisitAll(func(item *flag.Flag) { known["--"+item.Name] = true })
			}
			walk(command.Sub)
		}
	}
	walk(commands)

	// Only inside fenced blocks: prose discusses flags by name in sentences that
	// are not invocations.
	mentioned := regexp.MustCompile(`--[a-z][a-z-]*`)
	for _, block := range fencedBlocks(raw) {
		if !strings.Contains(block, "openrecord ") {
			continue
		}
		for _, flag := range mentioned.FindAllString(block, -1) {
			if !known[flag] {
				t.Errorf("docs/reference/ shows `%s`, which no command accepts:\n  %s", flag, block)
			}
		}
	}
}

// TestPublishedArchitectureIsConsistentAboutQmd guards the claim this change
// rests on: docs/reference/, docs/README.md, README.md, the affected skills and
// the internal/infra/qmd package doc all describe the same relationship with qmd —
// required for `search`, with a ranking model (Jev) also running at query
// time. Pinning the exact wording would break on every honest rephrasing, so
// this checks the specific claims that would now be false: that no model
// runs at query time, that qmd is optional for search, or that a removed
// identifier (`--with-qmd`, `INTEGRATION.md`, a stripped qmd marker) survives
// — plus that no internal Go symbol leaked into a user-facing surface.
func TestPublishedArchitectureIsConsistentAboutQmd(t *testing.T) {
	sites := map[string]string{}
	for name, path := range map[string]string{
		"README.md":                               filepath.Join("..", "..", "README.md"),
		"docs/README.md":                          filepath.Join("..", "..", "docs", "README.md"),
		"skills/openrecord-consult/SKILL.md":      filepath.Join("..", "..", "deploy", "skills", "openrecord-consult", "SKILL.md"),
		"skills/openrecord-mine/SKILL.md":         filepath.Join("..", "..", "deploy", "skills", "openrecord-mine", "SKILL.md"),
		"skills/openrecord-reconcile/SKILL.md":    filepath.Join("..", "..", "deploy", "skills", "openrecord-reconcile", "SKILL.md"),
		"skills/openrecord-setup-search/SKILL.md": filepath.Join("..", "..", "deploy", "skills", "openrecord-setup-search", "SKILL.md"),
		"internal/infra/qmd package doc":          filepath.Join("..", "infra", "qmd", "qmd.go"),
	} {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		sites[name] = string(raw)
	}
	sites["docs/reference/"] = referenceDocs(t)

	// Superseded: a claim that no model runs at query time. Jev scores every
	// scoped record against --context on every search, and qmd's own
	// embedding model runs for the meaning-based pass — both at query time.
	noModelAtQueryTime := regexp.MustCompile(`(?i)no model (runs?|is run)\b|runs? no model at query time`)
	for name, text := range sites {
		if match := noModelAtQueryTime.FindString(text); match != "" {
			t.Errorf("%s states %q — a ranking model runs at query time on every search now", name, match)
		}
	}

	// Superseded: qmd (or semantic search generally) described as optional for
	// `search`. It is required now, with no degraded mode.
	qmdOptional := regexp.MustCompile(`(?i)qmd is optional|semantic search is optional`)
	for name, text := range sites {
		if match := qmdOptional.FindString(text); match != "" {
			t.Errorf("%s states %q — qmd is required for search", name, match)
		}
	}

	// No removed identifier may survive in a published file.
	removed := []string{"--with-qmd", "WITH_QMD", "WithQmd", "with_qmd", "qmd:start", "qmd:end", "INTEGRATION.md"}
	for name, text := range sites {
		for _, identifier := range removed {
			if strings.Contains(text, identifier) {
				t.Errorf("%s names the removed identifier %q", name, identifier)
			}
		}
	}

	// No internal Go symbol belongs in a user-facing surface. The package doc
	// is excluded: it is internal by definition and names its own package's
	// symbols legitimately.
	symbols := []string{
		"runSearch", "scanLiteral(", "scanSemantic(", "searchScope(", "translateSemanticHit(",
		"collectionsFor(", "searchRecord{", "searchOutput{", "collectionScope{", "normalizeOmit(",
	}
	for name, text := range sites {
		if name == "internal/infra/qmd package doc" {
			continue
		}
		for _, symbol := range symbols {
			if strings.Contains(text, symbol) {
				t.Errorf("%s names the internal symbol %q, which is not this product's surface", name, symbol)
			}
		}
	}
}

// TestSearchIsThePublishedLookupCommand guards the spec scenario "A calling
// agent follows the published instructions": an agent looking for the
// records that govern a piece of work is told to run `openrecord search`,
// never `qmd` itself, and never to translate a `qmd://` URL by hand. It
// passes without reading INTEGRATION.md, which no longer exists.
//
// skills/openrecord-setup-search/SKILL.md is deliberately excluded — it
// legitimately shows direct `qmd query` examples for registering a store,
// which is not a lookup step.
func TestSearchIsThePublishedLookupCommand(t *testing.T) {
	sites := map[string]string{}
	for name, path := range map[string]string{
		"README.md":                          filepath.Join("..", "..", "README.md"),
		"skills/openrecord-consult/SKILL.md": filepath.Join("..", "..", "deploy", "skills", "openrecord-consult", "SKILL.md"),
		"skills/openrecord-mine/SKILL.md":    filepath.Join("..", "..", "deploy", "skills", "openrecord-mine", "SKILL.md"),
	} {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		sites[name] = string(raw)
	}
	sites["docs/reference/"] = referenceDocs(t)

	// Presence: each site shows the agent an `openrecord search --for ...
	// --literal ...` invocation — the lookup command itself, not a
	// description of it. A shell line-continuation backslash is folded first,
	// since every example here wraps its flags across lines.
	invocation := regexp.MustCompile(`openrecord search\b[^\n]*--for\s+\S+[^\n]*--literal\s`)
	for name, text := range sites {
		joined := strings.ReplaceAll(text, "\\\n", " ")
		if !invocation.MatchString(joined) {
			t.Errorf("%s never shows an `openrecord search --for ... --literal ...` invocation — an agent reading it is not told to run search", name)
		}
	}

	// Absence: never a lookup step invoking qmd itself, unqualified by
	// `openrecord `. `openrecord qmd status`/`install` is the legitimate
	// reporting/install subcommand and does not match this.
	directQmd := regexp.MustCompile(`(^|[^a-zA-Z])qmd (query|search)\b`)
	for name, text := range sites {
		if match := directQmd.FindString(text); match != "" {
			t.Errorf("%s tells an agent to invoke %q directly as a lookup step — the lookup command is `openrecord search`, not qmd itself", name, strings.TrimSpace(match))
		}
	}

	// Absence: never an instruction to translate a `qmd://` URL into a store
	// coordinate by hand. A line naming `qmd://` alongside a directive verb,
	// with no negation in the same line, reads as such an instruction.
	directive := regexp.MustCompile(`(?i)\b(strip|translate|convert|parse)\b`)
	negated := regexp.MustCompile(`(?i)\b(never|no|not|n't|nowhere)\b`)
	for name, text := range sites {
		for _, line := range strings.Split(text, "\n") {
			if !strings.Contains(line, "qmd://") {
				continue
			}
			if directive.MatchString(line) && !negated.MatchString(line) {
				t.Errorf("%s instructs translating a qmd:// URL by hand: %q", name, strings.TrimSpace(line))
			}
		}
	}
}

// TestCliDocsStateBothForRules guards the spec scenario "the CLI reference
// documents both rules". TestDocumentedFlagsExist only checks that --for is
// named as a flag somewhere; it says nothing about --for being required or
// about the bare-`decisions` rejection. Both the grep and search sections
// must state both rules, and point a reader at `map --for decisions`.
func TestCliDocsStateBothForRules(t *testing.T) {
	documented := referenceDocs(t)

	// section extracts the prose between a top-level heading and the next
	// one, so the check is scoped to that command's own section rather than
	// to the whole document.
	section := func(heading string) string {
		start := strings.Index(documented, heading)
		if start == -1 {
			t.Fatalf("docs/reference/ has no %q section", heading)
		}
		rest := documented[start+len(heading):]
		if end := strings.Index(rest, "\n## "); end != -1 {
			rest = rest[:end]
		}
		return rest
	}

	required := regexp.MustCompile("(?i)`--for`\\s+is\\s+\\*\\*required\\*\\*")
	bareDecisions := regexp.MustCompile("(?i)bare\\s+`decisions`")
	// map and --for and decisions can wrap onto different lines in the
	// rendered prose, so whitespace between them is not just a single space.
	pointer := regexp.MustCompile(`map\s+--for\s+decisions`)

	for _, heading := range []string{"## `grep`", "## `search`"} {
		body := section(heading)
		if !required.MatchString(body) {
			t.Errorf("%s section does not state that --for is required", heading)
		}
		if !bareDecisions.MatchString(body) {
			t.Errorf("%s section does not mention the bare `decisions` rejection", heading)
		}
		if !pointer.MatchString(body) {
			t.Errorf("%s section does not point a reader at `map --for decisions`", heading)
		}
	}
}

// TestRepositoryHasNoRejectedCallForm guards the spec scenario "the
// repository is free of rejected call forms". Task 4.3 verified this with a
// one-time manual sweep; this pins it as a regression test so a future
// example can't silently regress to a form the CLI itself now rejects.
//
// Scoped to the literal `openrecord grep`/`openrecord search` invocation
// text that appears in docs, skills, shell scripts and Go usage strings —
// not to Go function-call argument lists. `_test.go` files are excluded
// entirely: several tests deliberately invoke the rejected forms (a bare
// `--for decisions`, or no `--for` at all) to assert they are rejected, and
// those calls pass args as separate tokens (`"--for", "decisions"`), which
// this literal-text check would never have matched anyway. Usage-string
// placeholders (`--for COORDINATE`) and the pointer text inside the error
// messages themselves (`openrecord map --for decisions`) are excluded by
// construction: the former never spells out `decisions`, and the latter
// names `map`, not `grep`/`search`.
func TestRepositoryHasNoRejectedCallForm(t *testing.T) {
	root := filepath.Join("..", "..")
	invocation := regexp.MustCompile(`openrecord (grep|search) `)
	// Matches a bare `decisions` coordinate right after --for: the next
	// character (if any) must not continue it into `decisions/<component>`,
	// which is the accepted form.
	bareDecisions := regexp.MustCompile(`--for[ =]decisions(?:[^/\w]|$)`)

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if info.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(path, "_test.go") {
			return nil
		}
		switch filepath.Ext(path) {
		case ".go", ".md", ".sh":
		default:
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for number, line := range strings.Split(string(raw), "\n") {
			if !invocation.MatchString(line) {
				continue
			}
			if bareDecisions.MatchString(line) {
				t.Errorf("%s:%d invokes grep/search with a bare `decisions` coordinate: %s", path, number+1, strings.TrimSpace(line))
			}
			if !strings.Contains(line, "--for") {
				t.Errorf("%s:%d invokes grep/search without --for: %s", path, number+1, strings.TrimSpace(line))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
