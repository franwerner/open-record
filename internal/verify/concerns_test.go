package verify

import (
	"errors"
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/catalogue"
	"github.com/franwerner/open-record/internal/finding"
)

func TestConcernListIsEveryConcernInCatalogueOrderWithoutTopics(t *testing.T) {
	all := catalogue.All()
	list := ConcernList()
	if len(list) != len(all) || len(list) == 0 {
		t.Fatalf("ConcernList = %d entries, catalogue has %d", len(list), len(all))
	}
	for i, summary := range list {
		if summary != (ConcernSummary{ID: all[i].ID, Description: all[i].Description}) {
			t.Errorf("entry %d = %+v, want %s in catalogue order", i, summary, all[i].ID)
		}
	}
}

func TestConcernAnswersAConcernOrOneOfItsTopics(t *testing.T) {
	concern := catalogue.All()[0]

	whole, err := Concern(concern.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := whole.(catalogue.Concern); !ok || got.ID != concern.ID {
		t.Errorf("Concern(%q) = %#v, want the catalogue entry", concern.ID, whole)
	}

	topic := concern.Topics[0]
	one, err := Concern(concern.ID + "/" + topic.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := ConcernTopic{Concern: concern.ID, ID: topic.ID, Summary: topic.Summary}
	if got, ok := one.(ConcernTopic); !ok || got != want {
		t.Errorf("Concern(ID/TOPIC) = %#v, want %#v", one, want)
	}
}

func TestConcernRefusesAnUnknownConcernOrTopicNamingTheValidOnes(t *testing.T) {
	_, err := Concern("no-such-concern")
	var refused finding.Finding
	if !errors.As(err, &refused) || refused.Code != finding.CodeUsage ||
		!strings.Contains(refused.Message, strings.Join(catalogue.IDs(), ", ")) {
		t.Errorf("unknown concern: %v", err)
	}

	concern := catalogue.All()[0]
	_, err = Concern(concern.ID + "/no-such-topic")
	if !errors.As(err, &refused) || refused.Code != finding.CodeUsage ||
		!strings.Contains(refused.Message, concern.Topics[0].ID) {
		t.Errorf("unknown topic: %v", err)
	}
}
