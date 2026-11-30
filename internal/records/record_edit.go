package records

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/franwerner/open-record/internal/check"
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// EditInput is `record edit`: the record, the section to replace and its new
// contents, and the fields to replace. ReadBody returns the new contents and
// whether a body was given at all; it is called only once the record itself
// has been found and trusted, where the edit first needs the body, so a body
// source that fails or never ends cannot hide a missing or tampered record.
// A nil ReadBody means no body was given.
type EditInput struct {
	Target   string
	Section  string
	ReadBody func() (body string, given bool, err error)
	Fields   Fields
}

var sectionPattern = regexp.MustCompile(`(?m)^##\s+.+?\s*$`)

// Edit replaces one section and any given fields of an existing record and
// revalidates the whole file. rejected holds the findings that stopped it,
// with Written.Path set; nothing is written then.
func Edit(repo string, in EditInput) (written Written, rejected []finding.Finding, err error) {
	coordinate, slug, err := store.RecordLocation(repo, in.Target)
	if err != nil {
		return Written{}, nil, err
	}
	relative := path.Join(coordinate.String(), slug+".md")
	full := filepath.Join(coordinate.Dir(repo), slug+".md")
	written.Path = relative
	raw, err := os.ReadFile(full)
	if err != nil {
		return Written{}, nil, finding.Errorf(finding.CodeUsage, "read %s: %v", relative, err)
	}
	existing, findings := store.ParseRecord(raw, coordinate.Kind, relative)
	if finding.HasError(findings) {
		return written, check.Sorted(findings), nil
	}
	// Checked here, before anything below touches existing.Body: recomputing
	// BodyHash unconditionally at the end of this function (as it used to)
	// would silently re-stamp a body that was tampered with outside the
	// tool, laundering the tampering into a hash that matches again instead
	// of ever reporting it.
	if existing.BodyHash != "" && store.BodyHash(existing.Body) != existing.BodyHash {
		return written, []finding.Finding{
			finding.Errorf(finding.CodeBodyHashMismatch,
				"%s was changed outside the tool: its body no longer matches its stamped hash; restore it (e.g. from git) rather than editing it further", relative).At(relative),
		}, nil
	}

	var newBody string
	var bodyGiven bool
	if in.ReadBody != nil {
		var err error
		if newBody, bodyGiven, err = in.ReadBody(); err != nil {
			return Written{}, nil, err
		}
	}
	if in.Section != "" {
		if !bodyGiven {
			return Written{}, nil, finding.Errorf(finding.CodeUsage, "--section needs --body or --body-file")
		}
		body, replaceErr := replaceSection(existing.Body, in.Section, newBody)
		if replaceErr != nil {
			return Written{}, nil, replaceErr
		}
		existing.Body = body
	} else if bodyGiven {
		return Written{}, nil, finding.Errorf(finding.CodeUsage, "--body/--body-file needs --section; to replace the whole record use `record write`")
	}

	applyFields(&existing, in.Fields)

	existing.BodyHash = store.BodyHash(existing.Body)
	rendered := store.RenderRecord(existing, coordinate.Kind)
	// Revalidation is over the whole file: a new ## Branches can break an anchor
	// against a ## Main flow it never touched.
	found, err := validateRendered(repo, rendered, coordinate, relative)
	if err != nil {
		return Written{}, nil, err
	}
	if finding.HasError(found) {
		return written, found, nil
	}
	if err := os.WriteFile(full, rendered, 0o644); err != nil { //nolint:gosec // G703: full is a store path ParseCoordinate and the slug rules already confined
		return Written{}, nil, finding.Errorf(finding.CodeUsage, "write %s: %v", relative, err)
	}
	return saved(repo, relative, coordinate, existing.Body, found), nil, nil
}

// applyFields replaces every field given, leaving the rest as they were.
func applyFields(record *store.Record, fields Fields) {
	if fields.Title != "" {
		record.Title = fields.Title
	}
	if fields.Description != "" {
		record.Description = fields.Description
	}
	if fields.Status != "" {
		record.Status = store.Status(fields.Status)
	}
	if len(fields.Components) > 0 {
		record.Components = fields.Components
	}
	if len(fields.Qualifies) > 0 {
		record.Qualifies = fields.Qualifies
	}
	if len(fields.InitiatedBy) > 0 {
		record.InitiatedBy = fields.InitiatedBy
	}
	if len(fields.Serves) > 0 {
		record.Serves = fields.Serves
	}
	if len(fields.DependsOn) > 0 {
		record.DependsOn = fields.DependsOn
	}
}

// replaceSection swaps one `## Heading` block, leaving everything else
// byte-identical: an edit that reformats the file makes its own change
// invisible in the diff.
func replaceSection(body, heading, replacement string) (string, error) {
	heading = strings.TrimSpace(heading)
	if !strings.HasPrefix(heading, "##") {
		heading = "## " + heading
	}

	locations := sectionPattern.FindAllStringIndex(body, -1)
	var matches []int
	for index, location := range locations {
		if strings.TrimSpace(body[location[0]:location[1]]) == heading {
			matches = append(matches, index)
		}
	}
	switch len(matches) {
	case 0:
		return "", finding.Errorf(finding.CodeUsage,
			"%q is not a section of this record; it has %s", heading, strings.Join(headings(body, locations), ", "))
	case 1:
	default:
		// Picking one would be a guess about which the caller meant, and the
		// wrong guess writes a silently wrong record.
		return "", finding.Errorf(finding.CodeUsage, "%q appears %d times in this record", heading, len(matches))
	}

	start := locations[matches[0]][0]
	end := len(body)
	if matches[0]+1 < len(locations) {
		end = locations[matches[0]+1][0]
	}
	block := heading + "\n\n" + strings.Trim(replacement, "\n") + "\n"
	if end < len(body) {
		block += "\n"
	}
	return body[:start] + block + body[end:], nil
}

func headings(body string, locations [][]int) []string {
	found := make([]string, 0, len(locations))
	for _, location := range locations {
		found = append(found, strings.TrimSpace(body[location[0]:location[1]]))
	}
	sort.Strings(found)
	return found
}
