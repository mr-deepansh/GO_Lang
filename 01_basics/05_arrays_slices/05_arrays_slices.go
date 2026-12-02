// =============================================================================
// ARRAYS vs SLICES - The Critical Difference
// =============================================================================
// Array: Fixed size, part of type [n]T - copied entirely on assignment
// Slice: Dynamic view into array, 24-byte header (ptr, len, cap)
// =============================================================================

package main

import "fmt"

// MAX_ITEMS demonstrates compile-time constant for array size
const MAX_ITEMS = 5

func main() {
	// ============================================
	// PART 1: ARRAYS (Fixed Size)
	// ============================================
	
	// Array declaration - size is part of the type!
	var numbers [5]int // Zero-initialized: [0, 0, 0, 0, 0]
	
	// Array with initialization
	days := [3]string{"Mon", "Tue", "Wed"}
	
	// Let compiler count (useful for migrations)
	months := [...]string{"Jan", "Feb", "Mar"}
	
	fmt.Println("=== Arrays (Fixed Size) ===")
	fmt.Printf("numbers: %v (len: %d)\n", numbers, len(numbers))
	fmt.Printf("days: %v (type: %T)\n", days, days)  // Type: [3]string
	fmt.Printf("months: %v (len: %d)\n", months, len(months))
	
	// Arrays are COPIED on assignment (value semantics)
	original := [3]int{1, 2, 3}
	copyArr := original
	copyArr[0] = 999
	fmt.Printf("\nArray copy test: original=%v, copy=%v\n", original, copyArr)
	// Original unchanged - arrays are VALUES!
	
	// ============================================
	// PART 2: SLICES (Dynamic, Reference Type)
	// ============================================
	
	// SLICE: 24-byte header = {pointer, length, capacity}
	// Declared without size
	var scores []int // nil slice (len=0, cap=0, ptr=nil)
	
	// Make creates slice with length and capacity
	items := make([]int, 3, 10) // len=3, capacity=10
	// In memory: [ptr to array | len=3 | cap=10]
	
	// Slice literal
	colors := []string{"red", "green", "blue"}
	
	fmt.Println("\n=== Slices (Dynamic) ===")
	fmt.Printf("scores (nil): %v, len=%d, cap=%d, nil=%t\n", scores, len(scores), cap(scores), scores == nil)
	fmt.Printf("items: %v, len=%d, cap=%d\n", items, len(items), cap(items))
	fmt.Printf("colors: %v\n", colors)
	
	// Slice modifications affect underlying array
	slice1 := []int{1, 2, 3, 4, 5}
	slice2 := slice1[1:4]                          // View into same backing array
	fmt.Printf("\nslice1=%v (backing array ptr=%p)\n", slice1, &slice1[0])
	fmt.Printf("slice2=%v (backing array ptr=%p)\n", slice2, &slice2[0])
	
	slice2[0] = 999
	fmt.Printf("After slice2[0]=999: both see change due to shared array\n")
	fmt.Printf("  slice1=%v\n", slice1) // [1, 999, 3, 4, 5] - first element changed!
	fmt.Printf("  slice2=%v\n", slice2)
	
	// ============================================
	// PART 3: APPEND & CAPACITY DOUBLING
	// ============================================
	
	// Append may reallocate if capacity exceeded
	nums := make([]int, 0, 3) // Empty but capacity=3
	fmt.Printf("\n=== Append & Capacity ===\n")
	fmt.Printf("Initial: len=%d, cap=%d\n", len(nums), cap(nums))
	
	// Fill to capacity
	for i := 0; i < 5; i++ {
		nums = append(nums, i)
		fmt.Printf("After append(%d): len=%d, cap=%d\n", i, len(nums), cap(nums))
		// Note: Capacity doubles (3 → 6) when exceeded
	}
	
	// ============================================
	// PART 4: SLICE OPERATIONS
	// ============================================
	
	data := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	
	fmt.Printf("\n=== Slice Operations on %v ===\n", data)
	
	// slice[low:high] - from low to high-1
	fmt.Printf("data[2:5] = %v (indices 2,3,4)\n", data[2:5])
	
	// slice[low:] - from low to end
	fmt.Printf("data[7:] = %v (indices 7,8,9)\n", data[7:])
	
	// slice[:high] - from start to high-1
	fmt.Printf("data[:3] = %v (indices 0,1,2)\n", data[:3])
	
	// Full slice expression: slice[low:high:max]
	// Sets capacity to max-low (prevents append from overwriting)
	sub := data[2:5:5] // len=3, cap=3 (not 8!)
	fmt.Printf("data[2:5:5] = %v, cap=%d (limited capacity)\n", sub, cap(sub))
	
	// ============================================
	// PART 5: COPY (Safe Slice Copying)
	// ============================================
	
	src := []int{1, 2, 3}
	dst := make([]int, len(src))
	copied := copy(dst, src) // Returns number of elements copied
	fmt.Printf("\n=== Copy Operation ===\n")
	fmt.Printf("Copied %d elements: dst=%v\n", copied, dst)
	
	// ============================================
	// KEY TAKEAWAYS:
	// ============================================
	// 1. Arrays: Fixed size, value type (copied)
	// 2. Slices: Dynamic, reference type (shared array)
	// 3. Slice header: 24 bytes (ptr, len, cap)
	// 4. Append: May reallocate (doubles capacity)
	// 5. Use copy() to duplicate slice data safely
	// 6. Full slice expr [low:high:max] limits capacity
}
