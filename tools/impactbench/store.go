package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/franwerner/open-record/internal/frontmatter"
	"github.com/franwerner/open-record/internal/store"
)

// record is one record of the store: its store-relative path, title and
// description (what Jev reads) and the raw file (what is chunked and
// embedded). The dry run estimates tokens from them.
type record struct {
	Path        string
	Title       string
	Description string
	Raw         string
	// Links are the records its serves, depends-on and qualifies name, as
	// written (a qualifies entry may carry an #anchor).
	Links []string
}

// loadRecords reads every record under a store's decisions/ and specs/,
// indexes excluded, keyed by path.
func loadRecords(storeDir string) (map[string]record, error) {
	fsys := os.DirFS(storeDir)
	records := map[string]record{}
	for _, root := range []string{"decisions", "specs"} {
		err := fs.WalkDir(fsys, root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() || filepath.Ext(path) != ".md" || entry.Name() == store.IndexFile {
				return nil
			}
			raw, err := fs.ReadFile(fsys, path)
			if err != nil {
				return err
			}
			document, err := frontmatter.Parse(raw)
			if err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			title, _ := document.String(store.FieldTitle)
			description, _ := document.String(store.FieldDescription)
			var links []string
			for _, field := range []string{store.FieldServes, store.FieldDependsOn, store.FieldQualifies} {
				values, _ := document.Strings(field)
				links = append(links, values...)
			}
			records[path] = record{Path: path, Title: title, Description: description, Raw: string(raw), Links: links}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("%s holds no records under decisions/ or specs/", storeDir)
	}
	return records, nil
}

// project is a temporary project holding a copy of the store, so the ranked
// impact and the search store their searches there and never in the
// fixture's build. It has no .git: the product then finds code annotations
// by walking the copy, which holds no code, as a built fixture holds none.
type project struct {
	dir string
}

func newProject(storeDir string) (*project, error) {
	dir, err := os.MkdirTemp("", "impactbench-repo-*")
	if err != nil {
		return nil, err
	}
	p := &project{dir: dir}
	if err := os.CopyFS(filepath.Join(dir, store.Root), os.DirFS(storeDir)); err != nil {
		p.Close()
		return nil, err
	}
	return p, nil
}

func (p *project) Close() { os.RemoveAll(p.dir) } //nolint:errcheck,gosec // best-effort removal of a temporary directory

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }
