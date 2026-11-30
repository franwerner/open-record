package verify

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/verification"
)

func usageMessage(t *testing.T, err error) string {
	t.Helper()
	var refused finding.Finding
	if !errors.As(err, &refused) || refused.Code != finding.CodeUsage {
		t.Fatalf("want a usage finding, got %v", err)
	}
	return refused.Message
}

func TestVerificationWithNothingIsTheWholeVocabularyAndKeysByGate(t *testing.T) {
	answer, err := Verification(VerificationQuery{})
	if err != nil {
		t.Fatal(err)
	}
	overview, ok := answer.(VerificationOverview)
	if !ok {
		t.Fatalf("answer = %#v, want the overview", answer)
	}
	if !reflect.DeepEqual(overview.Gates, verification.Gates()) ||
		!reflect.DeepEqual(overview.Lands, verification.Lands()) ||
		!reflect.DeepEqual(overview.Classes, verification.Classes()) {
		t.Error("the overview must carry the catalogue's gates, lands and classes")
	}
	if !reflect.DeepEqual(overview.Keys.Quality, verification.KeysForGate(verification.GateQuality)) ||
		len(overview.Keys.Functional) == 0 || len(overview.Keys.Decisions) == 0 {
		t.Errorf("keys by gate = %+v", overview.Keys)
	}
}

func TestVerificationAnswersOneKeyOrOneGate(t *testing.T) {
	key := verification.Keys()[0]
	answer, err := Verification(VerificationQuery{Key: key, HasKey: true})
	if err != nil {
		t.Fatal(err)
	}
	if entry, ok := answer.(verification.Entry); !ok || entry.Key != key {
		t.Errorf("key %q = %#v", key, answer)
	}

	answer, err = Verification(VerificationQuery{Gate: "quality", HasGate: true})
	if err != nil {
		t.Fatal(err)
	}
	gate, ok := answer.(GateKeys)
	if !ok || gate.Gate.ID != verification.GateQuality ||
		!reflect.DeepEqual(gate.Keys, verification.KeysForGate(verification.GateQuality)) {
		t.Errorf("gate quality = %#v", answer)
	}
}

func TestVerificationRefusesAKeyAndAGateTogether(t *testing.T) {
	_, err := Verification(VerificationQuery{Key: "x", HasKey: true, Gate: "nope", HasGate: true})
	if message := usageMessage(t, err); message != "verification takes a key or --gate, not both" {
		t.Errorf("message = %q", message)
	}
}

func TestVerificationRefusesAnUnknownGateOrKeyNamingTheValidOnes(t *testing.T) {
	_, err := Verification(VerificationQuery{Gate: "nope", HasGate: true})
	if message := usageMessage(t, err); !strings.Contains(message, "valid gates: functional, quality, decisions") {
		t.Errorf("unknown gate message = %q", message)
	}

	// A key whose prefix matches no gate lists every key.
	_, err = Verification(VerificationQuery{Key: "zz/no-such-key", HasKey: true})
	if message := usageMessage(t, err); !strings.HasSuffix(message, "valid keys: "+strings.Join(verification.Keys(), ", ")) {
		t.Errorf("unknown key message = %q", message)
	}

	// A bare word reads as a misspelled quality attribute: only gate 2's keys.
	_, err = Verification(VerificationQuery{Key: "nope", HasKey: true})
	quality := strings.Join(verification.KeysForGate(verification.GateQuality), ", ")
	if message := usageMessage(t, err); !strings.HasSuffix(message, "valid keys: "+quality) {
		t.Errorf("misspelled quality key message = %q", message)
	}
}
