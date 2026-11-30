package verification_test

import (
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/catalogue"
	"github.com/franwerner/open-record/internal/verification"
)

// The two catalogues are joined by a key: a decision's verification entry is
// keyed `<concern>/<topic>`, the same topic the concerns catalogue lists. An
// entry for a topic that does not exist, or a topic with no entry, leaves an
// agent who walks from one catalogue to the other with nothing to read.
func TestDecisionKeysMatchTheConcernsTopicsBothWays(t *testing.T) {
	keyed := map[string]bool{}
	for _, key := range verification.KeysForGate(verification.GateDecisions) {
		keyed[key] = true
		concern, topic, ok := strings.Cut(key, "/")
		if !ok {
			t.Errorf("decision key %q is not <concern>/<topic>", key)
			continue
		}
		if _, found := catalogue.LookupTopic(concern, topic); !found {
			t.Errorf("verification has %q, which is not a topic in the concerns catalogue", key)
		}
	}

	for _, concern := range catalogue.All() {
		for _, topic := range concern.Topics {
			key := concern.ID + "/" + topic.ID
			if !keyed[key] {
				t.Errorf("concerns topic %q has no decisions entry in the verification catalogue", key)
			}
		}
	}
}
