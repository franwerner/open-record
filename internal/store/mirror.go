package store

import (
	"io"
	"os"
	"path/filepath"
)

// ignoredStoreEntries are the top-level names under .openrecord/ that git
// ignores and a worktree never carries: they live in the main checkout only
// (see runs.MainCheckout). ".qmd" is the index an older version kept, which
// nothing reads any more but a store may still hold: it is never copied
// either.
var ignoredStoreEntries = map[string]bool{"runs": true, ".searches": true, ".embeddings": true, ".qmd": true, ".env": true, GrantsDir: true}

// Mirror makes dst's versioned part of .openrecord/ exactly src's:
// everything but the ignored entries is removed from dst, then copied over
// from src. A run's worktree gets the store this way: the records as they
// stand in the main checkout, uncommitted ones included.
func Mirror(src, dst string) error {
	if entries, err := os.ReadDir(dst); err == nil {
		for _, entry := range entries {
			if ignoredStoreEntries[entry.Name()] {
				continue
			}
			if err := os.RemoveAll(filepath.Join(dst, entry.Name())); err != nil {
				return err
			}
		}
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if ignoredStoreEntries[entry.Name()] {
			continue
		}
		if err := copyPath(filepath.Join(src, entry.Name()), filepath.Join(dst, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}

func copyPath(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if info.IsDir() {
		if err := os.MkdirAll(dst, info.Mode().Perm()); err != nil {
			return err
		}
		entries, err := os.ReadDir(src)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if err := copyPath(filepath.Join(src, entry.Name()), filepath.Join(dst, entry.Name())); err != nil {
				return err
			}
		}
		return nil
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
