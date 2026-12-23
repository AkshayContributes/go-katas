package topkfrequent

import (
	"fmt"
	"testing"
)

func TestTopKFrequent(t *testing.T) {

	tests := []struct {
		name  string
		words []string
		k     int
		want  []string
	}{
		{"basic test", []string{"akshay", "sabita", "sallo", "sallo", "anju", "anju"}, 2, []string{"anju", "sallo"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TopKFrequent(tt.words, tt.k)
			for i, ww := range tt.want {
				if ww != got[i] {
					t.Fatalf("expected: %v, got: %v", ww, got[i])
				}
			}
		})
	}
}

func TestTopKFrequentPanicsOnBadK(t *testing.T) {
	for _, k := range []int{0, -1} {
		t.Run(fmt.Sprintf("k=%d", k), func(t *testing.T) {
			defer func() {
				if r := recover(); r == nil {
					t.Errorf("TopKFrequent(_, %d) did not panic", k)
				}
			}()
			TopKFrequent([]string{"a"}, k)
		})
	}
}
