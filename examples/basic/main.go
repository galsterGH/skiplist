package main

import (
	"fmt"

	"github.com/galsterGH/skiplist"
)

func main() {
	fmt.Println("=== Skip List Basic Example ===")

	// Create a skip list with integer keys and string values
	sl := skiplist.New[int, string](func(a, b int) bool { return a < b })

	// Insert key-value pairs
	fmt.Println("Inserting elements...")
	sl.Set(10, "ten")
	sl.Set(20, "twenty")
	sl.Set(30, "thirty")
	sl.Set(40, "forty")
	sl.Set(50, "fifty")
	fmt.Printf("Length: %d\n\n", sl.Len())

	// Retrieve values
	fmt.Println("Getting values...")
	if value, found := sl.Get(20); found {
		fmt.Printf("Get(20) = %s\n", value)
	}
	if value, found := sl.Get(30); found {
		fmt.Printf("Get(30) = %s\n\n", value)
	}

	// Floor and Ceil operations
	fmt.Println("Range queries...")
	if key, value, found := sl.Floor(25); found {
		fmt.Printf("Floor(25) = (%d, %s)\n", key, value)
	}
	if key, value, found := sl.Ceil(25); found {
		fmt.Printf("Ceil(25) = (%d, %s)\n\n", key, value)
	}

	// Update existing value
	fmt.Println("Updating value...")
	if oldValue, replaced := sl.Set(30, "THIRTY"); replaced {
		fmt.Printf("Updated 30: %s -> THIRTY\n\n", oldValue)
	}

	// Delete a key
	fmt.Println("Deleting element...")
	if oldValue, deleted := sl.Delete(20); deleted {
		fmt.Printf("Deleted key 20 with value: %s\n", oldValue)
	}
	fmt.Printf("Length after delete: %d\n\n", sl.Len())

	// Try to get deleted key
	fmt.Println("Trying to get deleted key...")
	if _, found := sl.Get(20); !found {
		fmt.Println("Key 20 not found (as expected)\n")
	}

	// Demonstrate Floor/Ceil edge cases
	fmt.Println("Edge cases...")
	if key, value, found := sl.Floor(5); !found {
		fmt.Println("Floor(5) = not found (all keys are greater)")
	} else {
		fmt.Printf("Floor(5) = (%d, %s)\n", key, value)
	}

	if key, value, found := sl.Ceil(100); !found {
		fmt.Println("Ceil(100) = not found (all keys are smaller)")
	} else {
		fmt.Printf("Ceil(100) = (%d, %s)\n", key, value)
	}

	fmt.Println("\n=== Example Complete ===")
}
