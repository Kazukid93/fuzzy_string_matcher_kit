package fuzzy_string_matcher_kit

import (
	"math"
	"sort"
)

// Match represents a candidate string and its similarity score to a query.
type Match struct {
	String string
	Score  float64
}

// LevenshteinDistance returns the edit distance between a and b.
// It uses the standard dynamic programming algorithm with O(min(len(a), len(b))) space.
func LevenshteinDistance(a, b string) int {
	if a == b {
		return 0
	}
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}

	// Ensure b is the shorter string to minimise memory.
	if len(a) < len(b) {
		a, b = b, a
	}

	prev := make([]int, len(b)+1)
	curr := make([]int, len(b)+1)

	for j := 0; j <= len(b); j++ {
		prev[j] = j
	}

	for i := 1; i <= len(a); i++ {
		curr[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			curr[j] = min3(
				prev[j]+1,      // deletion
				curr[j-1]+1,    // insertion
				prev[j-1]+cost, // substitution
			)
		}
		prev, curr = curr, prev
	}

	return prev[len(b)]
}

// Similarity returns a normalised similarity score in [0, 1] between a and b.
// It is defined as 1 - (distance / max(len(a), len(b))).
// Two empty strings are considered identical (similarity 1).
func Similarity(a, b string) float64 {
	if a == "" && b == "" {
		return 1.0
	}
	maxLen := len(a)
	if len(b) > maxLen {
		maxLen = len(b)
	}
	dist := LevenshteinDistance(a, b)
	return 1.0 - float64(dist)/float64(maxLen)
}

// FindMatches returns all strings from candidates whose similarity to query
// is greater than or equal to threshold. The results are sorted by descending
// similarity score; ties are broken by the original order in candidates.
// Threshold is clamped to [0, 1].
func FindMatches(query string, candidates []string, threshold float64) []Match {
	if threshold < 0 {
		threshold = 0
	}
	if threshold > 1 {
		threshold = 1
	}

	matches := make([]Match, 0, len(candidates))
	for _, cand := range candidates {
		score := Similarity(query, cand)
		if score >= threshold {
			matches = append(matches, Match{String: cand, Score: score})
		}
	}

	sort.SliceStable(matches, func(i, j int) bool {
		return matches[i].Score > matches[j].Score
	})

	return matches
}

func min3(a, b, c int) int {
	m := a
	if b < m {
		m = b
	}
	if c < m {
		m = c
	}
	return m
}

// FloatEquals reports whether two float64 values are within eps of each other.
// Provided for tests and callers who need a tolerant comparison.
func FloatEquals(a, b, eps float64) bool {
	return math.Abs(a-b) < eps
}
