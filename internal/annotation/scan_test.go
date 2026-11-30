package annotation

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type fakeGit struct {
	out   string
	err   error
	calls [][]string
}

func (f *fakeGit) Output(dir string, args ...string) ([]byte, error) {
	f.calls = append(f.calls, append([]string{dir}, args...))
	return []byte(f.out), f.err
}

func writeFiles(t *testing.T, repo string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		full := filepath.Join(repo, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func scannedFiles(t *testing.T, repo string, git Git) []string {
	t.Helper()
	mentions, err := Scan(repo, git)
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, mention := range mentions {
		files = append(files, mention.File)
	}
	return files
}

func TestScanReadsOnlyWhatGitListsInAGitRepository(t *testing.T) {
	repo := t.TempDir()
	writeFiles(t, repo, map[string]string{
		".git/HEAD":          "ref: refs/heads/main\n",
		"src/a.go":           "// @record:decisions/api/a.md\n",
		"src/ignored.go":     "// @record:decisions/api/b.md\n",
		".openrecord/x.json": "@record:decisions/api/c.md",
		"docs/example.md":    "@record:decisions/api/d.md",
	})
	git := &fakeGit{out: "src/a.go\n.openrecord/x.json\ndocs/example.md\n"}

	got := scannedFiles(t, repo, git)

	if !reflect.DeepEqual(got, []string{"src/a.go"}) {
		t.Errorf("scanned %v, want only src/a.go (git's listing, minus .openrecord/ and *.md)", got)
	}
	want := [][]string{{repo, "ls-files", "--cached", "--others", "--exclude-standard"}}
	if !reflect.DeepEqual(git.calls, want) {
		t.Errorf("git calls = %v, want %v", git.calls, want)
	}
}

func TestScanWalksWhenGitCannotList(t *testing.T) {
	repo := t.TempDir()
	writeFiles(t, repo, map[string]string{
		".git/HEAD": "not really a repository\n",
		"src/a.go":  "// @record:decisions/api/a.md\n",
	})
	git := &fakeGit{err: errors.New("not a git repository")}

	if got := scannedFiles(t, repo, git); !reflect.DeepEqual(got, []string{"src/a.go"}) {
		t.Errorf("scanned %v, want the walk to find src/a.go", got)
	}
}

func TestScanNeverAsksGitOutsideAGitRepository(t *testing.T) {
	repo := t.TempDir()
	writeFiles(t, repo, map[string]string{"src/a.go": "// @record:decisions/api/a.md\n"})
	git := &fakeGit{}

	if got := scannedFiles(t, repo, git); !reflect.DeepEqual(got, []string{"src/a.go"}) {
		t.Errorf("scanned %v, want src/a.go", got)
	}
	if len(git.calls) != 0 {
		t.Errorf("git was called %v with no .git directory", git.calls)
	}
}
