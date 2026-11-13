package slicestackqueue

import "errors"

var ErrEmptyQueue = errors.New("queue is empty")

type Queue[T any] struct {
	items []T
}

func NewQueue[T any]() *Queue[T] {
	return &Queue[T]{}
}

func (q *Queue[T]) Push(x T) {
	q.items = append(q.items, x)
}

func (q *Queue[T]) Poll() (T, error) {
	var zero T
	if len(q.items) == 0 {
		return zero, ErrEmptyQueue
	}
	first := q.items[0]
	q.items[0] = zero
	q.items = q.items[1:]
	return first, nil
}

func (q *Queue[T]) Peek() (T, error) {
	var zero T
	if len(q.items) == 0 {
		return zero, ErrEmptyQueue
	}

	return q.items[0], nil
}

func (q *Queue[T]) Len() int {
	return len(q.items)
}
