package link

import (
	"fmt"
	"testing"
)

// TestNew tests the New function.
func TestNew(t *testing.T) {
	value := 42
	node := New(value)

	if node == nil {
		t.Fatal("New returned nil")
	}
	if node.val != value {
		t.Errorf("New(%d).val = %d; want %d", value, node.val, value)
	}
	if node.next != nil {
		t.Error("New().next should be nil initially")
	}
}

// TestAdd tests the Add method for appending values.
func TestAdd(t *testing.T) {
	headVal := 100
	head := New(headVal)

	// Test adding multiple values
	returnedNode := head.Add(200, 300, 400)

	// The returned node should be the one with the last added value (400)
	if returnedNode == nil {
		t.Fatal("Add should return the last added node")
	}
	if returnedNode.Get() != 400 {
		t.Errorf("Add(200, 300, 400) returned node with value %d; want 400", returnedNode.Get())
	}

	// Manually verify the structure of the list
	expectedValues := []int{100, 200, 300, 400}
	currentNode := head
	i := 0
	for currentNode != nil && i < len(expectedValues) {
		if currentNode.Get() != expectedValues[i] {
			t.Errorf("At position %d, got value %d; want %d", i, currentNode.Get(), expectedValues[i])
		}
		currentNode = currentNode.next
		i++
	}

	if i != len(expectedValues) {
		t.Errorf("Expected %d nodes, but found %d", len(expectedValues), i)
	}
	if currentNode != nil {
		t.Errorf("Expected end of list, but found more nodes")
	}

	// Test adding to an empty list (this is not directly possible with current API,
	// as you need a starting node, so we just test adding nothing to a node).
	singleNode := New(999)
	nilReturn := singleNode.Add() // Add nothing
	if nilReturn != singleNode {
		// Note: The current implementation returns the *last* node, which would be the original singleNode
		// if nothing is added. This is consistent behavior.
		if nilReturn.Get() != 999 {
			t.Errorf("Adding nothing should return the same node it started on if no change occurs")
		}
	}
	if singleNode.next != nil {
		t.Error("Adding nothing should not modify the list")
	}
}

// TestFind tests the Find method for existing and non-existing values.
func TestFind(t *testing.T) {
	head := New(100)
	head.Add(1000, 4243) // Results in [100, 1000, 4243]

	tests := []struct {
		name      string
		searchVal int
		found     bool
		wantValue int // The value of the node returned by Find (only checked if found is true)
	}{
		{"Find Head", 100, true, 100},
		{"Find Middle", 1000, true, 1000},
		{"Find Tail", 4243, true, 4243},
		{"Find Non-Existent", 9999, false, 0},                       // Value doesn't matter if not found
		{"Find Octal Example (Non-Existent)", 0o22002020, false, 0}, // 2950416 in decimal
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			foundNode := head.Find(tt.searchVal)

			if tt.found && foundNode == nil {
				t.Fatalf("Find(%d) should have found a node, but returned nil", tt.searchVal)
			}
			if !tt.found && foundNode != nil {
				t.Fatalf("Find(%d) should have returned nil, but found a node with value %d", tt.searchVal, foundNode.Get())
			}
			if tt.found && foundNode != nil && foundNode.Get() != tt.wantValue {
				t.Errorf("Find(%d) returned a node with value %d, want %d", tt.searchVal, foundNode.Get(), tt.wantValue)
			}

			// If a node was found, ensure its remaining string matches expectations
			if tt.found && foundNode != nil {
				var expectedTailStr string
				switch tt.searchVal {
				case 100:
					expectedTailStr = "100 -> 1000 -> 4243"
				case 1000:
					expectedTailStr = "1000 -> 4243"
				case 4243:
					expectedTailStr = "4243"
				}
				actualTailStr := foundNode.String()
				if actualTailStr != expectedTailStr {
					t.Errorf("Node found at %d, its tail string is '%s', want '%s'", tt.searchVal, actualTailStr, expectedTailStr)
				}
			}
		})
	}
}

// TestSetAndGet tests the Set and Get methods.
func TestSetAndGet(t *testing.T) {
	initialVal := 50
	newVal := 99

	node := New(initialVal)

	// Test initial Get
	if got := node.Get(); got != initialVal {
		t.Errorf("Initial Get() = %d; want %d", got, initialVal)
	}

	// Test Set
	node.Set(newVal)

	// Test Get after Set
	if got := node.Get(); got != newVal {
		t.Errorf("Get() after Set(%d) = %d; want %d", newVal, got, newVal)
	}
}

// TestString tests the String representation of the list.
func TestString(t *testing.T) {
	head := New("a")
	head.Add("b", "c") // Results in ["a", "b", "c"]

	expectedStr := "a -> b -> c"
	actualStr := head.String()

	if actualStr != expectedStr {
		t.Errorf("String() = %q; want %q", actualStr, expectedStr)
	}

	// Test single node
	singleNode := New("single")
	if singleNode.String() != "single" {
		t.Errorf("String() for single node = %q; want 'single'", singleNode.String())
	}

	// Test node that was part of a longer list (tailNode)
	// Its string representation should only include itself onwards
	middleNode := head.Find("b") // This should be the node with value "b"
	if middleNode == nil {
		t.Fatal("Could not find middle node 'b'")
	}
	if middleNode.String() != "b -> c" {
		t.Errorf("String() for middle node 'b' = %q; want 'b -> c'", middleNode.String())
	}
}

// TestFindWithDifferentTypes tests Find with different comparable types.
func TestFindWithDifferentTypes(t *testing.T) {
	// Test with strings
	stringHead := New("hello")
	stringHead.Add("world", "!")

	if stringHead.Find("world") == nil {
		t.Error("Find should work with strings")
	}
	if stringHead.Find("nonexistent") != nil {
		t.Error("Find should return nil for non-existent string")
	}

	// Test with booleans
	boolHead := New(true)
	boolHead.Add(false, true) // Results in [true, false, true]

	// Should find the first occurrence
	firstTrue := boolHead.Find(true)
	if firstTrue == nil || firstTrue.Get() != true {
		t.Error("Find should find the first boolean value")
	}

	foundFalse := boolHead.Find(false)
	if foundFalse == nil || foundFalse.Get() != false {
		t.Error("Find should find the boolean value 'false'")
	}
}

// TestAddEmpty tests adding an empty set of values.
func TestAddEmpty(t *testing.T) {
	head := New(1)
	originalTail := head.Add(2, 3) // List becomes [1, 2, 3], originalTail points to 3
	tailBefore := originalTail

	// Adding nothing should not change the list structure
	returnedFromEmptyAdd := head.Add()

	// The returned node from adding nothing should be the last node that existed before the call
	// In the current implementation, this is the node pointed to by 'tailBefore'
	if returnedFromEmptyAdd != tailBefore {
		t.Errorf("Add() (with no args) returned %v, want the last node from before the call %v", returnedFromEmptyAdd, tailBefore)
	}

	// The list structure should remain unchanged
	if head.String() != "1 -> 2 -> 3" {
		t.Errorf("List structure changed after Add() with no args: got %s", head.String())
	}
}

// Example function for documentation
func ExampleLink_Add() {
	head := New(100)
	head.Add(199, 123123, 1000, 31213213)
	fmt.Println(head.String())
	// Output: 100 -> 199 -> 123123 -> 1000 -> 31213213
}

// Example function demonstrating Find behavior
func ExampleLink_Find() {
	head := New("apple")
	head.Add("banana", "cherry", "date")

	node := head.Find("cherry")
	if node != nil {
		fmt.Println(node.String())
	}
	// Output: cherry -> date
}
