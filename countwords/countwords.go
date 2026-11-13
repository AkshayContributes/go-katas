package countwords

import (
	"cmp"
	"slices"
	"strings"
)

type WordCount struct {
	word  string
	count int
}

func CountWordsInString(s string) int {
	return len(strings.Fields(s))
}

func CountWordFrequency(s string) []WordCount {
	freq := make(map[string]int)

	for word := range strings.FieldsSeq(s) {
		freq[strings.ToLower(word)]++
	}

	sortedWordCount := make([]WordCount, 0, len(freq))
	for word, count := range freq {
		sortedWordCount = append(sortedWordCount, WordCount{
			word:  word,
			count: count,
		})
	}

	slices.SortFunc(sortedWordCount, func(w1, w2 WordCount) int {
		return cmp.Or(
			cmp.Compare(w2.count, w1.count),
			cmp.Compare(w1.word, w2.word),
		)
	})

	return sortedWordCount

}
