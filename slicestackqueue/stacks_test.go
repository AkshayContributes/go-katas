package slicestackqueue

import (
	"errors"
	"testing"
)

func TestStackPushAndPop(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{

		{"valid push and pop", []int{1, 2, 3, 4}, []int{4, 3, 2, 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stack := NewStack[int]()
			for _, val := range tt.in {
				stack.Push(val)
			}

			for _, val := range tt.want {
				got, err := stack.Pop()
				if err != nil {
					t.Fatalf("unexpected error %v", err)
				}

				if got != val {
					t.Errorf("wanted: %v, got: %v", val, got)
				}
			}

			if _, err := stack.Pop(); !errors.Is(err, ErrEmptyStack) {
				t.Errorf("pop on empty: err = %v, want = %v", err, ErrEmptyStack)
			}
		})
	}
}
