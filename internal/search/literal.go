package search

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// MaxLiteralTerms is how many --literal terms a search, or a ranked impact,
// takes at most.
const MaxLiteralTerms = 10

// LiteralTerms is the --literal rule: at least one term, at most
// MaxLiteralTerms, each kept exactly as given.
func LiteralTerms(raw []string) ([]string, error) {
	if len(raw) == 0 {
		return nil, finding.Errorf(finding.CodeUsage, "search needs --literal")
	}
	if len(raw) > MaxLiteralTerms {
		return nil, finding.Errorf(finding.CodeUsage, "search allows at most %d --literal terms, got %d", MaxLiteralTerms, len(raw))
	}
	return raw, nil
}

// scanLiteral runs the case-insensitive scan over every scoped record,
// against every --literal term at once. A record earns at most one entry,
// carrying every term that matched anywhere in it, the first matching line,
// and the total number of matching lines — never a hit per term, which would
// double-count a line two terms both happen to be on.
func scanLiteral(repo string, scope []scopedFile, terms []string) (map[string]Literal, error) {
	needles := make([]string, len(terms))
	for index, term := range terms {
		needles[index] = strings.ToLower(term)
	}

	hits := map[string]Literal{}
	for _, file := range scope {
		full := filepath.Join(repo, store.Root, filepath.FromSlash(file.Path))
		hit, err := scanLiteralFile(full, terms, needles)
		if err != nil {
			return nil, err
		}
		if hit != nil {
			hits[file.Path] = *hit
		}
	}
	return hits, nil
}

func scanLiteralFile(path string, terms, needles []string) (*Literal, error) {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, finding.Errorf(finding.CodeUsage, "read %s: %v", path, err)
	}
	defer file.Close()

	var matchedTerms []string
	seen := map[string]bool{}
	firstLine, hitLines := 0, 0
	firstText := ""

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for line := 1; scanner.Scan(); line++ {
		text := scanner.Text()
		lower := strings.ToLower(text)
		matchedThisLine := false
		for index, needle := range needles {
			if !strings.Contains(lower, needle) {
				continue
			}
			matchedThisLine = true
			if !seen[terms[index]] {
				seen[terms[index]] = true
				matchedTerms = append(matchedTerms, terms[index])
			}
		}
		if matchedThisLine {
			hitLines++
			if firstLine == 0 {
				firstLine = line
				firstText = strings.TrimSpace(text)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, finding.Errorf(finding.CodeUsage, "read %s: %v", path, err)
	}
	if hitLines == 0 {
		return nil, nil
	}
	return &Literal{Terms: matchedTerms, Line: firstLine, Text: firstText, Hits: hitLines}, nil
}
