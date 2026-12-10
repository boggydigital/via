package via

import (
	"sort"
	"strings"
)

// maxSuggestDistance is the maximum edit distance for a suggestion.
const maxSuggestDistance = 3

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
		return "", ErrMatchAmbiguous(kind, prefix, matches...)
	}
}

// matchSuggestion finds the closest candidate to the token by edit distance.
// Returns "" when no candidate is within the threshold.
func matchSuggestion(token string, candidates []string) string {
	token = strings.ToLower(token)
	best := ""
	bestDistance := maxSuggestDistance + 1
	for _, candidate := range candidates {
		if distance := levenshteinDistance(token, strings.ToLower(candidate)); distance <= maxSuggestDistance && distance < bestDistance {
			best = candidate
			bestDistance = distance
		}
	}
	return best
}

// levenshteinDistance returns the Levenshtein distance between two strings.
func levenshteinDistance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(cur[j-1]+1, prev[j]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}
