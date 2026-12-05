package check

import "strings"

// Part is one unit of a record's body that has a meaning of its own: a `##`
// section, or, inside `## Scenarios`, one `### Scenario:` block. Text before
// the first scenario of `## Scenarios` is a part of its own, with no
// scenario. Line is the 1-based line of the body the part starts at, and Text
// is the part with its heading, trimmed of blank lines around it.
type Part struct {
	Section  string
	Scenario string
	Anchor   string
	Line     int
	Text     string
}

// Parts splits a body into its parts in document order, with the same
// heading and scenario patterns Body validates against, so a part always
// lines up with what validate calls a section or a scenario. A part with no
// text but its heading is kept: the heading alone still says what it is.
// Text before the first `##` heading, which a valid record never has, is
// dropped.
func Parts(body string) []Part {
	lines := strings.Split(body, "\n")
	var parts []Part
	var current *Part
	var buffer []string

	flush := func() {
		if current == nil {
			return
		}
		current.Text = strings.Trim(strings.Join(buffer, "\n"), "\n")
		if strings.TrimSpace(current.Text) != "" {
			parts = append(parts, *current)
		}
		current, buffer = nil, nil
	}

	section := ""
	for index, line := range lines {
		if match := headingPattern.FindStringSubmatch(line); match != nil {
			flush()
			section = match[1]
			current = &Part{Section: section, Line: index + 1}
			buffer = []string{line}
			continue
		}
		if section == "Scenarios" {
			if match := scenarioPattern.FindStringSubmatch(line); match != nil {
				flush()
				name := strings.TrimSpace(match[1])
				current = &Part{Section: section, Scenario: name, Anchor: Slug(name), Line: index + 1}
				buffer = []string{line}
				continue
			}
		}
		if current != nil {
			buffer = append(buffer, line)
		}
	}
	flush()

	// A `## Scenarios` heading followed straight by its first scenario leaves
	// a part that is only the heading; the scenarios carry its meaning.
	kept := parts[:0]
	for _, part := range parts {
		if part.Section == "Scenarios" && part.Scenario == "" && strings.TrimSpace(part.Text) == "## Scenarios" {
			continue
		}
		kept = append(kept, part)
	}
	return kept
}
