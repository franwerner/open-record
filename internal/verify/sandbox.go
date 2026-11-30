package verify

import (
	"sort"
	"strconv"
	"strings"

	"github.com/franwerner/open-record/internal/check"
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// SandboxFields is what `sandbox add` and `sandbox edit` were given: every
// field a sandbox carries except its id, which is positional and immutable.
// Text fields are raw (trimmed here); ReadyTimeout is the raw text of
// --ready-timeout, "" when not given. A nil list means the flag was not given.
type SandboxFields struct {
	Description                                         string
	Components, Setup, Exercise, Approximates, Observes []string
	Start                                               string
	ReadyHTTP, ReadyLog, ReadyTimeout                   string
	LogsSource, LogsFormat                              string
	Stop                                                string
}

// ParseReadyTimeout turns --ready-timeout's raw text into a whole number of
// seconds. An empty string means "not given" — 0, the signal
// applySandboxDefaults reads as "fill in the default" — and anything else
// has to be a positive integer: zero, a negative number, and anything that
// does not parse as an integer at all (a duration string like "60s"
// included) are all sandbox-ready-timeout-invalid, reported from here
// because this is the one place that still has the flag's raw text to tell
// a deliberate "0" apart from "nothing was given".
func ParseReadyTimeout(raw string) (int, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, nil
	}
	seconds, err := strconv.Atoi(trimmed)
	if err != nil || seconds <= 0 {
		return 0, finding.Errorf(finding.CodeSandboxReadyTimeoutInvalid,
			"--ready-timeout %q is not a positive whole number of seconds", raw)
	}
	return seconds, nil
}

// sandboxFromFields builds a candidate from scratch — `sandbox add`'s use,
// where every field not given stays at its zero value and Validate catches
// whatever is missing.
func sandboxFromFields(id string, fields SandboxFields) (store.Sandbox, error) {
	timeout, err := ParseReadyTimeout(fields.ReadyTimeout)
	if err != nil {
		return store.Sandbox{}, err
	}
	return store.Sandbox{
		ID:          id,
		Description: strings.TrimSpace(fields.Description),
		Components:  fields.Components,
		Setup:       fields.Setup,
		Start:       strings.TrimSpace(fields.Start),
		Ready: store.Ready{
			Http:    strings.TrimSpace(fields.ReadyHTTP),
			Log:     strings.TrimSpace(fields.ReadyLog),
			Timeout: timeout,
		},
		Exercise:     fields.Exercise,
		Approximates: fields.Approximates,
		Observes:     fields.Observes,
		Logs: store.Logs{
			Source: strings.TrimSpace(fields.LogsSource),
			Format: strings.TrimSpace(fields.LogsFormat),
		},
		Stop: strings.TrimSpace(fields.Stop),
	}, nil
}

// applySandboxEdit replaces whatever `sandbox edit` was given, on top of an
// existing entry — the same principle `actor edit` already follows: a flag
// left out keeps the existing value, a repeatable flag given at all (one or
// more times) replaces the whole list, never appends to it. `--ready-http`
// and `--ready-log` are the one pair handled together: giving either one
// replaces the whole ready condition, clearing the other side, so switching
// from one to the other never has to fight the "exactly one" rule above.
func applySandboxEdit(item store.Sandbox, fields SandboxFields) (store.Sandbox, error) {
	if v := strings.TrimSpace(fields.Description); v != "" {
		item.Description = v
	}
	if len(fields.Components) > 0 {
		item.Components = fields.Components
	}
	if len(fields.Setup) > 0 {
		item.Setup = fields.Setup
	}
	if v := strings.TrimSpace(fields.Start); v != "" {
		item.Start = v
	}
	switch {
	case strings.TrimSpace(fields.ReadyHTTP) != "":
		item.Ready.Http = strings.TrimSpace(fields.ReadyHTTP)
		item.Ready.Log = ""
	case strings.TrimSpace(fields.ReadyLog) != "":
		item.Ready.Log = strings.TrimSpace(fields.ReadyLog)
		item.Ready.Http = ""
	}
	if timeout, err := ParseReadyTimeout(fields.ReadyTimeout); err != nil {
		return store.Sandbox{}, err
	} else if timeout != 0 {
		item.Ready.Timeout = timeout
	}
	if len(fields.Exercise) > 0 {
		item.Exercise = fields.Exercise
	}
	if len(fields.Approximates) > 0 {
		item.Approximates = fields.Approximates
	}
	if len(fields.Observes) > 0 {
		item.Observes = fields.Observes
	}
	if v := strings.TrimSpace(fields.LogsSource); v != "" {
		item.Logs.Source = v
	}
	if v := strings.TrimSpace(fields.LogsFormat); v != "" {
		item.Logs.Format = v
	}
	if v := strings.TrimSpace(fields.Stop); v != "" {
		item.Stop = v
	}
	return item, nil
}

// applySandboxDefaults fills in ready.timeout and logs.format with their
// documented default when the person left them empty, so sandbox.json
// always states what applies rather than relying on a reader to know the
// default (see docs/reference/cli-verify.md#sandbox). It touches nothing the person actually
// set, and nothing when the field it would default does not apply at all —
// a ready.timeout default is pointless with no ready.http/ready.log, and a
// well-formed sandbox always has a logs.source once it validates.
func applySandboxDefaults(item store.Sandbox) store.Sandbox {
	if (item.Ready.Http != "" || item.Ready.Log != "") && item.Ready.Timeout == 0 {
		item.Ready.Timeout = store.DefaultReadyTimeout
	}
	if item.Logs.Source != "" && item.Logs.Format == "" {
		item.Logs.Format = store.DefaultLogsFormat
	}
	return item
}

// validateSandbox runs the same validation check.Store runs over every
// entry already in sandbox.json, once more here before one is ever
// written: the structural rules (Sandboxes.Validate, against a one-entry
// set so nothing else in the file is re-checked) plus the repository-aware
// ones (check.SandboxEntry) — a missing description, an ambiguous ready, an
// undeclared component, a broken approximates or observes all refuse the
// write rather than landing and waiting for the next `validate` to notice.
func validateSandbox(repo string, item store.Sandbox) error {
	candidate := store.Sandboxes{Sandboxes: []store.Sandbox{item}}
	if findings := candidate.Validate(); len(findings) > 0 {
		return findings[0]
	}
	if findings := check.SandboxEntry(repo, item, store.SandboxFile); len(findings) > 0 {
		return findings[0]
	}
	return nil
}

// AddSandbox declares a new sandbox id from fields, with its defaults filled
// in, and returns what was written.
func AddSandbox(repo, id string, fields SandboxFields) (store.Sandbox, error) {
	set, err := store.LoadSandboxes(repo)
	if err != nil && !store.IsSandboxesUndeclared(err) {
		return store.Sandbox{}, err
	}
	// Same principle as check add / actor add / component add: a
	// sandbox.json that exists is checked before anything else touches
	// it, so writing over a hand-edit never launders it into a hash that
	// matches again. A genuinely undeclared store has no file yet, so
	// there is nothing to have tampered with.
	if err == nil {
		if findings := store.VerifySandboxes(repo, set); len(findings) > 0 {
			return store.Sandbox{}, findings[0]
		}
	}
	if set.Has(id) {
		return store.Sandbox{}, finding.Errorf(finding.CodeUsage,
			"%q is already declared; edit it with `openrecord sandbox edit` or remove it first", id)
	}

	item, err := sandboxFromFields(id, fields)
	if err != nil {
		return store.Sandbox{}, err
	}
	item = applySandboxDefaults(item)
	if err := validateSandbox(repo, item); err != nil {
		return store.Sandbox{}, err
	}

	set.Sandboxes = append(set.Sandboxes, item)
	if err := set.Save(repo); err != nil {
		return store.Sandbox{}, finding.Errorf(finding.CodeUsage, "write %s: %v", store.SandboxFile, err)
	}
	return item, nil
}

// EditSandbox replaces the fields given on the declared sandbox id and
// returns what was written.
func EditSandbox(repo, id string, fields SandboxFields) (store.Sandbox, error) {
	set, err := store.LoadSandboxes(repo)
	if err != nil {
		return store.Sandbox{}, err
	}
	if findings := store.VerifySandboxes(repo, set); len(findings) > 0 {
		return store.Sandbox{}, findings[0]
	}

	index := -1
	for position, candidate := range set.Sandboxes {
		if strings.EqualFold(candidate.ID, id) {
			index = position
			break
		}
	}
	if index < 0 {
		return store.Sandbox{}, finding.Errorf(finding.CodeUsage, "%q is not declared", id)
	}

	item, err := applySandboxEdit(set.Sandboxes[index], fields)
	if err != nil {
		return store.Sandbox{}, err
	}
	item = applySandboxDefaults(item)
	if err := validateSandbox(repo, item); err != nil {
		return store.Sandbox{}, err
	}

	set.Sandboxes[index] = item
	if err := set.Save(repo); err != nil {
		return store.Sandbox{}, finding.Errorf(finding.CodeUsage, "write %s: %v", store.SandboxFile, err)
	}
	return item, nil
}

// RemoveSandbox removes the declared sandbox id, refusing while a check
// still needs it.
func RemoveSandbox(repo, id string) error {
	set, err := store.LoadSandboxes(repo)
	if err != nil {
		return err
	}
	if findings := store.VerifySandboxes(repo, set); len(findings) > 0 {
		return findings[0]
	}
	if !set.Has(id) {
		return finding.Errorf(finding.CodeUsage, "%q is not declared", id)
	}

	// Deleting a sandbox a check still needs would leave that check
	// pointing nowhere the next time anything resolves `needs` — the same
	// principle actor remove/component remove already follow for what
	// still references them.
	held, err := sandboxNeededBy(repo, id)
	if err != nil {
		return err
	}
	if len(held) > 0 {
		return finding.Errorf(finding.CodeUsage,
			"%q is still needed by %d check(s) and was not removed: %s", id, len(held), strings.Join(held, ", "))
	}

	kept := make([]store.Sandbox, 0, len(set.Sandboxes))
	for _, item := range set.Sandboxes {
		if !strings.EqualFold(item.ID, id) {
			kept = append(kept, item)
		}
	}
	set.Sandboxes = kept
	if err := set.Save(repo); err != nil {
		return finding.Errorf(finding.CodeUsage, "write %s: %v", store.SandboxFile, err)
	}
	return nil
}

// sandboxNeededBy lists every check's id whose `needs` names id, sorted. An
// undeclared checks.json holds nothing by definition, so it is read the
// same benign way LoadChecks already treats it everywhere else.
func sandboxNeededBy(repo, id string) ([]string, error) {
	checks, err := store.LoadChecks(repo)
	if err != nil {
		if store.IsChecksUndeclared(err) {
			return nil, nil
		}
		return nil, err
	}
	var held []string
	for _, item := range checks.Checks {
		if strings.EqualFold(item.Needs, id) {
			held = append(held, item.ID)
		}
	}
	sort.Strings(held)
	return held, nil
}
