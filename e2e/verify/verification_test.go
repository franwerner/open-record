package verify

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

type verificationOverview struct {
	Gates []struct {
		ID      string `json:"id"`
		Title   string `json:"title"`
		KeyedBy string `json:"keyed_by"`
		Note    string `json:"note"`
	} `json:"gates"`
	Lands []struct {
		ID             string `json:"id"`
		Means          string `json:"means"`
		ChecksRegistry string `json:"checks_registry"`
	} `json:"lands"`
	Classes []struct {
		ID           string `json:"id"`
		Means        string `json:"means"`
		AssignedWhen string `json:"assigned_when"`
	} `json:"classes"`
	Keys map[string][]string `json:"keys"`
}

type verificationEntry struct {
	Key           string   `json:"key"`
	Gate          string   `json:"gate"`
	Question      *string  `json:"question"`
	BindsTo       string   `json:"binds_to"`
	RecordMustSay string   `json:"record_must_say"`
	Mechanism     string   `json:"mechanism"`
	Lands         string   `json:"lands"`
	Class         string   `json:"class"`
	Examples      []string `json:"examples"`
}

func decodeJSON(t *testing.T, stdout string, into any) {
	t.Helper()
	if err := json.Unmarshal([]byte(stdout), into); err != nil {
		t.Fatalf("stdout is not the expected JSON: %v\n%s", err, stdout)
	}
}

// With no argument the command prints the vocabulary — gates, landings and
// classes, each with its meaning — and every key grouped by gate.
func TestVerificationPrintsVocabularyAndKeysByGate(t *testing.T) {
	repo := harness.Project(t)
	var overview verificationOverview
	decodeJSON(t, harness.MustRun(t, repo, "verification"), &overview)

	ids := func(n int, id func(int) string) []string {
		out := []string{}
		for i := 0; i < n; i++ {
			out = append(out, id(i))
		}
		return out
	}
	gates := ids(len(overview.Gates), func(i int) string { return overview.Gates[i].ID })
	if strings.Join(gates, ",") != "functional,quality,decisions" {
		t.Errorf("gates = %v", gates)
	}
	for _, gate := range overview.Gates {
		if gate.Note == "" || gate.KeyedBy == "" {
			t.Errorf("gate %q printed without its note or keyed_by", gate.ID)
		}
	}
	lands := ids(len(overview.Lands), func(i int) string { return overview.Lands[i].ID })
	if strings.Join(lands, ",") != "on-change,pre-merge,pre-release,production,manual" {
		t.Errorf("lands = %v", lands)
	}
	for _, land := range overview.Lands {
		if land.Means == "" || land.ChecksRegistry == "" {
			t.Errorf("land %q printed without its meaning", land.ID)
		}
	}
	classes := ids(len(overview.Classes), func(i int) string { return overview.Classes[i].ID })
	if strings.Join(classes, ",") != "full-check,partial-check+audit,manual-only" {
		t.Errorf("classes = %v", classes)
	}

	counts := map[string]int{"functional": 11, "quality": 16, "decisions": 60}
	for gate, want := range counts {
		if got := len(overview.Keys[gate]); got != want {
			t.Errorf("keys[%q] has %d keys, want %d", gate, got, want)
		}
	}
	if len(overview.Keys) != 3 {
		t.Errorf("keys groups = %d, want 3", len(overview.Keys))
	}
}

// --gate prints that gate, with its note, and only its keys.
func TestVerificationWithAGatePrintsThatGatesKeys(t *testing.T) {
	repo := harness.Project(t)
	var out struct {
		Gate struct {
			ID   string `json:"id"`
			Note string `json:"note"`
		} `json:"gate"`
		Keys []string `json:"keys"`
	}
	decodeJSON(t, harness.MustRun(t, repo, "verification", "--gate", "quality"), &out)
	if out.Gate.ID != "quality" || out.Gate.Note == "" {
		t.Errorf("gate = %+v", out.Gate)
	}
	if len(out.Keys) != 16 || out.Keys[0] != "latency" {
		t.Errorf("keys = %v", out.Keys)
	}
}

// Every key the overview lists resolves to its entry, and every entry carries
// the fields of its gate: a question for gates 1 and 2, none for gate 3.
func TestEveryListedKeyResolvesToAWellFormedEntry(t *testing.T) {
	repo := harness.Project(t)
	var overview verificationOverview
	decodeJSON(t, harness.MustRun(t, repo, "verification"), &overview)

	for gate, keys := range overview.Keys {
		for _, key := range keys {
			var entry verificationEntry
			decodeJSON(t, harness.MustRun(t, repo, "verification", key), &entry)
			if entry.Key != key || entry.Gate != gate {
				t.Errorf("%q printed as key %q gate %q", key, entry.Key, entry.Gate)
			}
			if entry.BindsTo == "" || entry.RecordMustSay == "" || entry.Mechanism == "" ||
				entry.Lands == "" || entry.Class == "" || entry.Examples == nil {
				t.Errorf("%q printed with a missing field: %+v", key, entry)
			}
			if (gate == "decisions") == (entry.Question != nil) {
				t.Errorf("%q (gate %s): question present = %v", key, gate, entry.Question != nil)
			}
		}
	}
}

func TestVerificationWithAKeyPrintsThatEntry(t *testing.T) {
	repo := harness.Project(t)
	var entry verificationEntry
	decodeJSON(t, harness.MustRun(t, repo, "verification", "Security/Rate-Limiting"), &entry)
	want := verificationEntry{
		Key:           "security/rate-limiting",
		Gate:          "decisions",
		BindsTo:       "the decision at `security/rate-limiting`",
		RecordMustSay: "where the limit is applied, and how it is computed",
		Mechanism:     "an integration test of the limit",
		Lands:         "pre-merge",
		Class:         "full-check",
	}
	if entry.Key != want.Key || entry.Gate != want.Gate || entry.Question != nil || entry.BindsTo != want.BindsTo ||
		entry.RecordMustSay != want.RecordMustSay || entry.Mechanism != want.Mechanism ||
		entry.Lands != want.Lands || entry.Class != want.Class || len(entry.Examples) != 0 {
		t.Errorf("got %+v, want %+v", entry, want)
	}
}

// An unknown key is a usage finding (exit 1, like every command-level usage
// error), and the message
// lists the keys of the gate the key was probably meant for.
func TestVerificationWithAnUnknownKeyListsValidKeys(t *testing.T) {
	repo := harness.Project(t)
	code, stdout, stderr := harness.Run(t, repo, "verification", "not-a-real-key")
	if code != harness.ExitFailure || !strings.Contains(stderr, `"code": "usage"`) {
		t.Fatalf("exit %d, want %d with a usage finding; stdout: %s stderr: %s", code, harness.ExitFailure, stdout, stderr)
	}
	if !strings.Contains(stderr, "valid keys") || !strings.Contains(stderr, "latency") {
		t.Errorf("error does not list the gate 2 keys: %s", stderr)
	}
	if strings.Contains(stderr, "security/rate-limiting") {
		t.Errorf("error lists keys of another gate: %s", stderr)
	}
}

func TestVerificationWithAnUnknownGateListsValidGates(t *testing.T) {
	repo := harness.Project(t)
	code, stdout, stderr := harness.Run(t, repo, "verification", "--gate", "speed")
	if code != harness.ExitFailure || !strings.Contains(stderr, `"code": "usage"`) {
		t.Fatalf("exit %d, want %d with a usage finding; stdout: %s stderr: %s", code, harness.ExitFailure, stdout, stderr)
	}
	if !strings.Contains(stderr, "valid gates: functional, quality, decisions") {
		t.Errorf("error does not list the valid gates: %s", stderr)
	}
}

func TestVerificationRejectsAKeyTogetherWithAGate(t *testing.T) {
	repo := harness.Project(t)
	code, _, stderr := harness.Run(t, repo, "verification", "latency", "--gate", "quality")
	if code != harness.ExitFailure || !strings.Contains(stderr, `"code": "usage"`) {
		t.Fatalf("exit %d, want %d with a usage finding: %s", code, harness.ExitFailure, stderr)
	}
	code, _, stderr = harness.Run(t, repo, "verification", "latency", "rule")
	if code != harness.ExitFailure || !strings.Contains(stderr, `"code": "usage"`) {
		t.Fatalf("two keys: exit %d, want %d with a usage finding: %s", code, harness.ExitFailure, stderr)
	}
}
