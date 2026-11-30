package cli

import (
	"testing"

	"github.com/franwerner/open-record/internal/catalogue"
)

// level add fills a concern's index from the catalogue: the description is the
// concern's own, verbatim, and the title is derived from its id.
func TestLevelAddFillsTheConcernFromTheCatalogue(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")

	out := decode[map[string]any](t, mustRun(t, repo, "level", "add", "decisions/api/data-lifecycle"))
	concern, _ := catalogue.Lookup("data-lifecycle")
	if out["source"] != "catalogue" {
		t.Errorf("source = %v, want catalogue", out["source"])
	}
	if out["description"] != concern.Description {
		t.Errorf("description = %q, want the catalogue's %q", out["description"], concern.Description)
	}
	if out["title"] != "Data lifecycle" {
		t.Errorf("title = %q, want %q", out["title"], "Data lifecycle")
	}
}
