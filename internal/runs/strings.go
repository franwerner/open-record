package runs

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

// emptyIfNil turns a nil slice into an empty one, so a list field is always
// a JSON array, never null.
func emptyIfNil(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for index := range a {
		if a[index] != b[index] {
			return false
		}
	}
	return true
}
