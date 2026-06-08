package ds

import (
	"cmp"
)

// firstTree is the first implementation of a tree I code myself
// is not supposed to be perfect, just an implementation from pure brain power
// and what I feel a tree should behave like
// Finally I decided my first tree must be a binary tree
// No specific logic whatsoever, i think its inorder insert, bad O(n)
type FirstTree[T cmp.Ordered] struct {
	V           T
	left, right *FirstTree[T]
}

// Lookup looks for a given value in the tree and returns if exists
func (t *FirstTree[T]) Lookup(x T) bool {
	if t.V == x {
		return true
	}
	if t.left != nil {
		return t.left.Lookup(x)
	}
	if t.right != nil {
		return t.left.Lookup(x)
	}
	return false
}

// Insert inserts a given value in the tree in a inorder order
func (t *FirstTree[T]) Insert(x T) {
	var zero T
	if t.V == zero {
		t.V = x
	} else if t.left == nil {
		t.left = &FirstTree[T]{V: x}
	} else {
		t.right = &FirstTree[T]{V: x}
	}
}
