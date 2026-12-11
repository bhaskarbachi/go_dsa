package queue

import (
	"errors"
	"fmt"
)

var ErrEmptyQueue = errors.New("empty queue")

type queue[T any] struct {
	data []T
}

func New[T any]() *queue[T] {
	return &queue[T]{}
}

// add element at end of queue
func (q *queue[T]) Enqueue(val T) {
	q.data = append(q.data, val)
}

// remove element from start of queue and return it
func (q *queue[T]) Dequeue() (T, error) {
	var zero T
	if len(q.data) == 0 {
		return zero, fmt.Errorf("can't remove element from empty queue: %w", ErrEmptyQueue)
	}

	val := q.data[0]
	q.data[0] = zero
	q.data = q.data[1:]
	return val, nil
}

// peek return first element in queue.
func (q *queue[T]) Peek() (T, error) {
	var zero T
	if len(q.data) == 0 {
		return zero, fmt.Errorf("can't see first element from empty queue: %w", ErrEmptyQueue)
	}
	return q.data[0], nil
}

// returns size of queue
func (q *queue[T]) Size() int {
	return len(q.data)
}
