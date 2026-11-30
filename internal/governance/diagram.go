package governance

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/franwerner/open-record/internal/check"
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

var (
	diagramStep       = regexp.MustCompile(`^\s*(\d+)\.\s+(.*\S)\s*$`)
	diagramBranch     = regexp.MustCompile(`^\s*-\s+\*\*\[(\d+)\]\s*(.*?)\*\*\s*(?:→|->)\s*(.*\S)\s*$`)
	diagramTransition = regexp.MustCompile(`^\s*-\s+(.+?)\s*(?:→|->)\s*(.+?)\s*(?:\((.*)\))?\s*$`)
	diagramHeading    = regexp.MustCompile(`(?m)^##\s+(.+?)\s*$`)
	diagramBullet     = regexp.MustCompile(`^\s*[-*]\s`)
)

// Diagram is what `diagram` produces for one spec: the Mermaid source, or —
// when the spec does not hold together — the findings that refuse it,
// sorted, under the spec's canonical path.
type Diagram struct {
	Mermaid  string
	Path     string
	Rejected []finding.Finding
}

// RenderDiagram reads the spec target names and renders it as Mermaid: a
// flowchart for a flow or a process, a state diagram for a lifecycle.
func RenderDiagram(repo, target string) (Diagram, error) {
	coordinate, slug, err := store.RecordLocation(repo, target)
	if err != nil {
		return Diagram{}, err
	}
	if coordinate.Kind != store.Specs {
		return Diagram{}, finding.Errorf(finding.CodeUsage, "only a spec renders as a diagram; %s is a decision", target)
	}
	specType := coordinate.Segments[0]

	relative := path.Join(coordinate.String(), slug+".md")
	raw, err := os.ReadFile(filepath.Join(coordinate.Dir(repo), slug+".md"))
	if err != nil {
		return Diagram{}, finding.Errorf(finding.CodeUsage, "read %s: %v", relative, err)
	}
	record, findings := store.ParseRecord(raw, store.Specs, relative)
	findings = append(findings, check.Body(record.Body, store.Specs, specType, relative, repo)...)
	// A spec that does not hold together produces a diagram that quietly lies,
	// so it fails with the same finding validate would give.
	if finding.HasError(findings) {
		return Diagram{Path: relative, Rejected: check.Sorted(findings)}, nil
	}

	sections := diagramSections(record.Body)
	var mermaid string
	switch specType {
	case "flow":
		mermaid = flowchart(sections["## Main flow"], sections["## Branches"], "")
	case "process":
		mermaid = flowchart(sections["## Main flow"], sections["## Edge cases"], strings.Join(sections["## Trigger"], " "))
	case "lifecycle":
		mermaid = stateDiagram(sections["## States and transitions"])
	default:
		// Silence would read like a bug, so say what is true: an invariant is
		// not a drawing.
		return Diagram{}, finding.Errorf(finding.CodeUsage, "a %s spec has no diagram: an invariant is not a drawing", specType)
	}
	return Diagram{Mermaid: mermaid, Path: relative}, nil
}

// diagramContinuation is a line that continues the one above it: indented, and
// not itself the start of a new item. Prose in a record wraps — every markdown
// file here wraps at about a hundred columns — so a renderer that reads a step
// as one physical line silently cuts most steps in half.
var diagramContinuation = regexp.MustCompile(`^\s+\S`)

func diagramSections(body string) map[string][]string {
	sections := map[string][]string{}
	current := ""
	for _, line := range strings.Split(body, "\n") {
		if match := diagramHeading.FindStringSubmatch(line); match != nil {
			current = "## " + match[1]
			continue
		}
		if current == "" || strings.TrimSpace(line) == "" {
			continue
		}
		// Folded into the previous line rather than kept as its own: what the
		// patterns below match is a whole item, however many lines it took to
		// write. A line that starts an item of its own — a step, a bullet — is
		// never folded, so a nested list is left alone instead of being merged
		// into its parent.
		held := sections[current]
		if len(held) > 0 && diagramContinuation.MatchString(line) &&
			!diagramStep.MatchString(line) && !diagramBullet.MatchString(line) {
			held[len(held)-1] += " " + strings.TrimSpace(line)
			continue
		}
		sections[current] = append(held, line)
	}
	return sections
}

func flowchart(mainFlow, branches []string, trigger string) string {
	var out strings.Builder
	out.WriteString("flowchart TD\n")

	previous := ""
	if trimmed := strings.TrimSpace(trigger); trimmed != "" {
		out.WriteString(fmt.Sprintf("    T([%s])\n", mermaidText(trimmed)))
		previous = "T"
	}

	steps := map[int]string{}
	order := []int{}
	for _, line := range mainFlow {
		match := diagramStep.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		number := atoi(match[1])
		id := fmt.Sprintf("S%d", number)
		steps[number] = id
		order = append(order, number)
		out.WriteString(fmt.Sprintf("    %s[%s]\n", id, mermaidText(match[2])))
	}
	for _, number := range order {
		if previous != "" {
			out.WriteString(fmt.Sprintf("    %s --> %s\n", previous, steps[number]))
		}
		previous = steps[number]
	}

	// A branch is drawn as a labelled edge off the step it is anchored to,
	// rather than as invented control flow: the anchor is the only ordering the
	// prose actually states.
	// Counted over branches, not over lines: the id is what a reader follows
	// between two renders of the same spec, so a line that is not a branch must
	// not consume a number.
	drawn := 0
	for _, line := range branches {
		match := diagramBranch.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		from, known := steps[atoi(match[1])]
		if !known {
			continue
		}
		drawn++
		id := fmt.Sprintf("B%d", drawn)
		out.WriteString(fmt.Sprintf("    %s[%s]\n", id, mermaidText(match[3])))
		out.WriteString(fmt.Sprintf("    %s -->|%s| %s\n", from, mermaidText(strings.TrimSpace(match[2])), id))
	}
	return out.String()
}

func stateDiagram(transitions []string) string {
	var out strings.Builder
	out.WriteString("stateDiagram-v2\n")

	ids := map[string]string{}
	var declared []string
	identify := func(name string) string {
		if id, seen := ids[name]; seen {
			return id
		}
		id := mermaidID(name, len(ids))
		ids[name] = id
		if id != name {
			// mermaidText already quotes. Quoting it again produces `state ""x""`,
			// which mermaid refuses to parse — losing the whole diagram rather
			// than rendering it oddly.
			declared = append(declared, fmt.Sprintf("    state %s as %s\n", mermaidText(name), id))
		}
		return id
	}

	var edges []string
	for _, line := range transitions {
		match := diagramTransition.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		from := identify(strings.TrimSpace(match[1]))
		to := identify(strings.TrimSpace(match[2]))
		edge := fmt.Sprintf("    %s --> %s", from, to)
		if trigger := strings.TrimSpace(match[3]); trigger != "" {
			// A transition label runs to the end of the line, so it is not
			// quoted: quotes here render as part of the label.
			edge += ": " + mermaidEscape(trigger)
		}
		edges = append(edges, edge+"\n")
	}
	for _, line := range declared {
		out.WriteString(line)
	}
	for _, line := range edges {
		out.WriteString(line)
	}
	return out.String()
}

// mermaidText escapes what would break a diagram or, worse, render it wrongly.
// Mermaid reads the HTML entity codes, so the text survives intact.
var mermaidEscapes = strings.NewReplacer(
	`"`, "#quot;",
	"[", "#91;",
	"]", "#93;",
	"{", "#123;",
	"}", "#125;",
	"(", "#40;",
	")", "#41;",
	"<", "#lt;",
	">", "#gt;",
	"|", "#124;",
)

// mermaidEscape escapes without quoting, for the positions where a label runs to
// the end of the line and a quote would be part of it.
func mermaidEscape(value string) string {
	return mermaidEscapes.Replace(strings.TrimSpace(value))
}

// mermaidText is mermaidEscape plus the quotes a bracketed label needs. Callers
// pass its result straight into the diagram — never into another pair of quotes.
func mermaidText(value string) string {
	return `"` + mermaidEscape(value) + `"`
}

// mermaidID turns a state name into an identifier, falling back to a positional
// one when nothing usable survives.
func mermaidID(name string, index int) string {
	var out strings.Builder
	for _, char := range name {
		switch {
		case char >= 'a' && char <= 'z', char >= 'A' && char <= 'Z', char >= '0' && char <= '9':
			out.WriteRune(char)
		case char == ' ', char == '-', char == '_':
			out.WriteRune('_')
		}
	}
	id := strings.Trim(out.String(), "_")
	if id == "" || (id[0] >= '0' && id[0] <= '9') {
		return fmt.Sprintf("s%d", index)
	}
	return id
}

func atoi(value string) int {
	number := 0
	for _, char := range value {
		if char < '0' || char > '9' {
			return number
		}
		number = number*10 + int(char-'0')
	}
	return number
}
