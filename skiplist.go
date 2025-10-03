// Package skiplist implements a generic skip list data structure.
// Skip lists are probabilistic data structures that provide O(log n) average-case
// time complexity for search, insertion, and deletion operations.
package skiplist

import (
	"math/rand"
)

const (
	// maxLevel is the maximum height the skip list can grow to.
	// 32 levels can support up to 2^32 elements efficiently.
	maxLevel = 32

	// p is the promotion probability used in the geometric distribution.
	// A value of 0.25 means each level has approximately 1/4 the nodes of the level below,
	// providing optimal balance between search time and memory usage.
	p = 0.25
)

// SkipList is a generic probabilistic data structure that maintains a sorted collection
// of key-value pairs. It provides O(log n) average-case complexity for search, insert, and delete.
//
// Type parameters:
//   - K: the key type (must be comparable via the less function)
//   - V: the value type (can be any type)
type SkipList[K any, V any] struct {
	less   func(a, b K) bool // comparator function for keys
	level  int               // current maximum level of the skip list
	length int               // number of elements in the skip list
	head   *node[K, V]       // sentinel head node with maxLevel-sized tower
}

// node represents a single element in the skip list.
// Each node contains a key-value pair and a tower of forward pointers.
type node[K any, V any] struct {
	key          K             // the key for this node
	value        V             // the value associated with the key
	forwardTower []*node[K, V] // array of forward pointers at each level
}

// New creates a new empty skip list with the given comparison function.
// The less function should return true if a < b according to the desired ordering.
//
// Example:
//
//	sl := skiplist.New[int, string](func(a, b int) bool { return a < b })
func New[K any, V any](less func(a, b K) bool) *SkipList[K, V] {
	return &SkipList[K, V]{
		less:  less,
		level: 1,
		head:  &node[K, V]{forwardTower: make([]*node[K, V], maxLevel)},
	}
}

// eq checks if two keys are equal by verifying that neither is less than the other.
// This is necessary because we only have a "less than" comparator, not an equality operator.
func (sl *SkipList[K, V]) eq(a, b K) bool {
	return !sl.less(a, b) && !sl.less(b, a)
}

// randomLevel generates a random level for a new node using geometric distribution.
// With probability p=0.25, a node is promoted to the next level.
// This creates a pyramid structure where each level has approximately 1/4 the nodes
// of the level below it.
//
// The expected number of levels for n elements is log₄(n).
func (sl *SkipList[K, V]) randomLevel() int {
	level := 1
	for level <= maxLevel {
		// 75% chance to stop (return current level)
		// 25% chance to continue (promote to next level)
		if rand.Float32() >= p {
			break
		}

		level++
	}

	return level
}

// predecessors finds the rightmost node at each level that comes before the given key.
// It returns an array where update[i] contains the node whose forward pointer at level i
// should be updated when inserting/deleting the key.
//
// The search proceeds top-down, moving right when possible (when next node's key < search key),
// and down when blocked (when next node's key >= search key or is nil).
func (sl *SkipList[K, V]) predecessors(key K) []*node[K, V] {
	head := sl.head
	update := make([]*node[K, V], maxLevel)

	// Start from the highest level and work down to level 0
	for lvl := sl.level - 1; lvl >= 0; lvl-- {
		// Move right while we can (while next node's key < search key)
		for head.forwardTower[lvl] != nil && sl.less(head.forwardTower[lvl].key, key) {
			head = head.forwardTower[lvl]
		}

		// Record the rightmost node at this level before the search key
		update[lvl] = head
	}

	return update
}

// Len returns the number of elements in the skip list.
func (sl *SkipList[K, V]) Len() int { return sl.length }

// Get retrieves the value associated with the given key.
// Returns (value, true) if the key exists, or (zero-value, false) if not found.
//
// Time complexity: O(log n) average case.
func (sl *SkipList[K, V]) Get(key K) (V, bool) {
	// Find the predecessor at level 0 (closest node before key)
	x := sl.predecessors(key)[0]

	// Check if the next node contains our key
	if x.forwardTower[0] != nil && sl.eq(x.forwardTower[0].key, key) {
		return x.forwardTower[0].value, true
	}

	// Key not found, return zero value
	var none V
	return none, false
}

// Set inserts or updates a key-value pair in the skip list.
// If the key already exists, it updates the value and returns (old_value, true).
// If the key is new, it inserts the pair and returns (zero-value, false).
//
// Time complexity: O(log n) average case.
func (sl *SkipList[K, V]) Set(key K, val V) (old V, replaced bool) {
	// Find the update path - nodes to update at each level
	prevs := sl.predecessors(key)
	prevNode := prevs[0]

	// Check if key already exists (update case)
	if prevNode.forwardTower[0] != nil && sl.eq(prevNode.forwardTower[0].key, key) {
		old = prevNode.forwardTower[0].value
		prevNode.forwardTower[0].value = val
		return old, true
	}

	// Key doesn't exist, insert new node
	numOfLevels := sl.randomLevel()
	newNode := &node[K, V]{
		key:          key,
		value:        val,
		forwardTower: make([]*node[K, V], numOfLevels),
	}

	// If new node is taller than current skip list, initialize upper levels
	// to point from head (since we didn't traverse those levels in predecessors)
	if numOfLevels > sl.level {
		for i := sl.level; i < numOfLevels; i++ {
			prevs[i] = sl.head
		}
	}

	// Insert the new node by updating forward pointers at each level
	for lvl := numOfLevels - 1; lvl >= 0; lvl-- {
		// New node points to what predecessor pointed to
		newNode.forwardTower[lvl] = prevs[lvl].forwardTower[lvl]
		// Predecessor now points to new node
		prevs[lvl].forwardTower[lvl] = newNode
	}

	// Update skip list metadata
	sl.level = max(sl.level, numOfLevels)
	sl.length++
	return old, false
}

// Delete removes the key-value pair with the given key from the skip list.
// Returns (old_value, true) if the key was found and deleted.
// Returns (zero-value, false) if the key was not found.
//
// Time complexity: O(log n) average case.
func (sl *SkipList[K, V]) Delete(key K) (old V, succ bool) {
	// Find the update path - nodes whose forward pointers need updating
	prevs := sl.predecessors(key)
	succ = false

	// Unlink the target node from all levels
	// Note: prevs[lvl] may be different nodes at different levels,
	// so we must check at each level if the next node is our target
	for lvl := sl.level - 1; lvl >= 0; lvl-- {
		if prevs[lvl].forwardTower[lvl] != nil &&
			sl.eq(prevs[lvl].forwardTower[lvl].key, key) {
			n := prevs[lvl].forwardTower[lvl]
			old = n.value
			succ = true
			// Bypass the target node
			prevs[lvl].forwardTower[lvl] = n.forwardTower[lvl]
		}
	}

	// Reduce skip list level if top levels are now empty
	// This happens when the tallest nodes are deleted
	for sl.level > 1 && sl.head.forwardTower[sl.level-1] == nil {
		sl.level--
	}

	// Only decrement length if we actually deleted something
	if succ {
		sl.length--
	}

	return old, succ
}

// Floor returns the largest key-value pair with key <= the given key.
// Returns (key, value, true) if found, or (zero-values, false) if all keys are greater than the search key.
//
// Time complexity: O(log n) average case.
func (sl *SkipList[K, V]) Floor(key K) (k K, v V, ok bool) {
	prev := sl.predecessors(key)[0]

	// Check for exact match first
	if prev.forwardTower[0] != nil && sl.eq(prev.forwardTower[0].key, key) {
		return prev.forwardTower[0].key, prev.forwardTower[0].value, true
	}

	// No exact match - return predecessor if it's not the head sentinel
	if prev != sl.head {
		return prev.key, prev.value, true
	}

	// All keys are greater than search key
	return k, v, false
}

// Ceil returns the smallest key-value pair with key >= the given key.
// Returns (key, value, true) if found, or (zero-values, false) if all keys are less than the search key.
//
// Time complexity: O(log n) average case.
func (sl *SkipList[K, V]) Ceil(key K) (k K, v V, ok bool) {
	prev := sl.predecessors(key)[0]

	// Check if there's a next node
	if prev.forwardTower[0] == nil {
		return k, v, false
	}

	// Return the next node (which is >= key)
	return prev.forwardTower[0].key, prev.forwardTower[0].value, true
}
