package workflow

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func good() string {
	var b strings.Builder
	for i, s := range Sections {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString("## " + s + "\n\nSomething.\n")
	}
	return b.String()
}

func TestAPersonsFileHasTheFiveSections(t *testing.T) {
	if p := PersonProblems("# Marta\n\n" + good()); len(p) != 0 {
		t.Errorf("%v", p)
	}
	if p := PersonProblems(strings.Replace(good(), "## How they talk", "## Tone", 1)); len(p) == 0 || !strings.Contains(p[0], "the sections must be, in order") {
		t.Errorf("%v", p)
	}
	p := PersonProblems(strings.Replace(good(), "## What they want\n\nSomething.\n", "## What they want\n\n", 1))
	if len(p) == 0 || !regexp.MustCompile(`line \d+: ## What they want is empty`).MatchString(p[0]) {
		t.Errorf("%v", p)
	}
}

func TestAPersonNeverUsesOpenrecordsVocabulary(t *testing.T) {
	p := PersonProblems(strings.Replace(good(), "Something.\n\n## What they want", "She keeps a record of it.\n\n## What they want", 1))
	if len(p) != 1 || !strings.Contains(p[0], `line 3: "record" is openrecord's vocabulary`) {
		t.Errorf("%v", p)
	}
}

func TestShopsMerchantIsWrittenAsAPerson(t *testing.T) {
	b, err := os.ReadFile(PersonFile("shop/merchant"))
	if err != nil {
		t.Fatal(err)
	}
	if p := PersonProblems(string(b)); len(p) != 0 {
		t.Errorf("%v", p)
	}
}

func TestTheJudgeOfThePersonReadsTheWholeConversation(t *testing.T) {
	m := StayedMaterial("## Who they are\n\nMarta", []Line{
		{Who: "agent", Text: "Should the fee be refunded on returns: A yes, B no?"},
		{Who: "person", Text: "Yes to A."},
	})
	if !strings.Contains(m, "THE PERSON'S DESCRIPTION\n## Who they are") ||
		!strings.Contains(m, "ASSISTANT: Should the fee be refunded on returns: A yes, B no?\n\nPERSON: Yes to A.") {
		t.Errorf("%s", m)
	}
}
