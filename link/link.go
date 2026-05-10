package link

import (
	"fmt"
	"strings"
)

// Link represents a singly linked list node.
type Link[T comparable] struct {
	next *Link[T]
	val  T
}

// New creates a new Link node with the given value.
func New[T comparable](val T) *Link[T] {
	return &Link[T]{
		val: val,
	}
}

// Add appends new nodes containing the provided values to the end of the list.
// It returns the last appended node.
func (l *Link[T]) Add(vals ...T) *Link[T] {
	nl := l
	// Navigate to the end of the list once.
	for nl.next != nil {
		nl = nl.next
	}
	// Add all new values sequentially at the end.
	for _, v := range vals {
		nl.next = New(v)
		nl = nl.next // Move pointer to the newly created node
	}
	return nl // Return the last added node
}

// Find searches for the first node with the specified value.
// It returns the node if found, otherwise nil.
func (l *Link[T]) Find(val T) *Link[T] {
	nl := l
	for nl != nil {
		if nl.val == val {
			return nl
		}
		nl = nl.next
	}
	return nil
}

// Set updates the value of the current node.
func (l *Link[T]) Set(val T) {
	l.val = val
}

// Get returns the value of the current node.
func (l *Link[T]) Get() T {
	return l.val
}

// String returns a string representation of the list from this node onwards.
func (l *Link[T]) String() string {
	var str strings.Builder
	tl := l
	for tl != nil {
		str.WriteString(fmt.Sprint(tl.val))
		tl = tl.next
		if tl != nil {
			str.WriteString(" -> ")
		}
	}
	return str.String()
}

// Example demonstrates the usage of the Link data structure.
func Example() {
	head := New(100)
	head.Add(199, 123123, 1000, 31213213)
	fmt.Println(head.String())
	node := head.Find(1000)
	fmt.Println(node.String())
	nnode := head.Find(0o22002020) // This is an octal literal: 0o22002020 = 2950416
	fmt.Println(nnode.String())

	// Output:
	// 100 -> 199 -> 123123 -> 1000 -> 31213213
	// 1000 -> 31213213
	// <nil>
}
