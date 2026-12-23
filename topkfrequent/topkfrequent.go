package topkfrequent

import (
	"fmt"
	"slices"

	"github.com/AkshayContributes/go-katas/minheap"
)

type wordCount struct {
	Word  string
	Count int
}

// TopKFrequent returns the k most frequent words, most frequent first, ties broken alphabetically. It panics if k <= 0
func TopKFrequent(words []string, k int) []string {
	if k <= 0 {
		panic(fmt.Sprintf("topkfrequent: k must be positive, got: %v", k))
	}
	res := make([]string, 0)
	freq := make(map[string]int)
	for _, word := range words {
		freq[word]++
	}

	h := minheap.NewHeap(func(w1, w2 wordCount) bool {
		if w1.Count == w2.Count {
			return w1.Word > w2.Word
		}
		return w1.Count < w2.Count
	})

	for word, count := range freq {
		h.Push(wordCount{Word: word, Count: count})
		if h.Len() > k {
			h.Pop()
		}
	}

	for h.Len() > 0 {
		item, _ := h.Pop()
		res = append(res, item.Word)
	}

	slices.Reverse(res)

	return res
}
