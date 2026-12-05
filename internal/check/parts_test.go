package check

import (
	"reflect"
	"testing"
)

func TestPartsSplitsADecisionIntoItsSections(t *testing.T) {
	body := "## Context\n\nWhy a choice was needed.\n\n## Decision\n\nThe choice.\nMore of it.\n\n" +
		"## Alternatives\n\nThe other one.\n\n## Consequences\n\nThe cost.\n"

	got := Parts(body)

	want := []Part{
		{Section: "Context", Line: 1, Text: "## Context\n\nWhy a choice was needed."},
		{Section: "Decision", Line: 5, Text: "## Decision\n\nThe choice.\nMore of it."},
		{Section: "Alternatives", Line: 10, Text: "## Alternatives\n\nThe other one."},
		{Section: "Consequences", Line: 14, Text: "## Consequences\n\nThe cost."},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Parts:\n got  %#v\n want %#v", got, want)
	}
}

func TestPartsGivesEachScenarioItsOwnPartAndAnchor(t *testing.T) {
	body := "## Purpose\n\nWhat it is for.\n\n## Scenarios\n\n" +
		"### Scenario: Card declined\n\n- **GIVEN** a cart\n- **WHEN** paying\n- **THEN** refused\n\n" +
		"### Scenario: Paid twice\n\n- **GIVEN** a paid cart\n- **WHEN** paying again\n- **THEN** refused\n\n" +
		"## Main flow\n\n1. Pay.\n"

	got := Parts(body)

	want := []Part{
		{Section: "Purpose", Line: 1, Text: "## Purpose\n\nWhat it is for."},
		{
			Section: "Scenarios", Scenario: "Card declined", Anchor: "card-declined", Line: 7,
			Text: "### Scenario: Card declined\n\n- **GIVEN** a cart\n- **WHEN** paying\n- **THEN** refused",
		},
		{
			Section: "Scenarios", Scenario: "Paid twice", Anchor: "paid-twice", Line: 13,
			Text: "### Scenario: Paid twice\n\n- **GIVEN** a paid cart\n- **WHEN** paying again\n- **THEN** refused",
		},
		{Section: "Main flow", Line: 19, Text: "## Main flow\n\n1. Pay."},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Parts:\n got  %#v\n want %#v", got, want)
	}
}

func TestPartsKeepsTextBeforeTheFirstScenarioAsItsOwnPart(t *testing.T) {
	body := "## Scenarios\n\nShared setup for every scenario.\n\n### Scenario: One\n\n- **GIVEN** a\n- **WHEN** b\n- **THEN** c\n"

	got := Parts(body)

	want := []Part{
		{Section: "Scenarios", Line: 1, Text: "## Scenarios\n\nShared setup for every scenario."},
		{
			Section: "Scenarios", Scenario: "One", Anchor: "one", Line: 5,
			Text: "### Scenario: One\n\n- **GIVEN** a\n- **WHEN** b\n- **THEN** c",
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Parts:\n got  %#v\n want %#v", got, want)
	}
}

func TestPartsOfAnEmptyBodyIsNothing(t *testing.T) {
	if got := Parts(""); len(got) != 0 {
		t.Fatalf("Parts(\"\") = %#v, want none", got)
	}
}
