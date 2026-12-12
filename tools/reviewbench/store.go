package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/franwerner/open-record/internal/frontmatter"
	"github.com/franwerner/open-record/internal/search"
	"github.com/franwerner/open-record/internal/store"
)

// record is one record of the store: its store-relative path, title and
// description, the raw file (for search.Chunks) and its body (what the
// reviewer reads in full and DeepSeek quotes from).
type record struct {
	Path        string
	Title       string
	Description string
	Raw         string
	Body        string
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
			if entry.IsDir() || filepath.Ext(path) != ".md" || entry.Name() == "INDEX.md" {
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
			records[path] = record{
				Path: path, Title: title, Description: description,
				Raw: string(raw), Body: document.Body,
			}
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

// searchRepo is a temporary project holding a copy of the store, so search.Run
// can store its searches there and never in the fixture's build.
type searchRepo struct {
	dir         string
	forValues   []string
	coordinates []store.Coordinate
}

// newSearchRepo copies the store and scopes every search to the whole of it:
// each decision component, and specs — what an agent passes to --for to see
// everything.
func newSearchRepo(storeDir string, records map[string]record) (*searchRepo, error) {
	dir, err := os.MkdirTemp("", "reviewbench-repo-*")
	if err != nil {
		return nil, err
	}
	repo := &searchRepo{dir: dir}
	if err := os.CopyFS(filepath.Join(dir, store.Root), os.DirFS(storeDir)); err != nil {
		repo.Close()
		return nil, err
	}
	components := map[string]bool{}
	for path := range records {
		segments := strings.Split(path, "/")
		if segments[0] == "decisions" && len(segments) > 1 {
			components[segments[1]] = true
		}
	}
	for component := range components {
		repo.forValues = append(repo.forValues, "decisions/"+component)
	}
	sort.Strings(repo.forValues)
	repo.forValues = append(repo.forValues, "specs")
	for _, value := range repo.forValues {
		coordinate, err := store.ParseCoordinate(value)
		if err != nil {
			repo.Close()
			return nil, err
		}
		repo.coordinates = append(repo.coordinates, coordinate)
	}
	return repo, nil
}

func (r *searchRepo) Close() { os.RemoveAll(r.dir) } //nolint:errcheck,gosec // best-effort removal of a temporary directory

// search runs the product's search for one query with the given ports.
func (r *searchRepo) search(deps search.Deps, q query) (search.Output, error) {
	output, err := search.Run(deps, search.Request{
		For:         r.forValues,
		Coordinates: r.coordinates,
		Literal:     q.Literal,
		Questions:   []string{q.Prompt},
		Context:     q.Prompt,
		Repo:        r.dir,
		Main:        r.dir,
	})
	if err != nil {
		return search.Output{}, fmt.Errorf("search for %s: %w", q.ID, err)
	}
	return output, nil
}

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }
