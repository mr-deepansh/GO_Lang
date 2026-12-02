// =============================================================================
// CONTROL FLOW - If, Switch, For, Defer, Panic, Recover
// =============================================================================
// if: No parentheses required, can include initialization
// switch: No fallthrough by default, flexible conditions
// for: Only loop keyword, handles all iteration patterns
// defer: Schedules function call, LIFO order
// panic/recover: For catastrophic failures only, not exceptions
// =============================================================================

package main

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound    = errors.New("resource not found")
	ErrUnauthorized = errors.New("unauthorized access")
)

func main() {
	// ============================================
	// PART 1: IF STATEMENT
	// ============================================
	
	// Basic if
	count := 10
	if count > 5 {
		fmt.Println("Count is greater than 5")
	}
	
	// If with initialization (idiomatic Go!)
	// Variable scoped to if-else block only
	if num := 42; num > 40 {
		fmt.Printf("%d is greater than 40\n", num)
	}
	// num not accessible here
	
	// If-else chain with error handling (most common pattern)
	if err := process(-1); err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Println("Process succeeded")
	}
	
	// ============================================
	// PART 2: SWITCH STATEMENT
	// ============================================
	
	// Basic switch - no fallthrough (unlike C/Java)
	day := 3
	switch day {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3, 4, 5: // Multiple values
		fmt.Println("Midweek")
	default:
		fmt.Println("Weekend")
	}
	
	// Switch without condition = switch true
	x := 15
	switch {
	case x < 10:
		fmt.Println("Single digit")
	case x < 100:
		fmt.Println("Double digit")
	default:
		fmt.Println("Large number")
	}
	
	// Switch with initialization
	switch role := "admin"; role {
	case "admin":
		fmt.Println("Full access")
		// fallthrough // Uncomment to fall to next case (rarely used!)
	case "user":
		fmt.Println("Limited access")
	}
	
	// ============================================
	// PART 3: FOR - THE ONLY LOOP
	// ============================================
	
	// Standard for loop
	fmt.Println("\n=== For Loop Variants ===")
	for i := 0; i < 3; i++ {
		fmt.Printf("Iteration %d\n", i)
	}
	
	// While-style (condition only)
	n := 0
	for n < 3 {
		fmt.Printf("n = %d\n", n)
		n++
	}
	
	// Infinite loop (break to exit)
	// for { } // Use with break/return inside
	
	// Range over slice (index & value)
	colors := []string{"red", "green", "blue"}
	for i, color := range colors {
		fmt.Printf("colors[%d] = %s\n", i, color)
	}
	
	// Range over map (key & value)
	scores := map[string]int{"alice": 95, "bob": 87}
	for name, score := range scores {
		fmt.Printf("%s: %d\n", name, score)
	}
	
	// Range - ignore value or index with _
	for _, color := range colors {
		fmt.Printf("Color: %s\n", color)
	}
	
	// Range over string (runs, not bytes!)
	str := "Go🚀"
	for i, r := range str {
		fmt.Printf("  Byte %d: rune %c (Unicode: %U)\n", i, r, r)
	}
	
	// ============================================
	// PART 4: BREAK, CONTINUE, LABELS
	// ============================================
	
	// Break exits loop
	for i := 0; i < 10; i++ {
		if i == 3 {
			break
		}
		fmt.Printf("break test: i=%d\n", i)
	}
	
	// Continue skips iteration
	for i := 0; i < 5; i++ {
		if i == 2 {
			continue
		}
		fmt.Printf("continue test: i=%d\n", i)
	}
	
	// Labels for nested loops
outer:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if i == 1 && j == 1 {
				break outer // Breaks outer loop!
			}
			fmt.Printf("(%d,%d) ", i, j)
		}
	}
	fmt.Println("\nBroke out of outer loop")
	
	// ============================================
	// PART 5: DEFER
	// ============================================
	
	// Defer executes when function returns (LIFO order!)
	fmt.Println("\n=== Defer (LIFO Order) ===")
	defer fmt.Println("Deferred 1")
	defer fmt.Println("Deferred 2") // Runs first!
	defer fmt.Println("Deferred 3") // Runs second!
	fmt.Println("Main body")
	// Output: Main body -> Deferred 3 -> Deferred 2 -> Deferred 1
	
	// Defer with function literal (captures arguments)
	val := 10
	defer func(v int) {
		fmt.Printf("Deferred with captured value: %d\n", v)
	}(val)
	val = 20 // Doesn't affect deferred call
	// Prints 10, not 20
	
	// ============================================
	// PART 6: PANIC & RECOVER (Last Resort!)
	// ============================================
	
	// NEVER use panic for normal error handling
	// Only for unrecoverable errors (missing config, invariant broken)
	
	// Safe function with recover
	result := safeDivide(10, 0)
	fmt.Printf("\nRecovered result: %d\n", result)
	
	// ============================================
	// KEY TAKEAWAYS:
	// ============================================
	// 1. Use if with initialization for scoped variables
	// 2. Switch doesn't fallthrough by default
	// 3. For is the only loop - learn all variants
	// 4. Defer in LIFO order - use for cleanup
	// 5. Never panic for recoverable errors
	// 6. Use labels to break outer loops
}

// process demonstrates error returning
func process(val int) error {
	if val < 0 {
		return fmt.Errorf("%w: invalid value %d", ErrNotFound, val)
	}
	return nil
}

// safeDivide demonstrates panic/recover pattern
func safeDivide(a, b int) (result int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Recovered from panic: %v\n", r)
			result = 0 // Set return value in defer
		}
	}()
	
	if b == 0 {
		panic("division by zero") // Only for truly unrecoverable
	}
	return a / b
}
