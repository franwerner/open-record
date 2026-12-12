package governance

import (
	"encoding/json"
	"sort"
	"strings"

	"github.com/franwerner/open-record/internal/store"
)

// GrantImpact stores an impact query made in a Claude Code session as a
// grant (task 27): its id, what it was asked (input) and every record its
// output named, so the session may read them. The record the query was
// about is never granted — the agent named it itself, and a grant must come
// from what openrecord handed out.
func GrantImpact(main, session, id string, input []string, out Output) error {
	subject := ""
	if ref, ok := out["record"].(RecordRef); ok {
		subject = ref.Path
	}
	records, err := recordPaths(out, subject)
	if err != nil {
		return err
	}
	return store.AddGrant(main, session, store.Grant{ID: id, Source: "impact", Input: input, Records: records})
}

// recordPaths is every record path an impact output names, sorted, except
// subject.
func recordPaths(out Output, subject string) ([]string, error) {
	raw, err := json.Marshal(out)
	if err != nil {
		return nil, err
	}
	var tree any
	if err := json.Unmarshal(raw, &tree); err != nil {
		return nil, err
	}
	found := map[string]bool{}
	collectRecordPaths(tree, found)
	delete(found, subject)
	records := make([]string, 0, len(found))
	for path := range found {
		records = append(records, path)
	}
	sort.Strings(records)
	return records, nil
}

// collectRecordPaths adds every "path" value under node that names a record.
func collectRecordPaths(node any, found map[string]bool) {
	switch value := node.(type) {
	case map[string]any:
		if path, ok := value["path"].(string); ok && isRecordPath(path) {
			found[path] = true
		}
		for _, child := range value {
			collectRecordPaths(child, found)
		}
	case []any:
		for _, child := range value {
			collectRecordPaths(child, found)
		}
	}
}

func isRecordPath(path string) bool {
	return (strings.HasPrefix(path, "decisions/") || strings.HasPrefix(path, "specs/")) && strings.HasSuffix(path, ".md")
}
