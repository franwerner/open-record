package store

import (
	"testing"

	"github.com/franwerner/open-record/internal/finding"
)

// Task 22: `none` records a run's close with nothing behind it, so it is
// valid only alone.
func TestVerifiedWithNoneGoesAlone(t *testing.T) {
	cases := map[string]struct {
		values []string
		valid  bool
	}{
		"none alone":       {[]string{VerifiedWithNone}, true},
		"none with checks": {[]string{VerifiedWithChecks, VerifiedWithNone}, false},
		"none with audit":  {[]string{VerifiedWithNone, VerifiedWithAudit}, false},
		"checks alone":     {[]string{VerifiedWithChecks}, true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			item := Compliance{Events: []ComplianceEvent{{Event: EventAdopted, BodyHash: "x", Date: "2026-11-29", VerifiedWith: tc.values}}}
			findings := item.Validate("compliance/x.json")
			if tc.valid && len(findings) > 0 {
				t.Errorf("findings = %v, want none", findings)
			}
			if !tc.valid && (len(findings) != 1 || findings[0].Code != finding.CodeComplianceVerifiedWithInvalid) {
				t.Errorf("findings = %v, want exactly one %s", findings, finding.CodeComplianceVerifiedWithInvalid)
			}
		})
	}
}
