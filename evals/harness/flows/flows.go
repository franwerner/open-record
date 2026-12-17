// Package flows holds the flows a case file may name: the code that turns a case's input into an answer
// (evals/README.md#the-flows).
package flows

import (
	"fmt"
	"sort"
	"strings"

	"github.com/franwerner/open-record/evals/harness"
)

// all are the flows a case file may name.
var all = map[string]harness.Flow{
	"draft-review":  draftReview{},
	"impact-review": impactReview{},
}

// Get returns the flow a case file names.
func Get(name string) (harness.Flow, error) {
	if f, ok := all[name]; ok {
		return f, nil
	}
	names := make([]string, 0, len(all))
	for n := range all {
		names = append(names, n)
	}
	sort.Strings(names)
	return nil, fmt.Errorf("no flow %s: one of %s", name, strings.Join(names, ", "))
}

// File is the source file of a flow, for a case's fingerprint.
func File(name string) string {
	return strings.ReplaceAll(name, "-", "_") + ".go"
}
