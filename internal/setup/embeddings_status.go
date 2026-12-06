package setup

import (
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/projectenv"
)

// EmbeddingsSources is where the key and the endpoint override came from —
// never the key itself, which EmbeddingsStatus never puts in the report.
type EmbeddingsSources struct {
	Key      string `json:"key"`
	Endpoint string `json:"endpoint"`
}

// EmbeddingsReport is what probing the embeddings endpoint found, where the
// vectors are cached and how many there are, and the sources. The embed
// keeps every probe field at the same place in the JSON object as in `jev
// status`.
type EmbeddingsReport struct {
	EmbeddingsState
	CacheDir      string            `json:"cache_dir"`
	CachedVectors int               `json:"cached_vectors"`
	Sources       EmbeddingsSources `json:"sources"`
}

// Ready is whether a search could embed: a key is present and the endpoint
// answered. A report that is not ready still goes on stdout; the command
// exits non-zero on top of it, as `jev status` does.
func (r EmbeddingsReport) Ready() bool {
	return r.APIKey && r.Reachable
}

// EmbeddingsStatusInput is the vector cache directory search uses and the
// invocation's merged environment.
type EmbeddingsStatusInput struct {
	CacheDir string
	Vars     projectenv.Vars
}

// EmbeddingsStatus reports whether a search could embed its scope: the key
// is present (without ever revealing it), the endpoint answered a minimal
// request, and how many vectors the cache already holds. Without a key it
// never contacts the endpoint. An endpoint override that is not valid is a
// usage error, as in `jev status`.
func EmbeddingsStatus(d Deps, in EmbeddingsStatusInput) (EmbeddingsReport, error) {
	endpoint, err := d.Embeddings.Endpoint(in.Vars.Getenv)
	if err != nil {
		return EmbeddingsReport{}, finding.Errorf(finding.CodeUsage, "%v", err)
	}
	cached, err := d.Embeddings.CachedVectors(in.CacheDir)
	if err != nil {
		return EmbeddingsReport{}, finding.Errorf(finding.CodeUsage, "reading %s: %v", in.CacheDir, err)
	}
	state := d.Embeddings.Probe(in.Vars.Getenv("OPENROUTER_API_KEY"), endpoint)
	return EmbeddingsReport{
		EmbeddingsState: state,
		CacheDir:        in.CacheDir,
		CachedVectors:   cached,
		Sources: EmbeddingsSources{
			Key:      string(in.Vars.Source("OPENROUTER_API_KEY")),
			Endpoint: string(in.Vars.Source("OPENRECORD_EMBEDDINGS_ENDPOINT")),
		},
	}, nil
}
