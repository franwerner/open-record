package verify

import (
	"strings"

	"github.com/franwerner/open-record/internal/catalogue"
	"github.com/franwerner/open-record/internal/finding"
)

// ConcernSummary is one line of the `concerns` listing: a concern's id and
// description, nothing more.
type ConcernSummary struct {
	ID          string `json:"id"`
	Description string `json:"description"`
}

// ConcernTopic is `concerns ID/TOPIC`: one topic of one concern.
type ConcernTopic struct {
	Concern string `json:"concern"`
	ID      string `json:"id"`
	Summary string `json:"summary"`
}

// ConcernList is `concerns` with no argument. The listing is a menu to pick a
// folder name from: the topics and boundaries stay out of it, and are one
// `concerns ID` away.
func ConcernList() []ConcernSummary {
	summaries := []ConcernSummary{}
	for _, concern := range catalogue.All() {
		summaries = append(summaries, ConcernSummary{ID: concern.ID, Description: concern.Description})
	}
	return summaries
}

// Concern is `concerns ID` and `concerns ID/TOPIC`: the whole catalogue entry
// (a catalogue.Concern) for an ID, or one ConcernTopic for ID/TOPIC. An
// unknown concern or topic is a usage finding naming the valid ones.
func Concern(ref string) (any, error) {
	concernID, topicID, hasTopic := strings.Cut(ref, "/")
	concern, ok := catalogue.Lookup(concernID)
	if !ok {
		return nil, finding.Errorf(finding.CodeUsage, "%q is not in the catalogue; the catalogue has %s",
			concernID, strings.Join(catalogue.IDs(), ", "))
	}
	if !hasTopic {
		return concern, nil
	}

	topic, ok := catalogue.LookupTopic(concern.ID, topicID)
	if !ok {
		ids := make([]string, 0, len(concern.Topics))
		for _, known := range concern.Topics {
			ids = append(ids, known.ID)
		}
		return nil, finding.Errorf(finding.CodeUsage, "%q is not a topic of %s; %s has %s",
			topicID, concern.ID, concern.ID, strings.Join(ids, ", "))
	}
	return ConcernTopic{Concern: concern.ID, ID: topic.ID, Summary: topic.Summary}, nil
}
