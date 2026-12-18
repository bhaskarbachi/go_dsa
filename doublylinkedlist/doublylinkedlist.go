package doublylinkedlist

import "errors"

type Node[T any] struct {
	data     T
	previous *Node[T]
	next     *Node[T]
}

type List[T any] struct {
	head *Node[T]
	tail *Node[T]
}

func New[T any]() *List[T] {
	return &List[T]{}
}

func (l *List[T]) InsertAtLast(value T) {
	newNode := new(Node[T]{data: value})
	if l.head == nil {
		l.head = newNode
		l.tail = newNode
		return
	}

	newNode.previous = l.tail
	l.tail.next = newNode
	l.tail = newNode
}

func (l *List[T]) RemoveAtFront() (T, error) {
	var zeroVal T
	if l.head == nil {
		return zeroVal, errors.New("no elements")
	}

	res := l.head
	l.head = l.head.next
	res.next = nil

	if l.head != nil {
		l.head.previous = nil
	} else {
		l.tail = nil
	}

	return res.data, nil
}
