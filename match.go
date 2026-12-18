package via

import (
	"sort"
	"strings"
)

// suggestionThreshold returns the max edit distance for a suggestion, scaled by
// token length: short tokens require an exact match or near miss, longer tokens
// tolerate more mistakes.
func suggestionThreshold(token string) int {
	n := len([]rune(token))
	if n <= 3 {
		return 1
	}
	if n <= 6 {
		return 2
	}
	return 3
}

// uniquePrefix finds the unique item whose name matches prefix.
// Exact match wins; then unique prefix match. Case-insensitive.
// In strict mode, exact match only.
// The collapse function maps a matched item to its reported form — nil keeps
// the item as-is. Used to collapse command verbs and aliases to distinct
// commands: a single collapsed match is returned as the match, and the
// ambiguity error lists the distinct collapsed forms.
// Returns (name, nil) if matched, ("", nil) if no match,
// or ("", error) if ambiguous.
func (s *Server) uniquePrefix(items []string, prefix, kind string, collapse func(string) string) (string, error) {

	lower := strings.ToLower(prefix)

	for _, item := range items {
		if strings.ToLower(item) == lower {
			return item, nil
		}
	}

	if s.strict {
		return "", nil
	}

	var matches []string

	for _, item := range items {
		if strings.HasPrefix(strings.ToLower(item), lower) {
			matches = append(matches, item)
		}
	}
	switch len(matches) {
	case 0:
		return "", nil
	case 1:
		return matches[0], nil
	default:
		if collapse != nil {
			seen := make(map[string]bool, len(matches))
			collapsed := make([]string, 0, len(matches))
			for _, m := range matches {
				c := collapse(m)
				if !seen[c] {
					seen[c] = true
					collapsed = append(collapsed, c)
				}
			}
			if len(collapsed) == 1 {
				return collapsed[0], nil
			}
			matches = collapsed
		}
		sort.Strings(matches)
		return "", ErrMatchAmbiguous(kind, prefix, matches...)
	}
}

// matchSuggestion finds the closest candidate to the token by edit distance.
// Returns "" when no candidate is within the threshold.
func matchSuggestion(token string, candidates []string) string {

	token = strings.ToLower(token)

	threshold := suggestionThreshold(token)
	bestDistance := threshold + 1
	var best string

	for _, candidate := range candidates {
		if distance := levenshteinDistance(token, strings.ToLower(candidate)); distance <= threshold && distance < bestDistance {
			best = candidate
			bestDistance = distance
		}
	}

	return best
}

// levenshteinDistance returns the Levenshtein distance between two strings.
// https://en.wikipedia.org/wiki/Levenshtein_distance
func levenshteinDistance(a, b string) int {

	aRunes := []rune(a)
	bRunes := []rune(b)
	prev := make([]int, len(bRunes)+1)
	cur := make([]int, len(bRunes)+1)

	for j := range prev {
		prev[j] = j
	}

	for i := 1; i <= len(aRunes); i++ {
		cur[0] = i
		for j := 1; j <= len(bRunes); j++ {
			cost := 1
			if aRunes[i-1] == bRunes[j-1] {
				cost = 0
			}
			cur[j] = min(cur[j-1]+1, prev[j]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}

	return prev[len(bRunes)]
}
