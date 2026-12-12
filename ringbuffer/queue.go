package ringbuffer

import "errors"

type Ring[T any] struct {
	buf   []T
	head  int
	count int
}

var ErrFull = errors.New("ringbuffer: queue full")
var ErrEmpty = errors.New("ringbuffer: queue empty")
var ErrBadCapacity = errors.New("ringbuffer: bad capacity")

func NewRing[T any](capacity int) (*Ring[T], error) {
	if capacity <= 0 {
		panic("ringbuffer: invalid capacity")
	}

	return &Ring[T]{
		buf: make([]T, capacity),
	}, nil
}

func (r *Ring[T]) Enqueue(item T) error {
	if r.count == len(r.buf) {
		return ErrFull
	}
	r.buf[(r.head+r.count)%(len(r.buf))] = item

	r.count++

	return nil
}

func (r *Ring[T]) Dequeue() (T, error) {
	var zero T
	if r.count == 0 {
		return zero, ErrEmpty
	}

	ele := r.buf[r.head]
	r.buf[r.head] = zero
	r.head = (r.head + 1) % len(r.buf)
	r.count--
	return ele, nil
}

func (r *Ring[T]) Len() int {
	return r.count
}

func (r *Ring[T]) Peek() (T, error) {
	var zero T
	if r.count == 0 {
		return zero, ErrEmpty
	}

	return r.buf[r.head], nil
}
