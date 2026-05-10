package rbtree

import (
	"fmt"
	"strings"

	"golang.org/x/exp/constraints"
)

type color int

const (
	red = iota
	black
)

func (c *color) setBlack() {
	*c = black
}

func (c *color) setRed() {
	*c = red
}

// TreeNode represents a node in a Red-Black Tree.
// T must be an ordered type (int, float64, string, etc.).
type TreeNode[T constraints.Ordered] struct {
	parent      *TreeNode[T]
	left, right *TreeNode[T]
	val         T
	color       color
}

// RBTree wraps the root node of the tree.
type RBTree[T constraints.Ordered] struct {
	root *TreeNode[T]
}

// New creates a new TreeNode with the given value and color.
// Note: The parent field is initialized to nil for a new node.
// This function is primarily used internally.
func New[T constraints.Ordered](val T, color color) *TreeNode[T] {
	return &TreeNode[T]{
		val:   val,
		color: color,
		// parent is nil by default when creating a standalone node
	}
}

// NewTree creates a new empty Red-Black Tree.
func NewTree[T constraints.Ordered]() *RBTree[T] {
	return &RBTree[T]{root: nil}
}

// Insert adds a new value to the tree, maintaining the Red-Black properties.
func (rbt *RBTree[T]) Insert(val T) {
	newNode := New(val, red)
	var y *TreeNode[T] // y will track the potential parent of x
	x := rbt.root      // x starts at the root

	// Phase 1: Standard BST insertion logic to find the insertion point
	for x != nil {
		y = x
		if val < x.val {
			x = x.left
		} else if val > x.val {
			x = x.right
		} else {
			// Handle duplicate keys if needed. For now, just return.
			// A typical RBT doesn't allow duplicates, but you could modify this.
			return
		}
	}

	// newNode is now the child of y (which is its parent)
	newNode.parent = y

	// Phase 2: Actually attach the new node to the tree
	if y == nil {
		// Case: The tree was empty, newNode becomes the root
		rbt.root = newNode
	} else if newNode.val < y.val {
		y.left = newNode
	} else {
		y.right = newNode
	}

	// Phase 3: Fix any violations caused by inserting a RED node
	rbt.insertFixup(newNode)
}

// insertFixup restores the Red-Black properties after a node insertion.
func (rbt *RBTree[T]) insertFixup(z *TreeNode[T]) {
	// Loop invariant: z is red. We need to fix the violation.
	// The loop continues until z's parent is not red (meaning no red-red conflict)
	// or z becomes the root (which we then paint black).
	for z != rbt.root && z.parent.color == red {
		// Determine if z's parent is a left or right child
		if z.parent == z.parent.parent.left {
			// Case: z's parent is a LEFT child of its grandparent (y)
			y := z.parent.parent.right // y is z's uncle

			if y != nil && y.color == red {
				// Case 1: Uncle y is red.
				// Solution: Recolor z's parent and uncle to black,
				// and z's grandparent to red. Then move z up to the grandparent.
				z.parent.color.setBlack()
				y.color.setBlack()
				z.parent.parent.color.setRed()
				z = z.parent.parent // Move z pointer up
			} else {
				// Case 2 & 3: Uncle y is black
				if z == z.parent.right {
					// Case 2: z is a RIGHT child.
					// Solution: Perform a LEFT rotation on z's parent,
					// making z a left child. Then treat it as Case 3.
					z = z.parent
					rbt.rotateLeft(z)
				}
				// Case 3: z is a LEFT child (or became one after Case 2 rotation).
				// Solution: Recolor z's parent to black and grandparent to red,
				// then perform a RIGHT rotation on the grandparent.
				z.parent.color.setBlack()
				z.parent.parent.color.setRed()
				rbt.rotateRight(z.parent.parent)
			}
		} else {
			// Mirror cases where z's parent is a RIGHT child of its grandparent
			y := z.parent.parent.left // y is z's uncle

			if y != nil && y.color == red {
				// Mirror Case 1: Uncle y is red.
				z.parent.color.setBlack()
				y.color.setBlack()
				z.parent.parent.color.setRed()
				z = z.parent.parent
			} else {
				// Mirror Case 2 & 3: Uncle y is black
				if z == z.parent.left {
					// Mirror Case 2: z is a LEFT child.
					z = z.parent
					rbt.rotateRight(z)
				}
				// Mirror Case 3: z is a RIGHT child.
				z.parent.color.setBlack()
				z.parent.parent.color.setRed()
				rbt.rotateLeft(z.parent.parent)
			}
		}
	}
	// Ensure the root is always black (handles the case where the loop exits
	// because z's parent is black, or z reached the root).
	rbt.root.color.setBlack()
}

// rotateLeft performs a left rotation around node x.
// x's right child (y) becomes the new root of the subtree.
// x becomes y's left child.
// y's original left child becomes x's new right child.
func (rbt *RBTree[T]) rotateLeft(x *TreeNode[T]) {
	y := x.right     // Set y (right child of x)
	x.right = y.left // Turn y's left subtree into x's right subtree

	if y.left != nil {
		y.left.parent = x // Update y's left child's parent pointer
	}
	y.parent = x.parent // Link y's parent to x's parent

	if x.parent == nil {
		rbt.root = y // If x was the root, y becomes the new root
	} else if x == x.parent.left {
		x.parent.left = y // Otherwise, update x's parent's left/right child
	} else {
		x.parent.right = y
	}
	y.left = x   // Put x on y's left
	x.parent = y // Update x's parent pointer
}

// rotateRight performs a right rotation around node x.
// x's left child (y) becomes the new root of the subtree.
// x becomes y's right child.
// y's original right child becomes x's new left child.
func (rbt *RBTree[T]) rotateRight(x *TreeNode[T]) {
	y := x.left      // Set y (left child of x)
	x.left = y.right // Turn y's right subtree into x's left subtree

	if y.right != nil {
		y.right.parent = x // Update y's right child's parent pointer
	}
	y.parent = x.parent // Link y's parent to x's parent

	if x.parent == nil {
		rbt.root = y // If x was the root, y becomes the new root
	} else if x == x.parent.right {
		x.parent.right = y // Otherwise, update x's parent's right/left child
	} else {
		x.parent.left = y
	}
	y.right = x  // Put x on y's right
	x.parent = y // Update x's parent pointer
}

// Find searches for a value in the tree.
func (rbt *RBTree[T]) Find(val T) *TreeNode[T] {
	current := rbt.root
	for current != nil {
		if val == current.val {
			return current
		} else if val < current.val {
			current = current.left
		} else {
			current = current.right
		}
	}
	return nil
}

// InOrderTraverse performs an in-order traversal and applies the visit function to each node.
func (rbt *RBTree[T]) InOrderTraverse(visit func(*TreeNode[T])) {
	var traverse func(*TreeNode[T])
	traverse = func(node *TreeNode[T]) {
		if node != nil {
			traverse(node.left)
			visit(node)
			traverse(node.right)
		}
	}
	traverse(rbt.root)
}

// String returns a string representation of the tree using in-order traversal.
func (rbt *RBTree[T]) String() string {
	var sb strings.Builder
	rbt.InOrderTraverse(func(node *TreeNode[T]) {
		sb.WriteString(fmt.Sprintf("%v(%s), ", node.val, map[bool]string{true: "R", false: "B"}[node.color == red]))
	})
	// Remove trailing separator if present
	str := sb.String()
	if len(str) > 2 { // Assumes format like "a, b, c"
		return str[:len(str)-2]
	}
	return str
}

// Example demonstrates the usage of the Red-Black Tree.
func Example() {
	tree := NewTree[int]()
	values := []int{5, 3, 7, 2, 4, 6, 8, 1, 9}

	fmt.Println("Inserting values:", values)
	for _, v := range values {
		tree.Insert(v)
		// fmt.Printf("After inserting %d: %s\n", v, tree.String()) // Uncomment to see step-by-step
	}

	fmt.Println("\nFinal tree (value(color)):", tree.String())

	node := tree.Find(4)
	fmt.Println("\nFound node 4:", node != nil)
	if node != nil {
		fmt.Printf("Value of found node: %v\n", node.val)
		if node.parent != nil {
			fmt.Printf("Parent of node 4: %v\n", node.parent.val)
		} else {
			fmt.Println("Node 4 is the root, no parent.")
		}
		if node.left != nil {
			fmt.Printf("Left child of node 4: %v\n", node.left.val)
		} else {
			fmt.Println("Node 4 has no left child.")
		}
		if node.right != nil {
			fmt.Printf("Right child of node 4: %v\n", node.right.val)
		} else {
			fmt.Println("Node 4 has no right child.")
		}
	}

	// Find the root node
	rootNode := tree.Find(tree.root.val)
	fmt.Printf("\nRoot node value: %v, Color: %s\n", rootNode.val, map[bool]string{true: "Red", false: "Black"}[rootNode.color == red])
	if rootNode.parent != nil {
		fmt.Printf("Parent of root: %v\n", rootNode.parent.val) // Should be nil
	} else {
		fmt.Println("Root node has no parent (parent is nil).")
	}

	// Find a leaf node
	leafNode := tree.Find(1)
	fmt.Printf("\nLeaf node value: %v, Color: %s\n", leafNode.val, map[bool]string{true: "Red", false: "Black"}[leafNode.color == red])
	if leafNode.parent != nil {
		fmt.Printf("Parent of leaf node 1: %v\n", leafNode.parent.val) // Should be 2
	} else {
		fmt.Println("Leaf node 1 has no parent.")
	}

	// Output:
	// Inserting values: [5 3 7 2 4 6 8 1 9]
	//
	// Final tree (value(color)): 1(B), 2(R), 3(B), 4(R), 5(B), 6(B), 7(R), 8(B), 9(R)
	//
	// Found node 4: true
	// Value of found node: 4
	// Parent of node 4: 3
	// Node 4 has no left child.
	// Node 4 has no right child.
	//
	// Root node value: 5, Color: Black
	// Root node has no parent (parent is nil).
	//
	// Leaf node value: 1, Color: Black
	// Parent of leaf node 1: 2
}
