package catalogue

import (
	"encoding/json"
	"strings"
	"testing"
)

// The catalogue ships ten concerns and sixty topics. Asserting the counts is
// what makes an accidental edit to concerns.json fail here rather than silently
// leave a level without a default description.
const (
	shippedConcerns = 10
	shippedTopics   = 60
)

func TestCatalogueLoadsTenConcernsAndSixtyTopics(t *testing.T) {
	ids := IDs()
	if len(ids) != shippedConcerns {
		t.Fatalf("loaded %d concerns (%v), want %d", len(ids), ids, shippedConcerns)
	}
	total := 0
	for _, id := range ids {
		concern, ok := Lookup(id)
		if !ok {
			t.Fatalf("%q listed but not found", id)
		}
		total += len(concern.Topics)
	}
	if total != shippedTopics {
		t.Errorf("counted %d topics, want %d", total, shippedTopics)
	}
}

// The schema: every concern has an id and a description, every topic has an
// id and a summary, concern ids are unique, and topic ids are unique within
// their concern. Read from the raw embedded bytes, so a duplicate the loader
// would silently collapse into one map entry still fails here.
func TestCatalogueSchema(t *testing.T) {
	var concerns []Concern
	if err := json.Unmarshal(raw, &concerns); err != nil {
		t.Fatalf("concerns.json does not decode: %v", err)
	}
	seen := map[string]bool{}
	for index, concern := range concerns {
		if strings.TrimSpace(concern.ID) == "" {
			t.Errorf("concern %d has no id", index)
		}
		if strings.TrimSpace(concern.Description) == "" {
			t.Errorf("%q has no description", concern.ID)
		}
		if concern.ID != strings.ToLower(concern.ID) || strings.ContainsAny(concern.ID, " /") {
			t.Errorf("%q is not a lowercase single-segment id", concern.ID)
		}
		if seen[concern.ID] {
			t.Errorf("concern %q appears twice", concern.ID)
		}
		seen[concern.ID] = true
		if len(concern.Topics) == 0 {
			t.Errorf("%q has no topics", concern.ID)
		}
		for _, boundary := range concern.Boundaries {
			if strings.TrimSpace(boundary) == "" {
				t.Errorf("%q has an empty boundary", concern.ID)
			}
		}
		topics := map[string]bool{}
		for _, topic := range concern.Topics {
			if strings.TrimSpace(topic.ID) == "" || strings.TrimSpace(topic.Summary) == "" {
				t.Errorf("%q has a topic with an empty id or summary: %+v", concern.ID, topic)
			}
			if topics[topic.ID] {
				t.Errorf("%q lists topic %q twice", concern.ID, topic.ID)
			}
			topics[topic.ID] = true
		}
	}
}

func TestBoundariesAreCarriedWithoutItalics(t *testing.T) {
	concern, _ := Lookup("data-lifecycle")
	if len(concern.Boundaries) != 1 {
		t.Fatalf("data-lifecycle has %d boundaries, want 1", len(concern.Boundaries))
	}
	boundary := concern.Boundaries[0]
	if !strings.HasPrefix(boundary, "Not here: how data is shaped and read") || strings.HasPrefix(boundary, "*") || strings.HasSuffix(boundary, "*") {
		t.Errorf("boundary not carried as plain text: %q", boundary)
	}
}

func TestLookupIsForgivingAboutCase(t *testing.T) {
	if _, found := Lookup("Structure"); !found {
		t.Error("Lookup did not fold case")
	}
}

func TestUnknownNameIsNotAnError(t *testing.T) {
	// A name the catalogue does not have is not a problem — the project invents
	// it, and the caller asks for a title and description instead.
	if _, found := Lookup("our-own-thing"); found {
		t.Error("an invented name was found in the catalogue")
	}
}

func TestLookupTopic(t *testing.T) {
	topic, ok := LookupTopic("runtime", "caching")
	if !ok {
		t.Fatal("runtime/caching not found")
	}
	if topic.ID != "caching" || !strings.HasPrefix(topic.Summary, "What is cached, where it lives") {
		t.Errorf("unexpected topic: %+v", topic)
	}
	if _, ok := LookupTopic("runtime", "nonsense"); ok {
		t.Error("an unknown topic was found")
	}
	if _, ok := LookupTopic("nonsense", "caching"); ok {
		t.Error("a topic under an unknown concern was found")
	}
}

func TestTitleIsDerivedFromTheID(t *testing.T) {
	concern, _ := Lookup("data-lifecycle")
	if concern.Title() != "Data lifecycle" {
		t.Errorf("Title() = %q, want %q", concern.Title(), "Data lifecycle")
	}
}

func TestQualityConcernIsGone(t *testing.T) {
	if _, found := Lookup("quality"); found {
		t.Error("the quality concern is still in the catalogue; it was supposed to be dissolved")
	}
}

func TestPerformanceTopicIsRetired(t *testing.T) {
	for _, id := range IDs() {
		if _, found := LookupTopic(id, "nfr-performance"); found {
			t.Errorf("nfr-performance is still listed, under %q — it was supposed to be retired, not moved", id)
		}
	}
}

func TestNewAndMovedTopicsArePresent(t *testing.T) {
	want := map[string][]string{
		"structure": {
			"code-health", "language-and-runtime", "dependency-policy",
			"shared-code", "code-generation",
		},
		"domain-logic": {"i18n-l10n"},                   // moved from quality
		"runtime":      {"state-management", "scaling"}, // scaling moved from quality
		"data":         {"data-stores", "tenancy"},
		"security":     {"data-protection"},
		"delivery":     {"build", "release", "environments"},
	}
	for concern, topics := range want {
		for _, topic := range topics {
			if _, found := LookupTopic(concern, topic); !found {
				t.Errorf("%q is missing under %q", topic, concern)
			}
		}
	}
}
