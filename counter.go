package main

import (
	"sort"
	"strings"
	"unicode"
)

// WordCount pairs a normalized word with its frequency.
type WordCount struct {
	Word  string
	Count int
}

// Tokenize splits text into lower-case words. Letters and digits form a word;
// apostrophes are kept only when they sit between two letters.
func Tokenize(text string) []string {
	words := make([]string, 0)
	var b strings.Builder
	runes := []rune(text)
	flush := func() {
		if b.Len() == 0 {
			return
		}
		words = append(words, strings.ToLower(b.String()))
		b.Reset()
	}
	for i, r := range runes {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		case r == 0x27 && b.Len() > 0 && i+1 < len(runes) && unicode.IsLetter(runes[i+1]):
			b.WriteRune(r)
		default:
			flush()
		}
	}
	flush()
	return words
}

// CountWords returns frequencies for all normalized words in text.
func CountWords(text string) map[string]int {
	counts := make(map[string]int)
	for _, word := range Tokenize(text) {
		counts[word]++
	}
	return counts
}

// TopWords returns up to limit words ordered by descending count, then
// alphabetically for stable output. A non-positive limit returns nil.
func TopWords(counts map[string]int, limit int) []WordCount {
	if limit <= 0 {
		return nil
	}
	ranked := make([]WordCount, 0, len(counts))
	for word, count := range counts {
		ranked = append(ranked, WordCount{Word: word, Count: count})
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].Count == ranked[j].Count {
			return ranked[i].Word < ranked[j].Word
		}
		return ranked[i].Count > ranked[j].Count
	})
	if len(ranked) > limit {
		ranked = ranked[:limit]
	}
	return ranked
}
