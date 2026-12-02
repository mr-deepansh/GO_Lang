// =============================================================================
// POINTERS - Memory Addresses & Indirect Access
// =============================================================================
// Pointer: Variable that stores memory address of another variable
// Go Pointers: No pointer arithmetic (except via unsafe package)
// Pass-by-value: All arguments are copied; pointers avoid copying large data
// =============================================================================

package main

import "fmt"

// Counter demonstrates struct with methods that modify state
type Counter struct {
	value int
}

// Add uses pointer receiver to modify the struct
func (c *Counter) Add(n int) {
	c.value += n // (*c).value rewritten automatically by Go
}

// Value uses value receiver - read-only access
func (c Counter) Value() int {
	return c.value // Copy of value, not counter itself
}

// incrementValue tries to modify (fails - passes copy)
func incrementValue(c Counter) {
	c.value++ // Modifies local COPY only
}

// incrementPointer modifies the original (passes pointer)
func incrementPointer(c *Counter) {
	c.value++ // Modifies original via pointer
}

func main() {
	// ============================================
	// PART 1: POINTER BASICS
	// ============================================
	
	x := 42
	
	// & operator: "address of" - gets memory address
	var ptr *int = &x
	
	fmt.Println("=== Pointer Basics ===")
	fmt.Printf("x = %d (value of x)\n", x)
	fmt.Printf("&x = %p (address of x)\n", &x)
	fmt.Printf("ptr = %p (value of ptr = address of x)\n", ptr)
	fmt.Printf("*ptr = %d (value at address stored in ptr)\n", *ptr)
	
	// * operator: "dereference" - access value at address
	*ptr = 100 // Changes x through pointer
	fmt.Printf("After *ptr = 100: x = %d\n", x)
	
	// ============================================
	// PART 2: NIL POINTER (Zero Value)
	// ============================================
	
	var nilPtr *int // Pointer zero value is nil
	
	fmt.Println("\n=== Nil Pointer ===")
	fmt.Printf("nilPtr = %v, is nil: %t\n", nilPtr, nilPtr == nil)
	
	// ALWAYS check for nil before dereferencing
	if nilPtr != nil {
		fmt.Println(*nilPtr) // Would panic if nil
	} else {
		fmt.Println("nilPtr is nil - cannot dereference")
	}
	
	// ============================================
	// PART 3: NEW() - Allocates & Returns Pointer
	// ============================================
	
	// new(T) allocates zeroed T and returns *T
	p := new(int) // Same as: var p = new(int); *p = 0
	fmt.Println("\n=== new() Allocation ===")
	fmt.Printf("p = %p, *p = %d (zero-initialized)\n", p, *p)
	*p = 55
	fmt.Printf("After *p = 55: *p = %d\n", *p)
	
	// new() vs &T{} - functionally equivalent for structs
	counter1 := new(Counter)    // Returns *Counter
	counter2 := &Counter{}      // Also returns *Counter
	fmt.Printf("new(Counter): %+v\n", counter1)
	fmt.Printf("&Counter{}: %+v\n", counter2)
	
	// ============================================
	// PART 4: PASS BY VALUE vs POINTER
	// ============================================
	
	c := Counter{value: 10}
	
	fmt.Println("\n=== Pass by Value vs Pointer ===")
	
	incrementValue(c) // Passes copy
	fmt.Printf("After incrementValue(c): c.value = %d (unchanged!)\n", c.value)
	
	incrementPointer(&c) // Passes pointer
	fmt.Printf("After incrementPointer(&c): c.value = %d (modified!)\n", c.value)
	
	// ============================================
	// PART 5: WHEN TO USE POINTERS
	// ============================================
	
	fmt.Println("\n=== When to Use Pointers ===")
	
	// USE POINTER when:
	// 1. Need to modify the original value
	// 2. Struct is large (avoid copying)
	// 3. Interface, slice, map already contain pointers internally
	
	c.Add(5)
	fmt.Printf("After c.Add(5): value = %d\n", c.Value())
	
	// USE VALUE when:
	// 1. Small structs (< 64 bytes) - cheaper to copy
	// 2. Immutable data (no modification needed)
	// 3. Map keys (must be comparable, some pointers aren't)
	// 4. Thread safety (copy prevents races)
	
	// ============================================
	// PART 6: POINTER ESCAPE ANALYSIS
	// ============================================
	
	// Returning pointer to local variable is SAFE in Go
	// Compiler moves it to heap automatically (escape analysis)
	pLocal := createPointer()
	fmt.Printf("\n=== Escape Analysis ===\n")
	fmt.Printf("Pointer to 'escaped' local: %d\n", *pLocal)
	
	// ============================================
	// KEY TAKEAWAYS:
	// ============================================
	// 1. Go is pass-by-value (always copies)
	// 2. Pointers allow modifying originals
	// 3. Dereferencing nil causes panic
	// 4. new(T) returns *T with zero value
	// 5. Compiler handles escape analysis
	// 6. Prefer value types; use pointers when needed
}

// createPointer returns pointer to local - compiler moves to heap
func createPointer() *int {
	local := 42
	return &local // Safe! Compiler handles this
}
