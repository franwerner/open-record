package harness

type (
	ComplianceBlockJSON struct {
		Kind   string `json:"kind"`
		Record string `json:"record,omitempty"`
		Note   string `json:"note,omitempty"`
	}
	ComplianceBlockedStatusJSON struct {
		Path      string                `json:"path"`
		BlockedBy []ComplianceBlockJSON `json:"blocked_by"`
	}
	ComplianceStatusJSON struct {
		Files         map[string][]string           `json:"files,omitempty"`
		Unknown       []string                      `json:"unknown"`
		Outdated      []string                      `json:"outdated"`
		Blocked       []ComplianceBlockedStatusJSON `json:"blocked"`
		PossiblyStale []string                      `json:"possibly_stale"`
		UpToDate      int                           `json:"up_to_date"`
	}
	// complianceFileEventJSON/complianceFileJSON are the on-disk shape —
	// hyphenated field names, the store's own convention (body-hash,
	// justified-by...), as opposed to the CLI output's underscored one
	// above. See internal/cli/compliance.go's own complianceEventOutput
	// doc comment for why the two differ.
	ComplianceFileEventJSON struct {
		Event        string                `json:"event"`
		BodyHash     string                `json:"body-hash"`
		Date         string                `json:"date"`
		VerifiedWith []string              `json:"verified-with,omitempty"`
		BlockedBy    []ComplianceBlockJSON `json:"blocked-by,omitempty"`
	}
	ComplianceFileJSON struct {
		Version string                    `json:"version"`
		Events  []ComplianceFileEventJSON `json:"events"`
		Hash    string                    `json:"hash"`
	}
)
