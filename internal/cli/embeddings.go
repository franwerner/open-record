package cli

import (
	"path/filepath"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/infra/embeddings"
	"github.com/franwerner/open-record/internal/setup"
	"github.com/franwerner/open-record/internal/store"
)

// embeddingsCacheDir is where search keeps the vectors it receives: the main
// checkout's .openrecord/.embeddings, made absolute, so every worktree of a
// repository reuses the same vectors, as it reuses .searches/.
func embeddingsCacheDir(env Env) (string, error) {
	main, err := filepath.Abs(env.Main)
	if err != nil {
		return "", Errorf(finding.CodeUsage, "resolving the main checkout: %v", err)
	}
	return filepath.Join(main, filepath.FromSlash(store.Root), embeddings.DirName), nil
}

// runEmbeddingsStatus is `openrecord embeddings status`
// (setup.EmbeddingsStatus): whether a search could embed its scope, reported
// on stdout. A report that is not ready exits non-zero on top of it, as `jev
// status` does.
func runEmbeddingsStatus(env Env, args []string) error {
	flags := flagSet("embeddings status")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	cacheDir, err := embeddingsCacheDir(env)
	if err != nil {
		return err
	}
	report, err := setup.EmbeddingsStatus(setupDeps(), setup.EmbeddingsStatusInput{CacheDir: cacheDir, Vars: env.Vars})
	if err != nil {
		return err
	}
	if err := env.WriteJSON(report); err != nil {
		return err
	}
	if !report.Ready() {
		return errExitWithReport
	}
	return nil
}
