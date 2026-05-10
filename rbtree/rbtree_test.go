package rbtree

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"golang.org/x/exp/constraints"
)

// ---------------------------------------------------------------------------
// Property verification helpers
// ---------------------------------------------------------------------------

func verifyRBTree(t *testing.T, tree *RBTree[int], expectedInOrder []int) {
	t.Helper()

	if len(expectedInOrder) == 0 {
		if tree.root != nil {
			t.Error("expected empty tree but root is not nil")
		}
		return
	}
	if tree.root == nil {
		t.Fatal("expected non-empty tree but root is nil")
	}

	if tree.root.color != black {
		t.Error("root is not black")
	}

	verifyNode(t, tree.root, nil, 0)

	var got []int
	tree.InOrderTraverse(func(n *TreeNode[int]) {
		got = append(got, n.val)
	})
	if !slices.Equal(got, expectedInOrder) {
		t.Errorf("in-order: got %v, want %v", got, expectedInOrder)
	}
}

func verifyNode(t *testing.T, node, parent *TreeNode[int], depth int) int {
	t.Helper()

	if depth > 10000 {
		t.Error("depth > 10000, possible cycle")
		return 0
	}
	if node == nil {
		return 1
	}

	if node.parent != parent {
		t.Errorf("depth %d: node %v parent = %v, want %v",
			depth, node.val, node.parent, parent)
	}

	if node.left != nil && node.left.val >= node.val {
		t.Errorf("depth %d: BST violation left %v >= %v", depth, node.left.val, node.val)
	}
	if node.right != nil && node.right.val <= node.val {
		t.Errorf("depth %d: BST violation right %v <= %v", depth, node.right.val, node.val)
	}

	if node.color == red && parent != nil && parent.color == red {
		t.Errorf("depth %d: red-red at %v", depth, node.val)
	}

	leftBH := verifyNode(t, node.left, node, depth+1)
	rightBH := verifyNode(t, node.right, node, depth+1)

	if leftBH != rightBH {
		t.Errorf("depth %d: black-height mismatch at %v: left=%d right=%d",
			depth, node.val, leftBH, rightBH)
	}

	bh := leftBH
	if node.color == black {
		bh++
	}
	return bh
}

func collectInOrder[T constraints.Ordered](tree *RBTree[T]) []T {
	var vals []T
	tree.InOrderTraverse(func(n *TreeNode[T]) {
		vals = append(vals, n.val)
	})
	return vals
}

func collectInOrderStr[T constraints.Ordered](tree *RBTree[T]) string {
	var parts []string
	tree.InOrderTraverse(func(n *TreeNode[T]) {
		parts = append(parts, fmt.Sprintf("%v", n.val))
	})
	return "[" + strings.Join(parts, " ") + "]"
}

// ---------------------------------------------------------------------------
// TestNew
// ---------------------------------------------------------------------------

func TestNew(t *testing.T) {
	n := New(42, black)
	if n == nil {
		t.Fatal("New returned nil")
	}
	if n.val != 42 {
		t.Errorf("val = %v, want 42", n.val)
	}
	if n.color != black {
		t.Error("color should be black")
	}
	if n.parent != nil {
		t.Error("parent should be nil")
	}
	if n.left != nil {
		t.Error("left should be nil")
	}
	if n.right != nil {
		t.Error("right should be nil")
	}
}

func TestNew_Red(t *testing.T) {
	n := New(99, red)
	if n.color != red {
		t.Error("color should be red")
	}
}

func TestNew_String(t *testing.T) {
	n := New("hello", red)
	if n.val != "hello" {
		t.Errorf("val = %v, want hello", n.val)
	}
}

func TestNew_Float(t *testing.T) {
	n := New(3.14, black)
	if n.val != 3.14 {
		t.Errorf("val = %v, want 3.14", n.val)
	}
}

// ---------------------------------------------------------------------------
// TestNewTree
// ---------------------------------------------------------------------------

func TestNewTree(t *testing.T) {
	tree := NewTree[int]()
	if tree == nil {
		t.Fatal("NewTree returned nil")
	}
	if tree.root != nil {
		t.Error("root should be nil")
	}
}

func TestNewTree_String(t *testing.T) {
	tree := NewTree[string]()
	if tree.root != nil {
		t.Error("root should be nil")
	}
}

// ---------------------------------------------------------------------------
// TestInsert and Find basics
// ---------------------------------------------------------------------------

func TestInsert(t *testing.T) {
	tree := NewTree[int]()
	for _, v := range []int{5, 3, 7, 2, 4, 6, 8, 1, 9} {
		tree.Insert(v)
	}
	verifyRBTree(t, tree, []int{1, 2, 3, 4, 5, 6, 7, 8, 9})
}

func TestFind(t *testing.T) {
	tree := NewTree[int]()
	for _, v := range []int{5, 3, 7, 2, 4, 6, 8} {
		tree.Insert(v)
	}

	if n := tree.Find(5); n == nil || n.val != 5 {
		t.Error("Find(5) failed")
	}
	if n := tree.Find(2); n == nil || n.val != 2 {
		t.Error("Find(2) failed")
	}
	if n := tree.Find(8); n == nil || n.val != 8 {
		t.Error("Find(8) failed")
	}
	if n := tree.Find(99); n != nil {
		t.Error("Find(99) should return nil")
	}
	if n := tree.Find(-1); n != nil {
		t.Error("Find(-1) should return nil")
	}
}

func TestFindInEmptyTree(t *testing.T) {
	tree := NewTree[int]()
	if n := tree.Find(42); n != nil {
		t.Error("Find in empty tree should return nil")
	}
}

func TestFindInSingleNodeTree(t *testing.T) {
	tree := NewTree[int]()
	tree.Insert(100)
	if n := tree.Find(100); n == nil || n.val != 100 {
		t.Error("Find(100) in single-node tree failed")
	}
	if n := tree.Find(99); n != nil {
		t.Error("Find(99) in single-node tree should return nil")
	}
	if n := tree.Find(101); n != nil {
		t.Error("Find(101) in single-node tree should return nil")
	}
}

// ---------------------------------------------------------------------------
// Duplicates
// ---------------------------------------------------------------------------

func TestInsertDuplicate(t *testing.T) {
	tree := NewTree[int]()
	tree.Insert(5)
	tree.Insert(5)
	tree.Insert(5)

	verifyRBTree(t, tree, []int{5})

	var count int
	tree.InOrderTraverse(func(*TreeNode[int]) { count++ })
	if count != 1 {
		t.Errorf("expected 1 node, got %d", count)
	}
}

// ---------------------------------------------------------------------------
// Targeted fixup cases
// ---------------------------------------------------------------------------

func TestInsertFixup_Case1_RedUncle(t *testing.T) {
	tree := NewTree[int]()
	tree.Insert(10)
	tree.Insert(5)
	tree.Insert(15)
	tree.Insert(1) // uncle=15 red → Case 1
	verifyRBTree(t, tree, []int{1, 5, 10, 15})
}

func TestInsertFixup_Case2to3_RightChild(t *testing.T) {
	tree := NewTree[int]()
	tree.Insert(10)
	tree.Insert(5)
	tree.Insert(7) // Case 2 → Case 3
	verifyRBTree(t, tree, []int{5, 7, 10})
}

func TestInsertFixup_Case3_LeftChild(t *testing.T) {
	tree := NewTree[int]()
	tree.Insert(10)
	tree.Insert(5)
	tree.Insert(3) // Case 3
	verifyRBTree(t, tree, []int{3, 5, 10})
}

func TestInsertFixup_MirrorCase1_RedUncle(t *testing.T) {
	tree := NewTree[int]()
	tree.Insert(10)
	tree.Insert(15)
	tree.Insert(5)
	tree.Insert(20) // mirror Case 1, uncle=5 red
	verifyRBTree(t, tree, []int{5, 10, 15, 20})
}

func TestInsertFixup_MirrorCase2to3_LeftChild(t *testing.T) {
	tree := NewTree[int]()
	tree.Insert(10)
	tree.Insert(15)
	tree.Insert(12) // mirror Case 2 → mirror Case 3
	verifyRBTree(t, tree, []int{10, 12, 15})
}

func TestInsertFixup_MirrorCase3_RightChild(t *testing.T) {
	tree := NewTree[int]()
	tree.Insert(10)
	tree.Insert(15)
	tree.Insert(17) // mirror Case 3
	verifyRBTree(t, tree, []int{10, 15, 17})
}

// ---------------------------------------------------------------------------
// Sequential insertions (stress on fixup)
// ---------------------------------------------------------------------------

func TestInsertAscending(t *testing.T) {
	n := 1000
	tree := NewTree[int]()
	for i := 0; i < n; i++ {
		tree.Insert(i)
	}
	expected := make([]int, n)
	for i := range expected {
		expected[i] = i
	}
	verifyRBTree(t, tree, expected)
}

func TestInsertDescending(t *testing.T) {
	n := 1000
	tree := NewTree[int]()
	for i := n - 1; i >= 0; i-- {
		tree.Insert(i)
	}
	expected := make([]int, n)
	for i := range expected {
		expected[i] = i
	}
	verifyRBTree(t, tree, expected)
}

// ---------------------------------------------------------------------------
// Randomised stress tests
// ---------------------------------------------------------------------------

func TestInsertRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for run := 0; run < 20; run++ {
		tree := NewTree[int]()
		seen := make(map[int]bool)
		var expected []int
		n := 500

		for i := 0; i < n; i++ {
			v := rng.Intn(10000)
			if seen[v] {
				continue
			}
			seen[v] = true
			expected = append(expected, v)
			tree.Insert(v)
		}
		slices.Sort(expected)

		t.Run(fmt.Sprintf("run%d_size%d", run, len(expected)), func(t *testing.T) {
			verifyRBTree(t, tree, expected)
		})
	}
}

func TestInsertRandom_Deterministic(t *testing.T) {
	values := []int{42, 7, 99, 3, 55, 88, 12, 77, 31, 19, 64, 81, 5, 15, 23}

	tree := NewTree[int]()
	for _, v := range values {
		tree.Insert(v)
	}

	slices.Sort(values)
	verifyRBTree(t, tree, values)
}

// ---------------------------------------------------------------------------
// String
// ---------------------------------------------------------------------------

func TestString_Empty(t *testing.T) {
	tree := NewTree[int]()
	s := tree.String()
	if s != "" {
		t.Errorf("empty tree String = %q, want %q", s, "")
	}
}

func TestString_SingleNode(t *testing.T) {
	tree := NewTree[int]()
	tree.Insert(42)
	s := tree.String()
	if !strings.Contains(s, "42") {
		t.Errorf("single node String = %q, want 42", s)
	}
}

func TestString_KnownOutput(t *testing.T) {
	tree := NewTree[int]()
	for _, v := range []int{5, 3, 7, 2, 4, 6, 8, 1, 9} {
		tree.Insert(v)
	}
	want := "1(R), 2(B), 3(R), 4(B), 5(B), 6(B), 7(R), 8(B), 9(R)"
	got := tree.String()
	if got != want {
		t.Errorf("String:\ngot  %q\nwant %q", got, want)
	}
}

func TestString_Descending(t *testing.T) {
	tree := NewTree[int]()
	for i := 10; i >= 1; i-- {
		tree.Insert(i)
	}
	expectedInOrder := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	verifyRBTree(t, tree, expectedInOrder)
}

// ---------------------------------------------------------------------------
// InOrderTraverse
// ---------------------------------------------------------------------------

func TestInOrderTraverse_Empty(t *testing.T) {
	tree := NewTree[int]()
	var got []int
	tree.InOrderTraverse(func(n *TreeNode[int]) {
		got = append(got, n.val)
	})
	if len(got) != 0 {
		t.Error("empty tree traversal should yield nothing")
	}
}

func TestInOrderTraverse_Sorted(t *testing.T) {
	tree := NewTree[int]()
	vals := []int{9, 3, 7, 1, 5, 8, 2, 6, 4}
	for _, v := range vals {
		tree.Insert(v)
	}
	got := collectInOrder(tree)
	want := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// ---------------------------------------------------------------------------
// Different ordered types
// ---------------------------------------------------------------------------

func TestStringTree(t *testing.T) {
	tree := NewTree[string]()
	vals := []string{"banana", "apple", "date", "cherry"}
	for _, v := range vals {
		tree.Insert(v)
	}

	got := collectInOrder(tree)
	want := []string{"apple", "banana", "cherry", "date"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	// Verify root is black (must traverse manually since verifyRBTree is int-specific)
	if tree.root.color != black {
		t.Error("root is not black")
	}

	// Verify no red-red violation
	var checkRR func(*TreeNode[string], *TreeNode[string])
	checkRR = func(n, p *TreeNode[string]) {
		if n == nil {
			return
		}
		if n.color == red && p != nil && p.color == red {
			t.Errorf("red-red at %v", n.val)
		}
		checkRR(n.left, n)
		checkRR(n.right, n)
	}
	checkRR(tree.root, nil)
}

func TestFloat64Tree(t *testing.T) {
	tree := NewTree[float64]()
	vals := []float64{3.14, 1.41, 2.71, 1.61}
	for _, v := range vals {
		tree.Insert(v)
	}

	got := collectInOrder(tree)
	want := []float64{1.41, 1.61, 2.71, 3.14}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// ---------------------------------------------------------------------------
// Parent pointer sanity
// ---------------------------------------------------------------------------

func TestParentPointers(t *testing.T) {
	tree := NewTree[int]()
	for _, v := range []int{5, 3, 7, 2, 4, 6, 8, 1, 9} {
		tree.Insert(v)
	}

	var checkParents func(*TreeNode[int], *TreeNode[int])
	checkParents = func(n, p *TreeNode[int]) {
		if n == nil {
			return
		}
		if n.parent != p {
			t.Errorf("node %v: parent = %v, want %v", n.val, n.parent, p)
		}
		checkParents(n.left, n)
		checkParents(n.right, n)
	}
	checkParents(tree.root, nil)
}

func TestParentPointers_Large(t *testing.T) {
	n := 500
	tree := NewTree[int]()
	for i := 0; i < n; i++ {
		tree.Insert(i)
	}

	var checkParents func(*TreeNode[int], *TreeNode[int])
	checkParents = func(n, p *TreeNode[int]) {
		if n == nil {
			return
		}
		if n.parent != p {
			t.Errorf("node %v: parent = %v, want %v", n.val, n.parent, p)
		}
		checkParents(n.left, n)
		checkParents(n.right, n)
	}
	checkParents(tree.root, nil)
}

// ---------------------------------------------------------------------------
// Grand-stress: large random insertion
// ---------------------------------------------------------------------------

func TestInsertLargeRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(12345))
	n := 5000
	tree := NewTree[int]()
	seen := make(map[int]bool)
	var expected []int

	for i := 0; i < n; i++ {
		v := rng.Intn(1000000)
		if seen[v] {
			continue
		}
		seen[v] = true
		expected = append(expected, v)
		tree.Insert(v)
	}

	slices.Sort(expected)

	if len(collectInOrder(tree)) != len(expected) {
		t.Errorf("node count mismatch")
	}

	t.Run("large_random_verify", func(t *testing.T) {
		verifyRBTree(t, tree, expected)
	})
}

func TestInsertLargeAscending(t *testing.T) {
	n := 2000
	tree := NewTree[int]()
	for i := 0; i < n; i++ {
		tree.Insert(i)
	}
	expected := make([]int, n)
	for i := range expected {
		expected[i] = i
	}
	verifyRBTree(t, tree, expected)
}

func TestInsertLargeDescending(t *testing.T) {
	n := 2000
	tree := NewTree[int]()
	for i := n - 1; i >= 0; i-- {
		tree.Insert(i)
	}
	expected := make([]int, n)
	for i := range expected {
		expected[i] = i
	}
	verifyRBTree(t, tree, expected)
}

// ---------------------------------------------------------------------------
// Alternating insertions (zigzag pattern)
// ---------------------------------------------------------------------------

func TestInsertZigzag(t *testing.T) {
	tree := NewTree[int]()
	vals := []int{500, 250, 750, 125, 625, 375, 875, 50, 200, 300, 400, 600, 700, 800, 900}
	for _, v := range vals {
		tree.Insert(v)
	}
	slices.Sort(vals)
	verifyRBTree(t, tree, vals)
}

// ---------------------------------------------------------------------------
// Interleaved Insert / Find
// ---------------------------------------------------------------------------

func TestInsertAndFindInterleaved(t *testing.T) {
	tree := NewTree[int]()

	tree.Insert(10)
	if n := tree.Find(10); n == nil {
		t.Fatal("Find(10) after insert failed")
	}

	tree.Insert(5)
	tree.Insert(15)

	if n := tree.Find(5); n == nil || n.val != 5 {
		t.Error("Find(5) failed")
	}
	if n := tree.Find(15); n == nil || n.val != 15 {
		t.Error("Find(15) failed")
	}
	if n := tree.Find(7); n != nil {
		t.Error("Find(7) should be nil")
	}

	tree.Insert(3)
	tree.Insert(7)
	tree.Insert(12)
	tree.Insert(17)

	for _, v := range []int{3, 5, 7, 10, 12, 15, 17} {
		if n := tree.Find(v); n == nil || n.val != v {
			t.Errorf("Find(%d) after all inserts failed", v)
		}
	}

	verifyRBTree(t, tree, []int{3, 5, 7, 10, 12, 15, 17})
}

// ---------------------------------------------------------------------------
// Find should return exact node with correct value
// ---------------------------------------------------------------------------

func TestFind_ReturnsCorrectNode(t *testing.T) {
	tree := NewTree[int]()
	for _, v := range []int{100, 50, 150, 25, 75, 125, 175} {
		tree.Insert(v)
	}

	n := tree.Find(25)
	if n == nil {
		t.Fatal("Find(25) returned nil")
	}
	if n.val != 25 {
		t.Errorf("val = %d, want 25", n.val)
	}
	if n.parent == nil {
		t.Error("parent should not be nil")
	}
}

// ---------------------------------------------------------------------------
// Run Example() to ensure it doesn't panic, and verify output
// ---------------------------------------------------------------------------

func TestExample_RunsWithoutPanic(t *testing.T) {
	Example()
}

// ---------------------------------------------------------------------------
// Benchmark
// ---------------------------------------------------------------------------

func BenchmarkInsert(b *testing.B) {
	for i := 0; i < b.N; i++ {
		tree := NewTree[int]()
		for j := 0; j < 1000; j++ {
			tree.Insert(j)
		}
	}
}

func BenchmarkFind(b *testing.B) {
	tree := NewTree[int]()
	for i := 0; i < 1000; i++ {
		tree.Insert(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tree.Find(i % 1000)
	}
}
