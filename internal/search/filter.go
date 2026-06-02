package search

import (
	"sort"
	"strings"

	"readme-finder-go/internal/domain"
)

func Filter(items []domain.SearchItem, input string) []domain.Match {
	tokens := tokenize(input)
	if len(tokens) == 0 {
		results := make([]domain.Match, 0, len(items))
		for _, item := range items {
			results = append(results, domain.Match{Item: item})
		}
		return results
	}

	results := make([]domain.Match, 0, len(items))
	for _, item := range items {
		pathLower := strings.ToLower(item.RelativePath)
		summaryLower := strings.ToLower(item.Summary)

		match := domain.Match{Item: item}
		allTokensHit := true
		for idx, token := range tokens {
			pathHits := allIndices(pathLower, token)
			summaryHits := allIndices(summaryLower, token)
			if len(pathHits) == 0 && len(summaryHits) == 0 {
				allTokensHit = false
				break
			}

			match.PathMatches = append(match.PathMatches, pathHits...)
			match.SummaryMatches = append(match.SummaryMatches, summaryHits...)

			const missing = 1 << 30

			firstPath := missing
			firstSummary := missing
			if len(pathHits) > 0 {
				firstPath = pathHits[0][0]
			}
			if len(summaryHits) > 0 {
				firstSummary = summaryHits[0][0]
			}

			bestPos := min(firstPath, firstSummary*4)
			match.Rank += bestPos + idx
		}

		if allTokensHit {
			results = append(results, match)
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Rank < results[j].Rank
	})
	return results
}

func tokenize(input string) []string {
	fields := strings.Fields(strings.ToLower(input))
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		if field != "" {
			out = append(out, field)
		}
	}
	return out
}

func allIndices(haystack string, needle string) [][2]int {
	if needle == "" {
		return nil
	}

	haystackRunes := []rune(haystack)
	needleRunes := []rune(needle)

	var out [][2]int
	for from := 0; from <= len(haystackRunes)-len(needleRunes); from++ {
		matched := true
		for idx := range needleRunes {
			if haystackRunes[from+idx] != needleRunes[idx] {
				matched = false
				break
			}
		}
		if matched {
			start := from
			end := start + len(needleRunes) - 1
			out = append(out, [2]int{start, end})
			from = end
		}
	}
	return out
}

func min(a int, b int) int {
	if a < b {
		return a
	}
	return b
}
