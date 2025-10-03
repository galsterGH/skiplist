// Package skiplist provides a generic skip list implementation with optional thread-safety.
//
// Skip lists are probabilistic data structures that maintain a sorted collection of
// key-value pairs with O(log n) average-case time complexity for search, insertion,
// and deletion operations. They are simpler to implement than balanced trees while
// providing comparable performance.
//
// # Basic Usage
//
// Create a skip list with a comparison function:
//
//	sl := skiplist.New[int, string](func(a, b int) bool { return a < b })
//	sl.Set(10, "ten")
//	sl.Set(20, "twenty")
//
//	value, found := sl.Get(10)  // "ten", true
//	sl.Delete(10)               // removes key 10
//
// # Thread-Safe Usage
//
// Use SafeSkipList for concurrent access:
//
//	ssl := skiplist.NewSafe[int, string](func(a, b int) bool { return a < b })
//
//	// Safe for concurrent access
//	go ssl.Set(1, "one")
//	go ssl.Get(1)
//
// # Range Queries
//
// Use Floor and Ceil for range queries:
//
//	sl.Set(10, "ten")
//	sl.Set(20, "twenty")
//	sl.Set(30, "thirty")
//
//	key, val, found := sl.Floor(25)  // Returns (20, "twenty", true)
//	key, val, found = sl.Ceil(25)    // Returns (30, "thirty", true)
//
// # Performance
//
// All operations have O(log n) average-case time complexity:
//   - Get: O(log n)
//   - Set: O(log n)
//   - Delete: O(log n)
//   - Floor/Ceil: O(log n)
//   - Len: O(1)
//
// Space complexity is O(n) with an average of 1.33 pointers per element when
// using the default promotion probability of 0.25.
//
// # Implementation Details
//
// The implementation uses a geometric distribution with probability p=0.25 for
// level generation, which provides optimal balance between search time and memory
// usage. The maximum height is limited to 32 levels, supporting up to 2^32 elements
// efficiently.
package skiplist
