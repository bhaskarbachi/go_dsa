package linkedlist

import (
	"errors"
	"fmt"
)

var ErrIndexNotPresent = errors.New("index not present")
var ErrEmptyList = errors.New("linked list is empty")
var ErrValueNotPresent = errors.New("value not present in linked list")

type node[T comparable] struct {
	data T
	next *node[T]
}

type LinkedList[T comparable] struct {
	head *node[T]
}

func New[T comparable]() *LinkedList[T] {
	return &LinkedList[T]{}
}

func (l *LinkedList[T]) Append(value T) {
	newNode := new(node[T]{data: value})
	if l.head == nil {
		l.head = newNode
		return
	}

	curr := l.head
	for curr.next != nil {
		curr = curr.next
	}

	curr.next = newNode
}

func (l *LinkedList[T]) ReadAt(index int) (T, error) {

	var zeroVal T
	if index < 0 {
		return zeroVal, fmt.Errorf("index %d not present: %w", index, ErrIndexNotPresent)
	}

	curr := l.head
	i := 0
	for curr != nil {
		if i == index {
			return curr.data, nil
		}
		curr = curr.next
		i++
	}

	return zeroVal, fmt.Errorf("index %d exceeds len of linked list: %d : %w", index, i, ErrIndexNotPresent)
}

func (l *LinkedList[T]) IndexOf(value T) (int, error) {
	if l.head == nil {
		return -1, ErrEmptyList
	}

	curr := l.head
	i := 0
	for curr != nil {
		if curr.data == value {
			return i, nil
		}
		curr = curr.next
		i++
	}
	return -1, ErrValueNotPresent
}

func (l *LinkedList[T]) InsertAt(value T, index int) error {
	if index < 0 {
		return fmt.Errorf("index %d not present: %w", index, ErrIndexNotPresent)
	}

	newNode := new(node[T]{data: value})
	if index == 0 {
		newNode.next = l.head
		l.head = newNode
		return nil
	}

	i := 0
	curr := l.head
	for curr != nil && i < index-1 {
		curr = curr.next
		i++
	}

	if curr == nil {
		// i now equals the length of the list.
		return fmt.Errorf("index %d exceeds len of linked list: %d: %w", index, i, ErrIndexNotPresent)
	}

	newNode.next = curr.next
	curr.next = newNode

	return nil
}

func (l *LinkedList[T]) DeleteAt(index int) error {
	if index < 0 {
		return fmt.Errorf("index %d not present: %w", index, ErrIndexNotPresent)
	}

	if l.head == nil {
		return ErrEmptyList
	}

	if index == 0 {
		l.head = l.head.next
		return nil
	}

	i := 0
	curr := l.head
	for curr.next != nil && i < index-1 {
		i++
		curr = curr.next
	}

	if curr.next == nil {
		// i now equals the length of the list.
		return fmt.Errorf("index %d exceeds len of linked list: %d: %w", index, i, ErrIndexNotPresent)
	}

	curr.next = curr.next.next
	return nil
}

func (l *LinkedList[T]) Reverse() {
	if l.head == nil {
		return
	}

	var prev *node[T]
	curr := l.head

	for curr != nil {
		next := curr.next

		curr.next = prev

		prev = curr
		curr = next
	}

	l.head = prev
}
