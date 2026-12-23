package minheap

import (
	"errors"
	"testing"
)

func TestMinHeap(t *testing.T) {
	type WordCount struct {
		Word  string
		Count int
	}
	tests := []struct {
		name       string
		wordCounts []WordCount
		want       []WordCount
	}{
		{"basic tests", []WordCount{{Word: "akshay", Count: 2}, {Word: "sabita", Count: 3}, {Word: "sallo", Count: 2}, {Word: "Anju", Count: 1}}, []WordCount{{Word: "Anju", Count: 1}, {Word: "akshay", Count: 2}, {Word: "sallo", Count: 2}, {Word: "sabita", Count: 3}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			heap := NewHeap(func(w1, w2 WordCount) bool {
				if w1.Count == w2.Count {
					return w1.Word < w2.Word
				}
				return w1.Count < w2.Count
			})

			for _, wc := range tt.wordCounts {
				heap.Push(wc)
			}

			for i := range len(tt.want) {
				wc, err := heap.Pop()
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}

				if wc != tt.want[i] {
					t.Fatalf("expected wordcount: %v, got: %v", tt.want[i], wc)
				}
			}

			if _, err := heap.Pop(); !errors.Is(err, ErrHeapEmpty) {
				t.Fatalf("expected error: %v, got %v", ErrHeapEmpty, err)
			}
		})
	}
}
