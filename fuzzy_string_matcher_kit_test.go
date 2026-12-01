package fuzzy_string_matcher_kit

import (
	"math"
	"testing"
)

func TestLevenshteinDistance(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"", "", 0},
		{"", "abc", 3},
		{"abc", "", 3},
		{"kitten", "sitting", 3},
		{"flaw", "lawn", 2},
		{"same", "same", 0},
		{"a", "b", 1},
		{"abc", "acb", 2},
	}
	for _, tt := range tests {
		got := LevenshteinDistance(tt.a, tt.b)
		if got != tt.want {
			t.Errorf("LevenshteinDistance(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestSimilarity(t *testing.T) {
	eps := 1e-9
	tests := []struct {
		a, b string
		want float64
	}{
		{"", "", 1.0},
		{"", "abc", 0.0},
		{"abc", "", 0.0},
		{"abc", "abc", 1.0},
		{"kitten", "sitting", 1.0 - 3.0/7.0},
		{"flaw", "lawn", 1.0 - 2.0/4.0},
	}
	for _, tt := range tests {
		got := Similarity(tt.a, tt.b)
		if math.Abs(got-tt.want) > eps {
			t.Errorf("Similarity(%q, %q) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestFindMatches(t *testing.T) {
	candidates := []string{"apple", "apply", "ape", "banana", "app"}
	query := "appel"
	threshold := 0.5

	matches := FindMatches(query, candidates, threshold)

	if len(matches) == 0 {
		t.Fatal("expected at least one match")
	}

	// Verify ordering by descending score.
	for i := 1; i < len(matches); i++ {
		if matches[i-1].Score < matches[i].Score {
			t.Errorf("matches not sorted descending: %v < %v", matches[i-1].Score, matches[i].Score)
		}
	}

	// Verify all returned matches meet the threshold.
	for _, m := range matches {
		if m.Score < threshold {
			t.Errorf("match %q has score %v below threshold %v", m.String, m.Score, threshold)
		}
	}

	// Verify that candidates not meeting the threshold are excluded.
	for _, cand := range candidates {
		score := Similarity(query, cand)
		if score >= threshold {
			found := false
			for _, m := range matches {
				if m.String == cand {
					found = true
					if math.Abs(m.Score-score) > 1e-9 {
						t.Errorf("score for %q = %v, want %v", cand, m.Score, score)
					}
					break
				}
			}
			if !found {
				t.Errorf("expected %q to be in matches", cand)
			}
		} else {
			for _, m := range matches {
				if m.String == cand {
					t.Errorf("unexpected match %q with score %v below threshold %v", cand, m.Score, threshold)
				}
			}
		}
	}
}

func TestFindMatchesThresholdClamping(t *testing.T) {
	candidates := []string{"a", "b", "c"}
	query := "a"

	// Threshold below 0 should be clamped to 0, so all candidates match.
	matches := FindMatches(query, candidates, -1.0)
	if len(matches) != len(candidates) {
		t.Errorf("expected %d matches with threshold -1, got %d", len(candidates), len(matches))
	}

	// Threshold above 1 should be clamped to 1, so only exact matches match.
	matches = FindMatches(query, candidates, 2.0)
	if len(matches) != 1 || matches[0].String != "a" {
		t.Errorf("expected only exact match with threshold 2.0, got %v", matches)
	}
}

func TestFindMatchesEmptyCandidates(t *testing.T) {
	matches := FindMatches("anything", nil, 0.5)
	if len(matches) != 0 {
		t.Errorf("expected no matches for nil candidates, got %v", matches)
	}
}

func TestFindMatchesTieBreaking(t *testing.T) {
	candidates := []string{"abc", "acb", "bac"}
	query := "abc"
	// abc has similarity 1.0, acb and bac both have similarity 1 - 2/3 = 1/3.
	matches := FindMatches(query, candidates, 0.0)
	if len(matches) != 3 {
		t.Fatalf("expected 3 matches, got %d", len(matches))
	}
	// Sorted descending: abc first, then acb and bac in original order.
	if matches[0].String != "abc" {
		t.Errorf("expected first match abc, got %q", matches[0].String)
	}
	if matches[1].String != "acb" || matches[2].String != "bac" {
		t.Errorf("expected acb then bac, got %q then %q", matches[1].String, matches[2].String)
	}
}

func TestFloatEquals(t *testing.T) {
	if !FloatEquals(1.0, 1.0+1e-10, 1e-9) {
		t.Error("expected values within epsilon to be equal")
	}
	if FloatEquals(1.0, 1.1, 1e-9) {
		t.Error("expected values outside epsilon to be unequal")
	}
}
