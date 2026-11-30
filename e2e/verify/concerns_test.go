package verify

import (
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

// The shapes `openrecord concerns` promises — declared here rather than
// imported, for the same reason every other shape in this package is: a test
// that shares the producer's struct cannot notice a field being renamed.
type concernListing struct {
	ID          string `json:"id"`
	Description string `json:"description"`
}

type concernTopic struct {
	ID      string `json:"id"`
	Summary string `json:"summary"`
}

type concernEntry struct {
	ID          string         `json:"id"`
	Description string         `json:"description"`
	Boundaries  []string       `json:"boundaries"`
	Topics      []concernTopic `json:"topics"`
}

type concernTopicEntry struct {
	Concern string `json:"concern"`
	ID      string `json:"id"`
	Summary string `json:"summary"`
}

// The catalogue revision (task 07) dissolved the `quality` concern: its
// performance topic was retired, and its other two topics moved elsewhere.
func TestConcernsListsTenWithoutQuality(t *testing.T) {
	repo := harness.Project(t)
	code, stdout, stderr := harness.Run(t, repo, "concerns")
	if code != 0 {
		t.Fatalf("`openrecord concerns` exited %d: %s", code, stderr)
	}

	listing := harness.Decode[[]concernListing](t, stdout)
	if len(listing) != 10 {
		t.Fatalf("`openrecord concerns` returned %d entries, want 10", len(listing))
	}
	for _, concern := range listing {
		if concern.ID == "quality" {
			t.Error("`openrecord concerns` still lists a quality concern")
		}
		if concern.Description == "" {
			t.Errorf("%q has an empty description", concern.ID)
		}
	}
	// The listing is a menu to pick from: the topics stay out of it.
	if strings.Contains(stdout, `"topics"`) || strings.Contains(stdout, `"boundaries"`) {
		t.Errorf("the listing carries more than id and description: %s", stdout)
	}
}

func TestConcernsCountsSixtyTopicsWithoutPerformance(t *testing.T) {
	repo := harness.Project(t)
	total := 0
	for _, listed := range harness.Decode[[]concernListing](t, harness.MustRun(t, repo, "concerns")) {
		concern := harness.Decode[concernEntry](t, harness.MustRun(t, repo, "concerns", listed.ID))
		total += len(concern.Topics)
		for _, topic := range concern.Topics {
			if topic.ID == "nfr-performance" {
				t.Errorf("the retired nfr-performance topic is still listed under %q", listed.ID)
			}
		}
	}
	if total != 60 {
		t.Errorf("counted %d topics across the concerns, want 60", total)
	}
}

func TestConcernsShowsOneConcern(t *testing.T) {
	repo := harness.Project(t)
	code, stdout, stderr := harness.Run(t, repo, "concerns", "data-lifecycle")
	if code != 0 {
		t.Fatalf("exited %d: %s", code, stderr)
	}
	concern := harness.Decode[concernEntry](t, stdout)
	if concern.ID != "data-lifecycle" || concern.Description == "" {
		t.Errorf("unexpected concern: %+v", concern)
	}
	if len(concern.Boundaries) != 1 || !strings.HasPrefix(concern.Boundaries[0], "Not here:") {
		t.Errorf("boundaries = %q, want the one Not-here line", concern.Boundaries)
	}
	ids := []string{}
	for _, topic := range concern.Topics {
		ids = append(ids, topic.ID)
		if topic.Summary == "" {
			t.Errorf("topic %q has no summary", topic.ID)
		}
	}
	if strings.Join(ids, ",") != "retention,deletion,backup-and-restore,archival" {
		t.Errorf("topics = %v", ids)
	}
}

func TestConcernsShowsOneTopic(t *testing.T) {
	repo := harness.Project(t)
	code, stdout, stderr := harness.Run(t, repo, "concerns", "runtime/caching")
	if code != 0 {
		t.Fatalf("exited %d: %s", code, stderr)
	}
	topic := harness.Decode[concernTopicEntry](t, stdout)
	if topic.Concern != "runtime" || topic.ID != "caching" {
		t.Errorf("unexpected topic: %+v", topic)
	}
	if !strings.HasPrefix(topic.Summary, "What is cached, where it lives") {
		t.Errorf("summary = %q", topic.Summary)
	}
}

func TestConcernsRefusesAnUnknownConcern(t *testing.T) {
	repo := harness.Project(t)
	code, stdout, stderr := harness.Run(t, repo, "concerns", "quality")
	if code != 1 || !strings.Contains(stderr, `"code": "usage"`) {
		t.Fatalf("exited %d, want 1 with a usage finding\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
	for _, want := range []string{"quality", "structure", "delivery"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr does not mention %q: %s", want, stderr)
		}
	}
}

func TestConcernsRefusesAnUnknownTopic(t *testing.T) {
	repo := harness.Project(t)
	code, stdout, stderr := harness.Run(t, repo, "concerns", "runtime/nfr-performance")
	if code != 1 || !strings.Contains(stderr, `"code": "usage"`) {
		t.Fatalf("exited %d, want 1 with a usage finding\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
	for _, want := range []string{"nfr-performance", "caching", "scaling"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr does not list %q: %s", want, stderr)
		}
	}
}

func TestConcernsRefusesTwoArguments(t *testing.T) {
	repo := harness.Project(t)
	if code, _, stderr := harness.Run(t, repo, "concerns", "runtime", "data"); code != 1 || !strings.Contains(stderr, `"code": "usage"`) {
		t.Fatalf("exited %d, want 1 with a usage finding: %s", code, stderr)
	}
}

// A project is never broken by the catalogue dropping a name: it can still
// file records under a concern of its own choosing — `quality`, the name the
// catalogue used to ship and no longer does — as long as it supplies the
// title and description the catalogue would otherwise have defaulted.
func TestProjectCanStillUseItsOwnQualityConcern(t *testing.T) {
	repo := harness.Project(t)

	harness.MustRun(t, repo, "level", "add", "decisions/api/quality",
		"--title", "Quality",
		"--description", "This project's own quality-attribute decisions.")

	code, stdout, stderr := harness.Run(t, repo, "validate", "--for", "decisions/api/quality")
	if code != 0 {
		t.Fatalf("validate exited %d over a project-invented quality concern\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
	report := harness.Decode[harness.ValidateReport](t, stdout)
	if len(report.Findings) != 0 {
		t.Errorf("expected a clean validate over the new quality level, got %v", report.Findings)
	}

	full := harness.MustRun(t, repo, "validate")
	fullReport := harness.Decode[harness.ValidateReport](t, full)
	for _, finding := range fullReport.Findings {
		if strings.Contains(finding.Path, "decisions/api/quality") {
			t.Errorf("whole-store validate flagged the project's own quality level: %+v", finding)
		}
	}
}

// Output is always JSON now, so the old --json flag is gone and refused.
func TestConcernsRefusesTheRemovedJSONFlag(t *testing.T) {
	repo := harness.Project(t)
	if code, _, stderr := harness.Run(t, repo, "concerns", "--json"); code != 1 || !strings.Contains(stderr, `"code": "usage"`) {
		t.Fatalf("exited %d, want 1 with a usage finding: %s", code, stderr)
	}
}
