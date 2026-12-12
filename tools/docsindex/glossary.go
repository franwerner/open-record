package main

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// GlossaryFile is the shared vocabulary, at the top of the docs folder.
const GlossaryFile = "GLOSSARY.md"

// AvoidedTerms reads every glossary table that has a "Term" and an "Avoid"
// column and returns each avoided word (lower case) with the term to use
// instead. An "Avoid" cell lists words separated by commas, quoted or not;
// "—" or an empty cell lists none.
func AvoidedTerms(glossary string) map[string]string {
	avoided := map[string]string{}
	termCol, avoidCol := -1, -1
	for _, line := range strings.Split(glossary, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") {
			termCol, avoidCol = -1, -1
			continue
		}
		cells := strings.Split(strings.Trim(line, "|"), "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		if termCol < 0 {
			for i, cell := range cells {
				switch cell {
				case "Term":
					termCol = i
				case "Avoid":
					avoidCol = i
				}
			}
			if avoidCol < 0 {
				termCol = -1
			}
			continue
		}
		if avoidCol >= len(cells) || termCol >= len(cells) || strings.HasPrefix(cells[0], "---") {
			continue
		}
		term := strings.Trim(cells[termCol], "`* ")
		for _, word := range strings.Split(cells[avoidCol], ",") {
			word = strings.ToLower(strings.Trim(strings.TrimSpace(word), "\"`“”"))
			if word != "" && word != "—" && word != "-" {
				avoided[word] = term
			}
		}
	}
	return avoided
}

// AvoidedUses reads the glossary under root and returns every line of the
// other docs (paths shown under prefix) that uses an avoided word, as
// "path:line: uses "word"; use "term"". Code fences, the glossary itself and
// the Spanish walkthroughs are not checked.
func AvoidedUses(root, prefix string) ([]string, error) {
	raw, err := os.ReadFile(filepath.Join(root, GlossaryFile))
	if err != nil {
		return nil, err
	}
	avoided := AvoidedTerms(string(raw))
	patterns := map[string]*regexp.Regexp{}
	for word := range avoided {
		patterns[word] = regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(word) + `\b`)
	}

	var uses []string
	fsys := os.DirFS(root)
	err = fs.WalkDir(fsys, ".", func(rel string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(rel, ".md") {
			return err
		}
		if rel == GlossaryFile || strings.HasPrefix(rel, "walkthroughs/") {
			return nil
		}
		content, err := fs.ReadFile(fsys, rel)
		if err != nil {
			return err
		}
		inFence := false
		for number, line := range strings.Split(string(content), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "```") {
				inFence = !inFence
				continue
			}
			if inFence {
				continue
			}
			for word, pattern := range patterns {
				if pattern.MatchString(line) {
					uses = append(uses, fmt.Sprintf("%s:%d: uses %q; use %q", path.Join(prefix, rel), number+1, word, avoided[word]))
				}
			}
		}
		return nil
	})
	sort.Strings(uses)
	return uses, err
}
