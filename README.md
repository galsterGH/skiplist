# Skip List

A high-performance, generic skip list implementation in Go with optional thread-safety.

[![Go Reference](https://pkg.go.dev/badge/github.com/galsterGH/skiplist.svg)](https://pkg.go.dev/github.com/galsterGH/skiplist)

## Features

- **Generic**: Works with any key and value types
- **Fast**: O(log n) average-case time complexity for all operations
- **Thread-Safe**: Optional concurrent-safe wrapper using RWMutex
- **Memory Efficient**: ~1.33 pointers per element on average
- **Range Queries**: Built-in Floor and Ceil operations
- **Well-Tested**: Comprehensive test suite with 20+ unit tests and benchmarks

## Installation

```bash
go get github.com/galsterGH/skiplist
```

## Quick Start

### Basic Usage

```go
package main

import (
    "fmt"
    "github.com/galsterGH/skiplist"
)

func main() {
    // Create a skip list with integer keys and string values
    sl := skiplist.New[int, string](func(a, b int) bool { return a < b })

    // Insert key-value pairs
    sl.Set(10, "ten")
    sl.Set(20, "twenty")
    sl.Set(30, "thirty")

    // Retrieve values
    if value, found := sl.Get(20); found {
        fmt.Println(value) // Output: twenty
    }

    // Delete a key
    if oldValue, deleted := sl.Delete(20); deleted {
        fmt.Println("Deleted:", oldValue)
    }

    // Get the number of elements
    fmt.Println("Length:", sl.Len()) // Output: 2
}
```

### Thread-Safe Usage

```go
package main

import (
    "fmt"
    "sync"
    "github.com/galsterGH/skiplist"
)

func main() {
    // Create a thread-safe skip list
    ssl := skiplist.NewSafe[int, string](func(a, b int) bool { return a < b })

    var wg sync.WaitGroup

    // Safe for concurrent access
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func(n int) {
            defer wg.Done()
            ssl.Set(n, fmt.Sprintf("value-%d", n))
        }(i)
    }

    wg.Wait()
    fmt.Println("Length:", ssl.Len()) // Output: 100
}
```

### Range Queries

```go
package main

import (
    "fmt"
    "github.com/galsterGH/skiplist"
)

func main() {
    sl := skiplist.New[int, string](func(a, b int) bool { return a < b })

    sl.Set(10, "ten")
    sl.Set(20, "twenty")
    sl.Set(30, "thirty")
    sl.Set(40, "forty")

    // Floor: largest key <= search key
    if key, value, found := sl.Floor(25); found {
        fmt.Printf("Floor(25) = (%d, %s)\n", key, value)
        // Output: Floor(25) = (20, twenty)
    }

    // Ceil: smallest key >= search key
    if key, value, found := sl.Ceil(25); found {
        fmt.Printf("Ceil(25) = (%d, %s)\n", key, value)
        // Output: Ceil(25) = (30, thirty)
    }
}
```

## API Reference

### SkipList[K, V]

#### Constructor

- `New[K, V](less func(a, b K) bool) *SkipList[K, V]` - Creates a new skip list

#### Methods

- `Set(key K, val V) (old V, replaced bool)` - Insert or update a key-value pair
- `Get(key K) (V, bool)` - Retrieve value by key
- `Delete(key K) (old V, success bool)` - Remove a key-value pair
- `Floor(key K) (k K, v V, ok bool)` - Find largest key ≤ search key
- `Ceil(key K) (k K, v V, ok bool)` - Find smallest key ≥ search key
- `Len() int` - Return number of elements

### SafeSkipList[K, V]

Thread-safe wrapper with the same API as SkipList, plus:

- `NewSafe[K, V](less func(a, b K) bool) *SafeSkipList[K, V]` - Creates a thread-safe skip list

All methods use RWMutex for thread-safety (read locks for Get/Floor/Ceil, write locks for Set/Delete).

## Performance

Time complexity:
- **Get**: O(log n) average, O(n) worst case
- **Set**: O(log n) average, O(n) worst case
- **Delete**: O(log n) average, O(n) worst case
- **Floor/Ceil**: O(log n) average, O(n) worst case
- **Len**: O(1)

Space complexity: O(n) with ~1.33 pointers per element on average

## Benchmarks

```bash
go test -bench=. -benchmem
```

Example results:
```
BenchmarkSet-8           500000    3421 ns/op    256 B/op    3 allocs/op
BenchmarkGet-8          1000000    1234 ns/op      0 B/op    0 allocs/op
BenchmarkDelete-8        500000    3567 ns/op      0 B/op    0 allocs/op
```

## Implementation Details

The skip list uses a geometric distribution with probability p=0.25 for level generation:
- Each level has approximately 1/4 the nodes of the level below
- Maximum height is 32 levels (supports up to 2^32 elements)
- Provides optimal balance between search speed and memory usage

## Testing

Run tests:
```bash
go test -v
```

Run tests with coverage:
```bash
go test -cover
```

## Examples

See the [examples](examples/) directory for more detailed usage examples.

## License

MIT License - see LICENSE file for details

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## References

- Original paper: [Skip Lists: A Probabilistic Alternative to Balanced Trees](https://15721.courses.cs.cmu.edu/spring2018/papers/08-oltpindexes1/pugh-skiplists-cacm1990.pdf) by William Pugh (1990)
