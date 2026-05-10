package link

import (
	"math/rand"
	"slices"
	"testing"
)

// ---------------------------------------------------------------------------
// Nil receiver behaviour
// ---------------------------------------------------------------------------

func TestNilReceiver_String(t *testing.T) {
	var list *Link[int] = nil
	s := list.String()
	if s != "" {
		t.Errorf("nil.String() = %q, want %q", s, "")
	}
}

func TestNilReceiver_Find(t *testing.T) {
	var list *Link[int] = nil
	if n := list.Find(42); n != nil {
		t.Error("nil.Find() should return nil")
	}
}

func TestNilReceiver_GetPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("nil.Get() should panic")
		}
	}()
	var list *Link[int] = nil
	list.Get()
}

func TestNilReceiver_SetPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("nil.Set() should panic")
		}
	}()
	var list *Link[int] = nil
	list.Set(1)
}

func TestNilReceiver_AddPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("nil.Add() should panic")
		}
	}()
	var list *Link[int] = nil
	list.Add(1)
}

// ---------------------------------------------------------------------------
// New with different comparable types
// ---------------------------------------------------------------------------

func TestNew_Bool(t *testing.T) {
	n := New(true)
	if n == nil {
		t.Fatal("New(true) returned nil")
	}
	if n.val != true {
		t.Errorf("val = %v, want true", n.val)
	}
	if n.next != nil {
		t.Error("next should be nil")
	}
}

func TestNew_Float64(t *testing.T) {
	n := New(3.14)
	if n == nil {
		t.Fatal("New(3.14) returned nil")
	}
	if n.val != 3.14 {
		t.Errorf("val = %v, want 3.14", n.val)
	}
	if n.next != nil {
		t.Error("next should be nil")
	}
}

func TestNew_String(t *testing.T) {
	n := New("hello")
	if n.val != "hello" {
		t.Errorf("val = %q, want %q", n.val, "hello")
	}
}

func TestNew_Int8(t *testing.T) {
	n := New(int8(127))
	if n.val != 127 {
		t.Errorf("val = %d, want 127", n.val)
	}
}

// ---------------------------------------------------------------------------
// Get / Set edge cases
// ---------------------------------------------------------------------------

func TestGet_AfterSetMultiple(t *testing.T) {
	n := New(10)
	n.Set(20)
	n.Set(30)
	if got := n.Get(); got != 30 {
		t.Errorf("after Set(30) Get() = %d, want 30", got)
	}
}

func TestGet_OnMiddleNode(t *testing.T) {
	head := New(1)
	head.Add(2, 3)
	middle := head.Find(2)
	if middle == nil {
		t.Fatal("Find(2) returned nil")
	}
	if got := middle.Get(); got != 2 {
		t.Errorf("middle.Get() = %d, want 2", got)
	}
}

func TestGet_OnLastNode(t *testing.T) {
	head := New(1)
	last := head.Add(2, 3)
	if got := last.Get(); got != 3 {
		t.Errorf("last.Get() = %d, want 3", got)
	}
}

func TestSet_DoesNotAffectNext(t *testing.T) {
	head := New(1)
	head.Add(2, 3)
	head.Set(100)
	// Changing head's value should not affect rest of list
	if head.next.val != 2 {
		t.Errorf("head.next.val = %d, want 2", head.next.val)
	}
	if head.next.next.val != 3 {
		t.Errorf("head.next.next.val = %d, want 3", head.next.next.val)
	}
}

func TestSet_DifferentTypes(t *testing.T) {
	n := New("old")
	n.Set("new")
	if n.val != "new" {
		t.Errorf("val = %q, want %q", n.val, "new")
	}
}

// ---------------------------------------------------------------------------
// Add edge cases
// ---------------------------------------------------------------------------

func TestAdd_SingleValue(t *testing.T) {
	head := New(1)
	returned := head.Add(2)
	if returned == nil {
		t.Fatal("Add(2) returned nil")
	}
	if returned.val != 2 {
		t.Errorf("returned.val = %d, want 2", returned.val)
	}
	if head.String() != "1 -> 2" {
		t.Errorf("String = %q, want %q", head.String(), "1 -> 2")
	}
}

func TestAdd_ManyValues(t *testing.T) {
	n := 1000
	head := New(0)
	last := head
	for i := 1; i < n; i++ {
		last = last.Add(i)
	}
	count := 0
	for cur := head; cur != nil; cur = cur.next {
		if cur.val != count {
			t.Fatalf("at position %d: val = %d, want %d", count, cur.val, count)
		}
		count++
	}
	if count != n {
		t.Errorf("node count = %d, want %d", count, n)
	}
}

func TestAdd_Chained(t *testing.T) {
	head := New(10)
	head.Add(20, 30).Add(40, 50)

	want := []int{10, 20, 30, 40, 50}
	var got []int
	for cur := head; cur != nil; cur = cur.next {
		got = append(got, cur.val)
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestAdd_ChainMultiple(t *testing.T) {
	head := New(1)
	head.Add(2).Add(3).Add(4, 5).Add(6)

	want := []int{1, 2, 3, 4, 5, 6}
	var got []int
	for cur := head; cur != nil; cur = cur.next {
		got = append(got, cur.val)
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestAdd_ReturnValueOnSingle(t *testing.T) {
	head := New(10)
	last := head.Add(20)
	if last.val != 20 {
		t.Errorf("Add(20) returned node with val %d, want 20", last.val)
	}
	if last.next != nil {
		t.Error("last node should have nil next")
	}
}

func TestAdd_ReturnValueOnMultiple(t *testing.T) {
	head := New(10)
	last := head.Add(20, 30, 40)
	if last.val != 40 {
		t.Errorf("Add(20,30,40) returned node with val %d, want 40", last.val)
	}
	if last.next != nil {
		t.Error("last node should have nil next")
	}
}

func TestAdd_AfterFind(t *testing.T) {
	head := New(1)
	head.Add(2, 3, 4, 5)

	// Find node 3, add more (Add always appends at the end)
	found := head.Find(3)
	if found == nil {
		t.Fatal("Find(3) returned nil")
	}
	found.Add(99, 100)

	want := []int{1, 2, 3, 4, 5, 99, 100}
	var got []int
	for cur := head; cur != nil; cur = cur.next {
		got = append(got, cur.val)
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestAdd_ZeroValues(t *testing.T) {
	head := New(1)
	head.Add(0, 0, 0)

	for i, want := range []int{1, 0, 0, 0} {
		cur := head
		for j := 0; j < i; j++ {
			cur = cur.next
		}
		if cur.val != want {
			t.Errorf("position %d: val = %d, want %d", i, cur.val, want)
		}
	}
}

func TestAdd_StringZeroValue(t *testing.T) {
	head := New("a")
	head.Add("", "b")
	if head.String() != "a ->  -> b" {
		t.Errorf("String = %q", head.String())
	}
}

// ---------------------------------------------------------------------------
// Find edge cases
// ---------------------------------------------------------------------------

func TestFind_OnSingleNodeList(t *testing.T) {
	head := New(42)
	if n := head.Find(42); n == nil {
		t.Error("Find(42) on single-node list returned nil")
	}
	if n := head.Find(0); n != nil {
		t.Error("Find(0) on single-node list should return nil")
	}
}

func TestFind_FirstOccurrenceOfDuplicate(t *testing.T) {
	head := New(1)
	head.Add(2, 2, 3, 2)

	found := head.Find(2)
	if found == nil {
		t.Fatal("Find(2) returned nil")
	}
	// The first 2 should be at position 1 (head.next)
	if found != head.next {
		t.Error("Find(2) did not return the first occurrence")
	}
	if found.val != 2 {
		t.Errorf("val = %d, want 2", found.val)
	}
	if found.next.val != 2 {
		t.Error("next node should be the second 2")
	}
}

func TestFind_ZeroValue(t *testing.T) {
	head := New(0)
	head.Add(1, 2)
	if n := head.Find(0); n == nil {
		t.Error("Find(0) should find the head node")
	}
}

func TestFind_EmptyString(t *testing.T) {
	head := New("")
	head.Add("a", "b")
	if n := head.Find(""); n == nil {
		t.Error("Find(\"\") should find the head node")
	}
}

func TestFind_NegativeInt(t *testing.T) {
	head := New(-5)
	head.Add(-3, -1, 0, 2)
	if n := head.Find(-3); n == nil || n.val != -3 {
		t.Error("Find(-3) failed")
	}
	if n := head.Find(-1); n == nil || n.val != -1 {
		t.Error("Find(-1) failed")
	}
	if n := head.Find(-99); n != nil {
		t.Error("Find(-99) should return nil")
	}
}

func TestFind_BoolValues(t *testing.T) {
	head := New(false)
	head.Add(true, false)
	if n := head.Find(false); n == nil || n != head {
		t.Error("Find(false) should return the head (first occurrence)")
	}
	if n := head.Find(true); n == nil || n.val != true {
		t.Error("Find(true) failed")
	}
}

func TestFind_OnLongList(t *testing.T) {
	n := 10000
	head := New(0)
	last := head
	for i := 1; i < n; i++ {
		last = last.Add(i)
	}
	for i := 0; i < n; i++ {
		if node := head.Find(i); node == nil || node.val != i {
			t.Fatalf("Find(%d) failed on long list", i)
		}
	}
	if node := head.Find(n); node != nil {
		t.Error("Find(n) should return nil for out-of-range value")
	}
}

// ---------------------------------------------------------------------------
// String edge cases
// ---------------------------------------------------------------------------

func TestString_SingleNode(t *testing.T) {
	n := New(42)
	if s := n.String(); s != "42" {
		t.Errorf("String() = %q, want %q", s, "42")
	}
}

func TestString_BoolList(t *testing.T) {
	head := New(true)
	head.Add(false, true)
	if s := head.String(); s != "true -> false -> true" {
		t.Errorf("String() = %q", s)
	}
}

func TestString_Float64List(t *testing.T) {
	head := New(3.14)
	head.Add(2.71, 1.41)
	if s := head.String(); s != "3.14 -> 2.71 -> 1.41" {
		t.Errorf("String() = %q", s)
	}
}

func TestString_LargeList(t *testing.T) {
	n := 100
	head := New(0)
	last := head
	for i := 1; i < n; i++ {
		last = last.Add(i)
	}
	s := head.String()
	if s == "" {
		t.Error("String() on large list should not be empty")
	}
}

func TestString_AfterSet(t *testing.T) {
	head := New("a")
	head.Add("b", "c")
	head.Find("b").Set("B")
	if s := head.String(); s != "a -> B -> c" {
		t.Errorf("String() = %q, want %q", s, "a -> B -> c")
	}
}

func TestString_AfterAddInMiddle(t *testing.T) {
	head := New(1)
	head.Add(2, 4)
	head.Find(2).Add(3)
	// Add always appends at the end, so 3 goes after 4
	if s := head.String(); s != "1 -> 2 -> 4 -> 3" {
		t.Errorf("String() = %q, want %q", s, "1 -> 2 -> 4 -> 3")
	}
}

// ---------------------------------------------------------------------------
// Structural integrity
// ---------------------------------------------------------------------------

func TestNextChain_Integrity(t *testing.T) {
	head := New(1)
	head.Add(2, 3, 4, 5)

	// Verify each node's next pointer
	if head.next == nil {
		t.Fatal("head.next is nil")
	}
	if head.next.val != 2 {
		t.Errorf("head.next.val = %d, want 2", head.next.val)
	}

	second := head.next
	if second.next == nil {
		t.Fatal("second.next is nil")
	}
	if second.next.val != 3 {
		t.Errorf("second.next.val = %d, want 3", second.next.val)
	}

	third := second.next
	if third.next == nil {
		t.Fatal("third.next is nil")
	}
	if third.next.val != 4 {
		t.Errorf("third.next.val = %d, want 4", third.next.val)
	}

	fourth := third.next
	if fourth.next == nil {
		t.Fatal("fourth.next is nil")
	}
	if fourth.next.val != 5 {
		t.Errorf("fourth.next.val = %d, want 5", fourth.next.val)
	}

	fifth := fourth.next
	if fifth.next != nil {
		t.Error("fifth.next should be nil")
	}
}

func TestAddReturnedNode_IsLastNode(t *testing.T) {
	head := New(1)
	last := head.Add(2, 3, 4)
	if last.next != nil {
		t.Error("returned node should be the last node (next == nil)")
	}
	// Add more after the returned "last" node
	newLast := last.Add(5)
	if head.String() != "1 -> 2 -> 3 -> 4 -> 5" {
		t.Errorf("String = %q", head.String())
	}
	if newLast.next != nil {
		t.Error("newLast.next should be nil")
	}
}

// ---------------------------------------------------------------------------
// Large list stress
// ---------------------------------------------------------------------------

func TestAddLargeNumberOfElements(t *testing.T) {
	n := 10000
	head := New(0)
	last := head
	for i := 1; i < n; i++ {
		last = last.Add(i)
	}
	count := 0
	for cur := head; cur != nil; cur = cur.next {
		count++
	}
	if count != n {
		t.Errorf("node count = %d, want %d", count, n)
	}
}

func TestFindInLargeList(t *testing.T) {
	n := 5000
	head := New(0)
	last := head
	for i := 1; i < n; i++ {
		last = last.Add(i)
	}
	for i := 0; i < n; i += 100 {
		if node := head.Find(i); node == nil || node.val != i {
			t.Errorf("Find(%d) in large list failed", i)
		}
	}
}

func TestLargeListString(t *testing.T) {
	n := 2000
	head := New(0)
	last := head
	for i := 1; i < n; i++ {
		last = last.Add(i)
	}
	s := head.String()
	if s == "" {
		t.Error("String should not be empty for large list")
	}
}

// ---------------------------------------------------------------------------
// Float64 operations (full CRUD)
// ---------------------------------------------------------------------------

func TestFloat64List(t *testing.T) {
	head := New(1.5)
	head.Add(2.5, 3.5)
	if head.Get() != 1.5 {
		t.Errorf("head.Get() = %v, want 1.5", head.Get())
	}
	head.Set(1.0)
	if head.Get() != 1.0 {
		t.Errorf("after Set, head.Get() = %v, want 1.0", head.Get())
	}
	if n := head.Find(2.5); n == nil || n.Get() != 2.5 {
		t.Error("Find(2.5) failed")
	}
	if n := head.Find(99.9); n != nil {
		t.Error("Find(99.9) should return nil")
	}
}

// ---------------------------------------------------------------------------
// Mixed operations
// ---------------------------------------------------------------------------

func TestFindAfterSetDoesNotBreakChain(t *testing.T) {
	head := New(10)
	head.Add(20, 30, 40)

	// Find node 20 and change its value
	head.Find(20).Set(25)
	if s := head.String(); s != "10 -> 25 -> 30 -> 40" {
		t.Errorf("String = %q, want %q", s, "10 -> 25 -> 30 -> 40")
	}

	// Can still find other nodes
	if head.Find(30) == nil {
		t.Error("Find(30) failed after Set")
	}
	if head.Find(10) == nil {
		t.Error("Find(10) failed after Set")
	}
}

// ---------------------------------------------------------------------------
// Randomised tests
// ---------------------------------------------------------------------------

func TestRandomSequence(t *testing.T) {
	rng := rand.New(rand.NewSource(99))
	n := 500
	head := New(rng.Intn(10000))
	vals := []int{head.val}
	last := head

	for i := 1; i < n; i++ {
		v := rng.Intn(10000)
		last = last.Add(v)
		vals = append(vals, v)
	}

	// Verify all values are findable
	for _, v := range vals {
		if head.Find(v) == nil {
			t.Errorf("Find(%d) failed in random sequence", v)
		}
	}

	// Verify length
	count := 0
	for cur := head; cur != nil; cur = cur.next {
		count++
	}
	if count != len(vals) {
		t.Errorf("node count = %d, want %d", count, len(vals))
	}
}

// ---------------------------------------------------------------------------
// Example runs without panic
// ---------------------------------------------------------------------------

func TestExample_RunsWithoutPanic(t *testing.T) {
	Example()
}

// ---------------------------------------------------------------------------
// Benchmark
// ---------------------------------------------------------------------------

func BenchmarkAdd(b *testing.B) {
	for i := 0; i < b.N; i++ {
		head := New(0)
		last := head
		for j := 1; j < 1000; j++ {
			last = last.Add(j)
		}
	}
}

func BenchmarkFind(b *testing.B) {
	head := New(0)
	last := head
	for i := 1; i < 1000; i++ {
		last = last.Add(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		head.Find(i % 1000)
	}
}

func BenchmarkString(b *testing.B) {
	head := New(0)
	last := head
	for i := 1; i < 500; i++ {
		last = last.Add(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = head.String()
	}
}
