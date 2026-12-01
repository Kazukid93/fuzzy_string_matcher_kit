# fuzzy_string_matcher_kit

Find approximate string matches from a list using Levenshtein distance and a similarity threshold.

## Usage

```go
package main

import (
	"fmt"

	fuzzy "github.com/yourname/fuzzy_string_matcher_kit"
)

func main() {
	candidates := []string{"apple", "apply", "ape", "banana", "app"}
	matches := fuzzy.FindMatches("appel", candidates, 0.5)
	for _, m := range matches {
		fmt.Printf("%s: %.2f\n", m.String, m.Score)
	}
}
```

## Why this library exists

When building search or suggestion features you often need to rank a list of strings by how close they are to a query. A full fuzzy-search library is large; this package provides a small, dependency-free core: Levenshtein distance, a normalised similarity score, and a threshold-based filter that returns results sorted by score.

The trade-off is simplicity: the similarity metric is fixed to Levenshtein normalised by the longer string length. This is predictable and easy to reason about, but it does not weight common prefixes or transpositions differently. If you need those, you can compute your own scores and still use the `Match` type and sorting helpers.

## Awkward edge

The similarity of two empty strings is defined as 1.0 (they are identical). The similarity of an empty string and a non-empty string is 0.0. This matters if you pass an empty query: every non-empty candidate will score 0.0 and only empty candidates will score 1.0.

## Exported API

- `type Match struct { String string; Score float64 }`
- `func LevenshteinDistance(a, b string) int`
- `func Similarity(a, b string) float64`
- `func FindMatches(query string, candidates []string, threshold float64) []Match`
- `func FloatEquals(a, b, eps float64) bool`
