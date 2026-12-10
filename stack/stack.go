package stack

import "errors"

var ErrEmptyStack = errors.New("stack is empty")

type stack[T any] struct {
	data []T
}

// return new stack
func New[T any]() *stack[T] {
	return &stack[T]{}
}

// add element at last
func (s *stack[T]) Push(val T) {
	s.data = append(s.data, val)
}

// remove last element in stack
func (s *stack[T]) Pop() (T, error) {
	var zero T
	size := len(s.data)
	if size == 0 {
		return zero, ErrEmptyStack
	}
	index := size - 1
	val := s.data[index]
	s.data[index] = zero
	s.data = s.data[:index]
	return val, nil
}

// return last element in stack
func (s *stack[T]) Peek() (T, error) {
	size := len(s.data)
	if size == 0 {
		var temp T
		return temp, ErrEmptyStack
	}
	return s.data[size-1], nil
}

// Size returns number of element in stack
func (s *stack[T]) Size() int {
	return len(s.data)
}
