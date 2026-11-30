package cli

import (
	"strings"

	"github.com/franwerner/open-record/internal/catalogue"
	"github.com/franwerner/open-record/internal/finding"
)

type concernSummary struct {
	ID          string `json:"id"`
	Description string `json:"description"`
}

type concernTopic struct {
	Concern string `json:"concern"`
	ID      string `json:"id"`
	Summary string `json:"summary"`
}

// runConcerns answers from the embedded catalogue, always as JSON:
//
//	concerns                 the id and description of every concern
//	concerns ID              one concern, with its boundaries and topics
//	concerns ID/TOPIC        one topic of one concern
func runConcerns(env Env, args []string) error {
	flags := flagSet("concerns")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	rest := flags.Args()
	if len(rest) > 1 {
		return Errorf(finding.CodeUsage, "concerns takes at most one ID or ID/TOPIC, got %q", rest)
	}

	if len(rest) == 0 {
		// The listing is a menu to pick a folder name from: the topics and
		// boundaries stay out of it, and are one `concerns ID` away.
		summaries := []concernSummary{}
		for _, concern := range catalogue.All() {
			summaries = append(summaries, concernSummary{ID: concern.ID, Description: concern.Description})
		}
		return env.WriteJSON(summaries)
	}

	concernID, topicID, hasTopic := strings.Cut(rest[0], "/")
	concern, ok := catalogue.Lookup(concernID)
	if !ok {
		return Errorf(finding.CodeUsage, "%q is not in the catalogue; the catalogue has %s",
			concernID, strings.Join(catalogue.IDs(), ", "))
	}
	if !hasTopic {
		return env.WriteJSON(concern)
	}

	topic, ok := catalogue.LookupTopic(concern.ID, topicID)
	if !ok {
		ids := make([]string, 0, len(concern.Topics))
		for _, known := range concern.Topics {
			ids = append(ids, known.ID)
		}
		return Errorf(finding.CodeUsage, "%q is not a topic of %s; %s has %s",
			topicID, concern.ID, concern.ID, strings.Join(ids, ", "))
	}
	return env.WriteJSON(concernTopic{Concern: concern.ID, ID: topic.ID, Summary: topic.Summary})
}
