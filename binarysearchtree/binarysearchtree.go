package binarysearchtree

import (
	"cmp"
	"errors"
	"fmt"
)

var ErrValueNotFound = errors.New("value not present in tree")

type node[T cmp.Ordered] struct {
	data       T
	leftChild  *node[T]
	rightChild *node[T]
}

type BinarySearchTree[T cmp.Ordered] struct {
	root *node[T]
}

func New[T cmp.Ordered]() *BinarySearchTree[T] {
	return &BinarySearchTree[T]{}
}

func (b *BinarySearchTree[T]) Search(value T, n *node[T]) (*node[T], error) {
	// if given node nil
	if n == nil {
		return nil, ErrValueNotFound
	}
	// value present in given node return node.(base case)
	if value == n.data {
		return n, nil
	}

	//value less than node search left side or else right side
	if value < n.data {
		return b.Search(value, n.leftChild)
	} else {
		return b.Search(value, n.rightChild)
	}

}

func (b *BinarySearchTree[T]) Insert(value T, n *node[T]) {
	if n == nil {
		return
	}
	//if value is less than node data
	if value < n.data {
		// left child is nil means we can insert data here
		if n.leftChild == nil {
			n.leftChild = &node[T]{data: value}
		} else {
			//do search and insert using left child node
			b.Insert(value, n.leftChild)
		}
	} else if value > n.data {
		if n.rightChild == nil {
			n.rightChild = &node[T]{data: value}
		} else {
			//do search and insert using right child node
			b.Insert(value, n.rightChild)
		}
	}
}

// in-order traversal (print values in ascending order)
func (b *BinarySearchTree[T]) InOrderTraverse(n *node[T]) {
	if n == nil {
		return
	}
	b.InOrderTraverse(n.leftChild)
	fmt.Println(n.data)
	b.InOrderTraverse(n.rightChild)
}

// Public: callers just pass the value. Updates b.root itself.
func (b *BinarySearchTree[T]) Delete(value T) {
	b.root = b.delete(value, b.root)
}

// Internal recursive helper: returns the new root of the subtree.
func (b *BinarySearchTree[T]) delete(value T, n *node[T]) *node[T] {
	if n == nil {
		return nil
	}
	switch {
	case value < n.data:
		n.leftChild = b.delete(value, n.leftChild)
	case value > n.data:
		n.rightChild = b.delete(value, n.rightChild)
	default:
		if n.leftChild == nil {
			return n.rightChild
		}
		if n.rightChild == nil {
			return n.leftChild
		}
		n.rightChild = lift(n.rightChild, n)
	}
	return n
}
func lift[T cmp.Ordered](n, nodeToDelete *node[T]) *node[T] {
	if n.leftChild != nil {
		n.leftChild = lift(n.leftChild, nodeToDelete)
		return n
	}
	nodeToDelete.data = n.data
	return n.rightChild
}
