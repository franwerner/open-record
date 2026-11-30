package setup

import (
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/projectenv"
	"github.com/franwerner/open-record/internal/store"
)

// qmdSourceKeys are the fixed QMD_* keys `qmd status` always reports a
// source for, even when unset (D12) — a reader can always find a key here
// rather than inferring "not shown" as "unset".
var qmdSourceKeys = []string{
	"QMD_EMBED_MODEL", "QMD_RERANK_MODEL", "QMD_GENERATE_MODEL",
	"QMD_OPENAI_BASE_URL", "QMD_OPENAI_API_KEY", "QMD_RERANK_URL",
	"QMD_RERANK_API_KEY", "QMD_FORCE_CPU", "QMD_LLAMA_GPU",
}

// qmdSources reports the source of every fixed key, plus any other QMD_* key
// either user layer sets — except QMD_CONFIG_DIR, which is pinned and never
// reported as something the project or its environment chose. Read against
// vars before pinning: QMD_CONFIG_DIR only ever shows up here at all if a
// project's own `.env` tried to set it, which is exactly the case this
// exclusion exists for.
func qmdSources(vars projectenv.Vars) map[string]string {
	sources := make(map[string]string, len(qmdSourceKeys))
	for _, key := range qmdSourceKeys {
		sources[key] = string(vars.Source(key))
	}
	for _, entry := range vars.Environ() {
		key := entry
		if equal := strings.IndexByte(entry, '='); equal >= 0 {
			key = entry[:equal]
		}
		if key == "QMD_CONFIG_DIR" || !strings.HasPrefix(key, "QMD_") {
			continue
		}
		if _, exists := sources[key]; exists {
			continue
		}
		if source := vars.Source(key); source != projectenv.SourceUnset {
			sources[key] = string(source)
		}
	}
	return sources
}

// prepareProject resolves this project's own qmd state directory and makes
// it ready, for every qmd command but `qmd index`, which decides itself when
// the directory is destroyed and created (D9).
func prepareProject(q Qmd) (QmdProject, error) {
	project, err := q.Project()
	if err != nil {
		return nil, err
	}
	if err := project.Prepare(); err != nil {
		return nil, finding.Errorf(finding.CodeUsage, "preparing %s: %v", project.Dir(), err)
	}
	return project, nil
}

// missingCollections is needed minus whatever qmd already reports as
// registered.
func missingCollections(needed, registered []string) []string {
	have := make(map[string]bool, len(registered))
	for _, name := range registered {
		have[name] = true
	}
	var missing []string
	for _, name := range needed {
		if !have[name] {
			missing = append(missing, name)
		}
	}
	return missing
}

// collectionDirs maps every derived collection name to the absolute
// directory it indexes — the same coordinates `component add` itself
// creates, resolved the same way search resolves them for a query.
func collectionDirs(q Qmd, repo, project string, components []string) map[string]string {
	dirs := make(map[string]string, len(components)+1)
	for _, component := range components {
		name := q.DecisionsCollection(project, component)
		dirs[name] = (store.Coordinate{Kind: store.Decisions, Segments: []string{component}}).Dir(repo)
	}
	dirs[q.SpecsCollection(project)] = (store.Coordinate{Kind: store.Specs}).Dir(repo)
	return dirs
}
