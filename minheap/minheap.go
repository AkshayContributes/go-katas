package minheap

import (
	"errors"
	"fmt"
)

var ErrHeapEmpty = errors.New("heap empty")

type MinHeap[T any] struct {
	store []T
	less  func(a, b T) bool
}

func NewHeap[T any](less func(a, b T) bool) *MinHeap[T] {
	return &MinHeap[T]{less: less}
}

func (minh *MinHeap[T]) siftUp() {

	for i := len(minh.store) - 1; i > 0; {
		parent := (i - 1) / 2
		if !minh.less(minh.store[i], minh.store[parent]) {
			break
		}
		minh.swap(i, parent)
		i = parent
	}
}

func (minh *MinHeap[T]) swap(i, j int) {
	minh.store[i], minh.store[j] = minh.store[j], minh.store[i]
}

func (minh *MinHeap[T]) siftDown() {
	for i := 0; ; {
		left, right := (2*i + 1), (2*i + 2)
		smallerIndex := left
		if right < len(minh.store) && minh.less(minh.store[right], minh.store[left]) {
			smallerIndex = right
		}

		if smallerIndex >= len(minh.store) || minh.less(minh.store[i], minh.store[smallerIndex]) {
			break
		}

		minh.swap(i, smallerIndex)
		i = smallerIndex
	}
}

func (minh *MinHeap[T]) Push(item T) {
	minh.store = append(minh.store, item)
	minh.siftUp()
}

func (minh *MinHeap[T]) Pop() (T, error) {
	var zero T
	if len(minh.store) == 0 {
		return zero, ErrHeapEmpty
	}

	minValue := minh.store[0]
	minh.swap(0, len(minh.store)-1)
	minh.store[len(minh.store)-1] = zero
	minh.store = minh.store[:len(minh.store)-1]
	minh.siftDown()
	return minValue, nil
}

func (minh *MinHeap[T]) Peek() (T, error) {
	var zero T
	if len(minh.store) == 0 {
		return zero, ErrHeapEmpty
	}

	return minh.store[0], nil
}

func (minh *MinHeap[T]) Len() int {
	return len(minh.store)
}

func (minh *MinHeap[T]) String() string {
	return fmt.Sprintf("%v", minh.store)
}
