// =============================================================================
// MAPS - Key-Value Data Structure
// =============================================================================
// Map: Unordered collection of key-value pairs
// Key must be comparable (== operator works)
// Value can be any type
// NOT thread-safe - use sync.Map for concurrent access
// =============================================================================

package main

import "fmt"

// User represents a domain entity for map examples
type User struct {
	Name string
	Age  int
}

func main() {
	// ============================================
	// PART 1: MAP DECLARATION & INITIALIZATION
	// ============================================
	
	// Nil map - CANNOT write (panic!), read returns zero value
	var nilMap map[string]int
	fmt.Printf("nilMap: %v, nil=%t\n", nilMap, nilMap == nil)
	
	// Empty map - CAN read and write
	emptyMap := make(map[string]int)
	emptyMap["one"] = 1
	
	// Map literal
	scores := map[string]int{
		"alice":  95,
		"bob":    87,
		"charlie": 92,
	}
	
	fmt.Println("\n=== Map Initialization ===")
	fmt.Printf("emptyMap: %v\n", emptyMap)
	fmt.Printf("scores: %v\n", scores)
	
	// ============================================
	// PART 2: MAP OPERATIONS
	// ============================================
	
	// Insert/Update
	scores["diana"] = 88 // Insert new key
	scores["alice"] = 97 // Update existing key
	
	// Read with comma-ok idiom (IMPORTANT! Handles missing keys)
	score, exists := scores["eve"] // Key doesn't exist
	fmt.Printf("\neve's score: %d, exists: %t\n", score, exists)
	
	score, exists = scores["alice"]
	fmt.Printf("alice's score: %d, exists: %t\n", score, exists)
	
	// Delete key
	delete(scores, "bob")
	fmt.Printf("After delete bob: %v\n", scores)
	
	// ============================================
	// PART 3: ITERATING MAPS
	// ============================================
	
	// NOTE: Iteration order is RANDOM! Go intentionally randomizes
	fmt.Println("\n=== Iteration (Random Order!) ===")
	for key, value := range scores {
		fmt.Printf("  %s: %d\n", key, value)
	}
	
	// ============================================
	// PART 4: MAPS WITH STRUCT VALUES
	// ============================================
	
	users := map[int]User{
		1: {Name: "Alice", Age: 30},
		2: {Name: "Bob", Age: 25}, // Last comma required!
	}
	
	// UPDATE: Cannot modify struct field directly through map
	// users[1].Age = 31 // ERROR: cannot assign to struct field
	// CORRECT WAY: Read whole struct, modify, write back
	user := users[1]
	user.Age = 31
	users[1] = user
	
	fmt.Printf("\n=== Struct Values in Maps ===\n")
	fmt.Printf("users: %v\n", users)
	
	// Use pointer values for direct modification
	userPtrs := map[int]*User{
		1: {Name: "Charlie", Age: 28},
	}
	userPtrs[1].Age = 29 // This works! No copying
	fmt.Printf("userPtrs[1]: %+v\n", userPtrs[1])
	
	// ============================================
	// PART 5: PRACTICAL PATTERNS
	// ============================================
	
	// Set implementation using map[T]struct{}
	// struct{} has zero memory overhead (0 bytes)
	set := make(map[string]struct{})
	set["apple"] = struct{}{}
	set["banana"] = struct{}{}
	
	_, inSet := set["apple"]
	fmt.Printf("\n=== Set Pattern ===\n")
	fmt.Printf("'apple' in set: %t\n", inSet)
	
	// Counting/frequency map
	text := []string{"go", "is", "awesome", "go", "go"}
	freq := make(map[string]int)
	for _, word := range text {
		freq[word]++ // Missing keys return zero value (0), then increment
	}
	fmt.Printf("Word frequency: %v\n", freq)
	
	// ============================================
	// KEY TAKEAWAYS:
	// ============================================
	// 1. Use make() to create writable maps
	// 2. Always use comma-ok idiom for lookups
	// 3. Map order is random - never rely on it
	// 4. Delete missing key = no-op (safe)
	// 5. Use map[T]struct{} for sets (zero memory)
	// 6. Use pointer values for direct modification
}
