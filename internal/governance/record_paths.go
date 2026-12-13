package governance

import (
	"encoding/json"
	"sort"
	"strings"
)

// recordPaths is every record path an impact output names, sorted: the
// scope a ranked impact (ImpactFilesRanked) hands the search core.
func recordPaths(out Output) ([]string, error) {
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
