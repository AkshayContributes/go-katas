package slicestackqueue

import (
	"errors"
	"testing"
)

func TestQueue(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"simple push and poll", []int{1, 2, 3, 4}, []int{1, 2, 3, 4}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queue := NewQueue[int]()
			for _, item := range tt.in {
				queue.Push(item)
			}

			for i, want := range tt.want {
				got, err := queue.Poll()
				if err != nil {
					t.Fatalf("unexpected error %v", err)
				}

				if got != want {
					t.Errorf("poll:#(%v) want:(%v) got:(%v)", i+1, want, got)
				}

			}

			if _, err := queue.Poll(); !errors.Is(err, ErrEmptyQueue) {
				t.Errorf("unexpected error: want(%v), got(%v)", ErrEmptyQueue, err)

			}

		})

	}
}

func TestQueueInterleaved(t *testing.T) {
	var q Queue[int]
	q.Push(1)
	q.Push(2)
	if got, _ := q.Poll(); got != 1 {
		t.Fatalf("Poll = %v, want 1", got)
	}
	q.Push(3) // append after the front has been resliced away
	for _, want := range []int{2, 3} {
		if got, err := q.Poll(); err != nil || got != want {
			t.Fatalf("Poll = %v, %v; want %v, nil", got, err, want)
		}
	}
}
