// Package flows holds the flows a case's ask step may name: the code that turns an input into an answer,
// with no agent under test (evals/README.md#the-flows).
package flows

import (
	"fmt"
	"sort"
	"strings"

	"github.com/franwerner/open-record/evals/harness"
)

// all are the flows an ask step may name.
var all = map[string]harness.Flow{
	"draft-review":  draftReview{},
	"impact-review": impactReview{},
}

// Get returns the flow an ask step names.
func Get(name string) (harness.Flow, error) {
	if f, ok := all[name]; ok {
		return f, nil
	}
	return nil, fmt.Errorf("no flow %s: one of %s", name, strings.Join(Names(), ", "))
}

// File is the source file of a flow, for a case's fingerprint.
func File(name string) string {
	return strings.ReplaceAll(name, "-", "_") + ".go"
}

// Names lists the flows, sorted.
func Names() []string {
	names := make([]string, 0, len(all))
	for n := range all {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
