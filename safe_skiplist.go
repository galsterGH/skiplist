package skiplist

import "sync"

// SafeSkipList is a thread-safe wrapper around SkipList using sync.RWMutex.
// It allows multiple concurrent readers or a single writer, making it ideal for
// read-heavy workloads where Get operations significantly outnumber Set/Delete operations.
//
// Type parameters:
//   - K: the key type (must be comparable via the less function)
//   - V: the value type (can be any type)
type SafeSkipList[K any, V any] struct {
	rwLock     sync.RWMutex    // Read-write lock for thread safety
	slInstance *SkipList[K, V] // Underlying skip list instance
}

// NewSafe creates a new thread-safe skip list with the given comparison function.
// The less function should return true if a < b according to the desired ordering.
//
// Example:
//
//	ssl := skiplist.NewSafe[int, string](func(a, b int) bool { return a < b })
func NewSafe[K any, V any](less func(a, b K) bool) *SafeSkipList[K, V] {
	return &SafeSkipList[K, V]{
		slInstance: New[K, V](less),
	}
}

// Len returns the number of elements in the skip list.
// This operation acquires a read lock, allowing concurrent reads.
//
// Time complexity: O(1)
func (ssl *SafeSkipList[K, V]) Len() int {
	ssl.rwLock.RLock()
	defer ssl.rwLock.RUnlock()
	return ssl.slInstance.Len()
}

// Get retrieves the value associated with the given key.
// Returns (value, true) if the key exists, or (zero-value, false) if not found.
// This operation acquires a read lock, allowing multiple concurrent Get calls.
//
// Time complexity: O(log n) average case.
func (ssl *SafeSkipList[K, V]) Get(key K) (val V, ok bool) {
	ssl.rwLock.RLock()
	defer ssl.rwLock.RUnlock()
	val, ok = ssl.slInstance.Get(key)
	return
}

// Set inserts or updates a key-value pair in the skip list.
// If the key already exists, it updates the value and returns (old_value, true).
// If the key is new, it inserts the pair and returns (zero-value, false).
// This operation acquires a write lock, blocking all other reads and writes.
//
// Time complexity: O(log n) average case.
func (ssl *SafeSkipList[K, V]) Set(key K, val V) (old V, replaced bool) {
	ssl.rwLock.Lock()
	defer ssl.rwLock.Unlock()
	old, replaced = ssl.slInstance.Set(key, val)
	return
}

// Delete removes the key-value pair with the given key from the skip list.
// Returns (old_value, true) if the key was found and deleted.
// Returns (zero-value, false) if the key was not found.
// This operation acquires a write lock, blocking all other reads and writes.
//
// Time complexity: O(log n) average case.
func (ssl *SafeSkipList[K, V]) Delete(key K) (old V, succ bool) {
	ssl.rwLock.Lock()
	defer ssl.rwLock.Unlock()
	old, succ = ssl.slInstance.Delete(key)
	return
}

// Floor returns the largest key-value pair with key <= the given key.
// Returns (key, value, true) if found, or (zero-values, false) if all keys are greater than the search key.
// This operation acquires a read lock, allowing multiple concurrent Floor calls.
//
// Time complexity: O(log n) average case.
func (ssl *SafeSkipList[K, V]) Floor(key K) (k K, v V, ok bool) {
	ssl.rwLock.RLock()
	defer ssl.rwLock.RUnlock()
	k, v, ok = ssl.slInstance.Floor(key)
	return
}

// Ceil returns the smallest key-value pair with key >= the given key.
// Returns (key, value, true) if found, or (zero-values, false) if all keys are less than the search key.
// This operation acquires a read lock, allowing multiple concurrent Ceil calls.
//
// Time complexity: O(log n) average case.
func (ssl *SafeSkipList[K, V]) Ceil(key K) (k K, v V, ok bool) {
	ssl.rwLock.RLock()
	defer ssl.rwLock.RUnlock()
	k, v, ok = ssl.slInstance.Ceil(key)
	return
}
