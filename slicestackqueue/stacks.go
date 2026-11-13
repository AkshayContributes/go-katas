package slicestackqueue

import "errors"

var ErrEmptyStack = errors.New("stack is empty")

type Stack[T any] struct {
	myStack []T
}

func NewStack[T any]() *Stack[T] {
	return &Stack[T]{
		myStack: make([]T, 0),
	}
}

func (s *Stack[T]) Push(x T) {
	s.myStack = append(s.myStack, x)
}

func (s *Stack[T]) Pop() (T, error) {
	var zero T
	n := len(s.myStack)

	if n == 0 {
		return zero, ErrEmptyStack
	}

	last := s.myStack[n-1]
	s.myStack[n-1] = zero
	s.myStack = s.myStack[:n-1]
	return last, nil
}

func (s *Stack[T]) Peek() (T, error) {
	var zero T

	n := len(s.myStack)

	if n == 0 {
		return zero, ErrEmptyStack
	}

	last := s.myStack[n-1]
	return last, nil
}

func (s *Stack[T]) Len() int {
	return len(s.myStack)
}
