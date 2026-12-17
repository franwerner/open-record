package harness

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// A fixture's records, read from its sources in the repository (evals/fixtures/<store>/records/), and the
// text blocks sessions are shown of them.

// Rec is one record of a fixture.
type Rec struct {
	Path        string
	Title       string
	Description string
	Body        string
}

// Draft is the draft of a record a case gives a flow.
type Draft struct {
	Title       string
	Description string
	Body        string
}

var (
	loadedMu sync.Mutex
	loaded   = map[string][]Rec{}
)

// FixtureRecords returns every record of one component of a fixture store — its decisions, and the specs
// naming it — in path order.
func FixtureRecords(store, component string) ([]Rec, error) {
	key := store + "/" + component
	loadedMu.Lock()
	defer loadedMu.Unlock()
	if hit, ok := loaded[key]; ok {
		return hit, nil
	}
	base := filepath.Join(Evals(), "fixtures", store, "records")
	var files []string
	err := filepath.WalkDir(base, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(p, ".md") {
			rel, _ := filepath.Rel(base, p)
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	out := []Rec{}
	for _, p := range files {
		raw, err := ReadFile(filepath.Join(base, filepath.FromSlash(p)))
		if err != nil {
			return nil, err
		}
		text := string(raw)
		var head, body string
		if cut := strings.Index(text, "\n---\n"); cut >= 0 {
			head, body = text[:cut], text[cut+5:]
		} else {
			// As slice(0, -1) and slice(4) cut a text with no end of frontmatter.
			head, body = text[:max(0, len(text)-1)], text[min(4, len(text)):]
		}
		if strings.HasPrefix(p, "decisions/") && segment(p, 1) != component {
			continue
		}
		if strings.HasPrefix(p, "specs/") && !contains(strings.Fields(field(head, "components")), component) {
			continue
		}
		out = append(out, Rec{Path: p, Title: field(head, "title"), Description: field(head, "description"), Body: strings.TrimSpace(body)})
	}
	loaded[key] = out
	return out, nil
}

func segment(p string, i int) string {
	parts := strings.Split(p, "/")
	if i < len(parts) {
		return parts[i]
	}
	return ""
}

func field(head, k string) string {
	m := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(k) + `: (.*)$`).FindStringSubmatch(head)
	if m == nil {
		return ""
	}
	return m[1]
}

// Group is the folder a record is filed in: decisions/<component>/<concern>, or specs/<type>.
func Group(p string) string {
	n := 2
	if strings.HasPrefix(p, "decisions/") {
		n = 3
	}
	parts := strings.Split(p, "/")
	return strings.Join(parts[:min(n, len(parts))], "/")
}

// Lines lists records one per line: number, path, title and description.
func Lines(rs []Rec) string {
	var b strings.Builder
	for i, r := range rs {
		fmt.Fprintf(&b, "%d. %s | %s | %s\n", i+1, r.Path, r.Title, r.Description)
	}
	return b.String()
}

// Full gives records in full.
func Full(rs []Rec) string {
	var b strings.Builder
	for i, r := range rs {
		fmt.Fprintf(&b, "\n===== %d. %s\n%s\n%s\n\n%s\n", i+1, r.Path, r.Title, r.Description, r.Body)
	}
	return b.String()
}

// DraftText is how a draft is shown to a session.
func DraftText(d Draft) string {
	return fmt.Sprintf("Title: %s\nDescription: %s\n\n%s\n", d.Title, d.Description, d.Body)
}
