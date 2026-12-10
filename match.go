package via

import (
	"sort"
	"strings"
)

// uniquePrefix finds the unique item whose name matches prefix.
// Exact match wins; then unique prefix match. Case-insensitive.
// Returns (name, nil) if matched, ("", nil) if no match,
// or ("", error) if ambiguous.
func uniquePrefix(items []string, prefix, kind string) (string, error) {
	prefix = strings.ToLower(prefix)
	for _, item := range items {
		if strings.ToLower(item) == prefix {
			return item, nil
		}
	}
	var matches []string
	for _, item := range items {
		if strings.HasPrefix(strings.ToLower(item), prefix) {
			matches = append(matches, item)
		}
	}
	switch len(matches) {
	case 0:
		return "", nil
	case 1:
		return matches[0], nil
	default:
		sort.Strings(matches)
		return "", ErrAmbiguous(kind, prefix, matches...)
	}
}
