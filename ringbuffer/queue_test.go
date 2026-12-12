package ringbuffer

import (
	"errors"
	"testing"
)

type op struct {
	kind    string
	val     int
	wantErr error
}

func TestEnqueueDequeue(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"enqueue and dequeue", []int{5, 4, 3, 2, 1}, []int{5, 4, 3, 2, 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queue, err := NewRing[int](5)

			if err != nil {
				t.Errorf("unexpected error")
			}

			for _, item := range tt.in {
				queue.Enqueue(item)
			}

			for i, item := range tt.want {
				got, err := queue.Dequeue()
				if err != nil {
					t.Fatalf("unexpected error %v", err)
				}

				if got != item {
					t.Fatalf("poll:#(%v) want:(%v) got:(%v)", i+1, item, got)
				}
			}

			if _, err := queue.Dequeue(); !errors.Is(err, ErrEmpty) {
				t.Fatalf("unexpected error: want(%v), got(%v)", ErrEmpty, err)
			}

			if _, err := queue.Peek(); !errors.Is(err, ErrEmpty) {
				t.Fatalf("unexpected error: want(%v), got(%v)", ErrEmpty, err)
			}
		})
	}
}

func TestRingBuffer(t *testing.T) {
	tests := []struct {
		name string
		cap  int
		ops  []op
	}{{"wrap around", 3, []op{
		{"enqueue", 5, nil},
		{"enqueue", 4, nil},
		{"enqueue", 3, nil},
		{"dequeue", 5, nil},
		{"enqueue", 1, nil},
		{"enqueue", 2, ErrFull},
		{"dequeue", 4, nil},
		{"dequeue", 3, nil},
		{"peek", 1, nil},
		{"dequeue", 1, nil},
		{"dequeue", 0, ErrEmpty},
		{"peek", 0, ErrEmpty},
	}}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queue, err := NewRing[int](tt.cap)
			if err != nil {
				t.Fatalf("unexpected error: (%v)", err)
			}

			for _, op := range tt.ops {
				switch op.kind {
				case "enqueue":
					err := queue.Enqueue(op.val)
					if !errors.Is(err, op.wantErr) {
						t.Fatalf("unexpected error: want(%v) got(%v)", op.wantErr, err)
					}
				case "dequeue":
					val, err := queue.Dequeue()
					if !errors.Is(err, op.wantErr) {
						t.Fatalf("unexpected error: want(%v) got(%v)", op.wantErr, err)
					}

					if val != op.val {
						t.Fatalf("unexpected return val: want(%v) got(%v)", op.val, val)
					}

				case "peek":
					val, err := queue.Peek()
					if !errors.Is(err, op.wantErr) {
						t.Fatalf("unexpected error: want(%v) got(%v)", op.wantErr, err)
					}

					if val != op.val {
						t.Fatalf("unexpected return val: want(%v) got(%v)", op.val, val)
					}

				default:
					t.Fatalf("invalid operation")

				}
			}

		})

	}
}
