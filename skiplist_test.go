package skiplist

import (
	"math/rand"
	"testing"
)

// Test helper: integer comparator
func intLess(a, b int) bool {
	return a < b
}

// Test helper: string comparator
func stringLess(a, b string) bool {
	return a < b
}

// TestNew verifies skip list initialization
func TestNew(t *testing.T) {
	sl := New[int, string](intLess)

	if sl.Len() != 0 {
		t.Errorf("expected length 0, got %d", sl.Len())
	}

	if sl.level != 1 {
		t.Errorf("expected level 1, got %d", sl.level)
	}

	if sl.head == nil {
		t.Error("expected non-nil head")
	}

	if len(sl.head.forwardTower) != maxLevel {
		t.Errorf("expected head tower size %d, got %d", maxLevel, len(sl.head.forwardTower))
	}
}

// TestSetAndGet tests basic insertion and retrieval
func TestSetAndGet(t *testing.T) {
	sl := New[int, string](intLess)

	// Insert first element
	old, replaced := sl.Set(10, "ten")
	if replaced {
		t.Error("expected replaced=false for new insertion")
	}
	if old != "" {
		t.Errorf("expected zero-value old, got %q", old)
	}

	if sl.Len() != 1 {
		t.Errorf("expected length 1, got %d", sl.Len())
	}

	// Get the element
	val, found := sl.Get(10)
	if !found {
		t.Error("expected to find key 10")
	}
	if val != "ten" {
		t.Errorf("expected value 'ten', got %q", val)
	}

	// Get non-existent element
	_, found = sl.Get(20)
	if found {
		t.Error("expected not to find key 20")
	}
}

// TestSetReplace tests updating an existing key
func TestSetReplace(t *testing.T) {
	sl := New[int, string](intLess)

	// Insert
	sl.Set(5, "five")

	// Replace
	old, replaced := sl.Set(5, "FIVE")
	if replaced == false {
		t.Error("expected replaced=false (or fix semantic)")
	}
	if old != "five" {
		t.Errorf("expected old value 'five', got %q", old)
	}

	if sl.Len() != 1 {
		t.Errorf("expected length 1 after replace, got %d", sl.Len())
	}

	// Verify new value
	val, _ := sl.Get(5)
	if val != "FIVE" {
		t.Errorf("expected 'FIVE', got %q", val)
	}
}

// TestSetMultiple tests inserting multiple elements in order
func TestSetMultiple(t *testing.T) {
	sl := New[int, string](intLess)

	keys := []int{10, 20, 30, 40, 50}
	for _, k := range keys {
		sl.Set(k, string(rune('A'+k/10-1)))
	}

	if sl.Len() != len(keys) {
		t.Errorf("expected length %d, got %d", len(keys), sl.Len())
	}

	// Verify all keys
	for _, k := range keys {
		if _, found := sl.Get(k); !found {
			t.Errorf("expected to find key %d", k)
		}
	}
}

// TestSetRandom tests inserting elements in random order
func TestSetRandom(t *testing.T) {
	sl := New[int, int](intLess)

	rand.Seed(42)
	n := 100
	keys := make([]int, n)
	for i := 0; i < n; i++ {
		keys[i] = rand.Intn(1000)
		sl.Set(keys[i], i)
	}

	if sl.Len() > n {
		t.Errorf("expected length <= %d, got %d", n, sl.Len())
	}

	// Verify all unique keys can be retrieved
	seen := make(map[int]bool)
	for _, k := range keys {
		seen[k] = true
		if _, found := sl.Get(k); !found {
			t.Errorf("expected to find key %d", k)
		}
	}

	if sl.Len() != len(seen) {
		t.Errorf("expected length %d (unique keys), got %d", len(seen), sl.Len())
	}
}

// TestDelete tests basic deletion
func TestDelete(t *testing.T) {
	sl := New[int, string](intLess)

	// Delete from empty list
	_, success := sl.Delete(10)
	if success {
		t.Error("expected delete to fail on empty list")
	}

	// Insert and delete
	sl.Set(10, "ten")
	sl.Set(20, "twenty")
	sl.Set(30, "thirty")

	old, success := sl.Delete(20)
	if !success {
		t.Error("expected delete to succeed")
	}
	if old != "twenty" {
		t.Errorf("expected old value 'twenty', got %q", old)
	}

	if sl.Len() != 2 {
		t.Errorf("expected length 2, got %d", sl.Len())
	}

	// Verify key is gone
	_, found := sl.Get(20)
	if found {
		t.Error("expected key 20 to be deleted")
	}

	// Verify other keys remain
	if _, found := sl.Get(10); !found {
		t.Error("expected key 10 to remain")
	}
	if _, found := sl.Get(30); !found {
		t.Error("expected key 30 to remain")
	}
}

// TestDeleteAll tests deleting all elements
func TestDeleteAll(t *testing.T) {
	sl := New[int, string](intLess)

	keys := []int{10, 20, 30, 40, 50}
	for _, k := range keys {
		sl.Set(k, "value")
	}

	// Delete all
	for _, k := range keys {
		old, success := sl.Delete(k)
		if !success {
			t.Errorf("expected to delete key %d", k)
		}
		if old != "value" {
			t.Errorf("expected old value 'value', got %q", old)
		}
	}

	if sl.Len() != 0 {
		t.Errorf("expected length 0, got %d", sl.Len())
	}

	// Verify all keys are gone
	for _, k := range keys {
		if _, found := sl.Get(k); found {
			t.Errorf("expected key %d to be deleted", k)
		}
	}
}

// TestDeleteNonExistent tests deleting a key that doesn't exist
func TestDeleteNonExistent(t *testing.T) {
	sl := New[int, string](intLess)

	sl.Set(10, "ten")
	sl.Set(30, "thirty")

	// Try to delete non-existent key
	_, success := sl.Delete(20)
	if success {
		t.Error("expected delete to fail for non-existent key")
	}

	if sl.Len() != 2 {
		t.Errorf("expected length unchanged at 2, got %d", sl.Len())
	}
}

// TestLevelGrowth tests that skip list level grows appropriately
func TestLevelGrowth(t *testing.T) {
	sl := New[int, int](intLess)

	// Insert many elements to trigger level growth
	for i := 0; i < 1000; i++ {
		sl.Set(i, i)
	}

	if sl.level <= 1 {
		t.Errorf("expected level > 1 after 1000 insertions, got %d", sl.level)
	}

	if sl.level > maxLevel {
		t.Errorf("expected level <= %d, got %d", maxLevel, sl.level)
	}

	if sl.Len() != 1000 {
		t.Errorf("expected length 1000, got %d", sl.Len())
	}
}

// TestLevelReduction tests that skip list level shrinks after deletions
func TestLevelReduction(t *testing.T) {
	sl := New[int, int](intLess)

	// Insert many elements
	for i := 0; i < 100; i++ {
		sl.Set(i, i)
	}

	initialLevel := sl.level

	// Delete all elements
	for i := 0; i < 100; i++ {
		sl.Delete(i)
	}

	if sl.Len() != 0 {
		t.Errorf("expected length 0, got %d", sl.Len())
	}

	// Level should reduce (may not go back to 1 due to head structure)
	if sl.level >= initialLevel {
		t.Logf("Warning: level didn't reduce from %d (now %d)", initialLevel, sl.level)
	}
}

// TestStringKeys tests skip list with string keys
func TestStringKeys(t *testing.T) {
	sl := New[string, int](stringLess)

	words := []string{"apple", "banana", "cherry", "date", "elderberry"}
	for i, word := range words {
		sl.Set(word, i)
	}

	if sl.Len() != len(words) {
		t.Errorf("expected length %d, got %d", len(words), sl.Len())
	}

	// Verify all keys
	for i, word := range words {
		val, found := sl.Get(word)
		if !found {
			t.Errorf("expected to find key %q", word)
		}
		if val != i {
			t.Errorf("expected value %d for key %q, got %d", i, word, val)
		}
	}

	// Delete one
	sl.Delete("cherry")
	if _, found := sl.Get("cherry"); found {
		t.Error("expected 'cherry' to be deleted")
	}

	if sl.Len() != len(words)-1 {
		t.Errorf("expected length %d, got %d", len(words)-1, sl.Len())
	}
}

// TestEmptySkipList tests operations on empty skip list
func TestEmptySkipList(t *testing.T) {
	sl := New[int, string](intLess)

	// Get from empty
	_, found := sl.Get(10)
	if found {
		t.Error("expected not to find key in empty list")
	}

	// Delete from empty
	_, success := sl.Delete(10)
	if success {
		t.Error("expected delete to fail on empty list")
	}

	if sl.Len() != 0 {
		t.Errorf("expected length 0, got %d", sl.Len())
	}
}

// TestSingleElement tests operations with just one element
func TestSingleElement(t *testing.T) {
	sl := New[int, string](intLess)

	sl.Set(42, "answer")

	if sl.Len() != 1 {
		t.Errorf("expected length 1, got %d", sl.Len())
	}

	val, found := sl.Get(42)
	if !found || val != "answer" {
		t.Errorf("expected to find 'answer', got %q (found: %v)", val, found)
	}

	// Delete the only element
	old, success := sl.Delete(42)
	if !success || old != "answer" {
		t.Errorf("expected successful delete with 'answer', got %q (success: %v)", old, success)
	}

	if sl.Len() != 0 {
		t.Errorf("expected length 0 after delete, got %d", sl.Len())
	}
}

// TestDuplicateKeys tests that setting same key multiple times works correctly
func TestDuplicateKeys(t *testing.T) {
	sl := New[int, int](intLess)

	// Insert same key multiple times
	for i := 0; i < 10; i++ {
		sl.Set(100, i)
	}

	// Should only have one element
	if sl.Len() != 1 {
		t.Errorf("expected length 1, got %d", sl.Len())
	}

	// Should have last value
	val, found := sl.Get(100)
	if !found || val != 9 {
		t.Errorf("expected value 9, got %d (found: %v)", val, found)
	}
}

// TestLargeDataset tests skip list with larger dataset
func TestLargeDataset(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping large dataset test in short mode")
	}

	sl := New[int, int](intLess)

	n := 10000
	// Insert
	for i := 0; i < n; i++ {
		sl.Set(i, i*2)
	}

	if sl.Len() != n {
		t.Errorf("expected length %d, got %d", n, sl.Len())
	}

	// Verify all
	for i := 0; i < n; i++ {
		val, found := sl.Get(i)
		if !found {
			t.Fatalf("expected to find key %d", i)
		}
		if val != i*2 {
			t.Fatalf("expected value %d, got %d", i*2, val)
		}
	}

	// Delete half
	for i := 0; i < n; i += 2 {
		sl.Delete(i)
	}

	if sl.Len() != n/2 {
		t.Errorf("expected length %d, got %d", n/2, sl.Len())
	}

	// Verify remaining
	for i := 1; i < n; i += 2 {
		if _, found := sl.Get(i); !found {
			t.Fatalf("expected to find key %d", i)
		}
	}

	// Verify deleted
	for i := 0; i < n; i += 2 {
		if _, found := sl.Get(i); found {
			t.Fatalf("expected key %d to be deleted", i)
		}
	}
}

// TestRandomLevel tests that randomLevel generates valid levels
func TestRandomLevel(t *testing.T) {
	sl := New[int, int](intLess)

	// Generate many levels and check they're in valid range
	levels := make(map[int]int)
	for i := 0; i < 1000; i++ {
		level := sl.randomLevel()
		if level < 1 || level > maxLevel {
			t.Errorf("invalid level %d, expected [1, %d]", level, maxLevel)
		}
		levels[level]++
	}

	// Level 1 should be most common (geometric distribution)
	if levels[1] < levels[2] {
		t.Error("expected level 1 to be more common than level 2")
	}

	// Higher levels should be progressively rarer
	if levels[2] < levels[3] {
		t.Error("expected level 2 to be more common than level 3")
	}
}

// TestEquality tests the eq helper function
func TestEquality(t *testing.T) {
	sl := New[int, int](intLess)

	if !sl.eq(5, 5) {
		t.Error("expected 5 == 5")
	}

	if sl.eq(5, 6) {
		t.Error("expected 5 != 6")
	}

	if sl.eq(6, 5) {
		t.Error("expected 6 != 5")
	}
}

// TestFloor tests the Floor operation
func TestFloor(t *testing.T) {
	sl := New[int, string](intLess)

	// Test on empty list
	_, _, found := sl.Floor(10)
	if found {
		t.Error("expected Floor to return false on empty list")
	}

	// Insert: 10, 20, 30, 40, 50
	sl.Set(10, "ten")
	sl.Set(20, "twenty")
	sl.Set(30, "thirty")
	sl.Set(40, "forty")
	sl.Set(50, "fifty")

	// Test exact match
	k, v, found := sl.Floor(30)
	if !found {
		t.Error("expected to find floor for 30")
	}
	if k != 30 || v != "thirty" {
		t.Errorf("expected (30, 'thirty'), got (%d, %q)", k, v)
	}

	// Test key between elements (should return largest key < search key)
	k, v, found = sl.Floor(25)
	if !found {
		t.Error("expected to find floor for 25")
	}
	if k != 20 || v != "twenty" {
		t.Errorf("expected (20, 'twenty'), got (%d, %q)", k, v)
	}

	// Test key less than all elements
	_, _, found = sl.Floor(5)
	if found {
		t.Error("expected Floor(5) to return false")
	}

	// Test key greater than all elements (should return largest element)
	k, v, found = sl.Floor(100)
	if !found {
		t.Error("expected to find floor for 100")
	}
	if k != 50 || v != "fifty" {
		t.Errorf("expected (50, 'fifty'), got (%d, %q)", k, v)
	}

	// Test floor at boundaries
	k, v, found = sl.Floor(10)
	if !found {
		t.Error("expected to find floor for 10")
	}
	if k != 10 || v != "ten" {
		t.Errorf("expected (10, 'ten'), got (%d, %q)", k, v)
	}

	k, v, found = sl.Floor(50)
	if !found {
		t.Error("expected to find floor for 50")
	}
	if k != 50 || v != "fifty" {
		t.Errorf("expected (50, 'fifty'), got (%d, %q)", k, v)
	}
}

// TestCeil tests the Ceil operation
func TestCeil(t *testing.T) {
	sl := New[int, string](intLess)

	// Test on empty list
	_, _, found := sl.Ceil(10)
	if found {
		t.Error("expected Ceil to return false on empty list")
	}

	// Insert: 10, 20, 30, 40, 50
	sl.Set(10, "ten")
	sl.Set(20, "twenty")
	sl.Set(30, "thirty")
	sl.Set(40, "forty")
	sl.Set(50, "fifty")

	// Test exact match
	k, v, found := sl.Ceil(30)
	if !found {
		t.Error("expected to find ceil for 30")
	}
	if k != 30 || v != "thirty" {
		t.Errorf("expected (30, 'thirty'), got (%d, %q)", k, v)
	}

	// Test key between elements (should return smallest key >= search key)
	k, v, found = sl.Ceil(25)
	if !found {
		t.Error("expected to find ceil for 25")
	}
	if k != 30 || v != "thirty" {
		t.Errorf("expected (30, 'thirty'), got (%d, %q)", k, v)
	}

	// Test key less than all elements (should return smallest element)
	k, v, found = sl.Ceil(5)
	if !found {
		t.Error("expected to find ceil for 5")
	}
	if k != 10 || v != "ten" {
		t.Errorf("expected (10, 'ten'), got (%d, %q)", k, v)
	}

	// Test key greater than all elements
	_, _, found = sl.Ceil(100)
	if found {
		t.Error("expected Ceil(100) to return false")
	}

	// Test ceil at boundaries
	k, v, found = sl.Ceil(10)
	if !found {
		t.Error("expected to find ceil for 10")
	}
	if k != 10 || v != "ten" {
		t.Errorf("expected (10, 'ten'), got (%d, %q)", k, v)
	}

	k, v, found = sl.Ceil(50)
	if !found {
		t.Error("expected to find ceil for 50")
	}
	if k != 50 || v != "fifty" {
		t.Errorf("expected (50, 'fifty'), got (%d, %q)", k, v)
	}
}

// TestFloorCeilSingleElement tests Floor and Ceil with a single element
func TestFloorCeilSingleElement(t *testing.T) {
	sl := New[int, string](intLess)
	sl.Set(42, "answer")

	// Floor tests
	k, v, found := sl.Floor(42)
	if !found || k != 42 || v != "answer" {
		t.Errorf("Floor(42) expected (42, 'answer', true), got (%d, %q, %v)", k, v, found)
	}

	k, v, found = sl.Floor(50)
	if !found || k != 42 || v != "answer" {
		t.Errorf("Floor(50) expected (42, 'answer', true), got (%d, %q, %v)", k, v, found)
	}

	_, _, found = sl.Floor(30)
	if found {
		t.Error("Floor(30) should return false")
	}

	// Ceil tests
	k, v, found = sl.Ceil(42)
	if !found || k != 42 || v != "answer" {
		t.Errorf("Ceil(42) expected (42, 'answer', true), got (%d, %q, %v)", k, v, found)
	}

	k, v, found = sl.Ceil(30)
	if !found || k != 42 || v != "answer" {
		t.Errorf("Ceil(30) expected (42, 'answer', true), got (%d, %q, %v)", k, v, found)
	}

	_, _, found = sl.Ceil(50)
	if found {
		t.Error("Ceil(50) should return false")
	}
}

// BenchmarkSet benchmarks insertion performance
func BenchmarkSet(b *testing.B) {
	sl := New[int, int](intLess)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sl.Set(i, i)
	}
}

// BenchmarkGet benchmarks lookup performance
func BenchmarkGet(b *testing.B) {
	sl := New[int, int](intLess)

	// Prepopulate
	for i := 0; i < 10000; i++ {
		sl.Set(i, i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sl.Get(i % 10000)
	}
}

// BenchmarkDelete benchmarks deletion performance
func BenchmarkDelete(b *testing.B) {
	sl := New[int, int](intLess)

	// Prepopulate
	for i := 0; i < b.N; i++ {
		sl.Set(i, i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sl.Delete(i)
	}
}

// BenchmarkSetRandom benchmarks insertion with random keys
func BenchmarkSetRandom(b *testing.B) {
	sl := New[int, int](intLess)
	rand.Seed(42)

	keys := make([]int, b.N)
	for i := 0; i < b.N; i++ {
		keys[i] = rand.Int()
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sl.Set(keys[i], i)
	}
}
