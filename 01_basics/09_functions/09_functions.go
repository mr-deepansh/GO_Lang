// =============================================================================
// FUNCTIONS - Parameters, Returns, Closures, Deferred Calls
// =============================================================================
// Functions are first-class citizens in Go
// Multiple return values (idiomatic for errors)
// Closures capture variables from outer scope
// defer schedules calls for function exit
// =============================================================================

package main

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidInput = errors.New("invalid input")
)

func main() {
	// ============================================
	// PART 1: BASIC FUNCTIONS
	// ============================================
	
	// Simple function call
	greet("Go Developer")
	
	// Function with return value
	result := double(21)
	fmt.Printf("\ndouble(21) = %d\n", result)
	
	// ============================================
	// PART 2: MULTIPLE RETURN VALUES
	// ============================================
	
	// Go's signature feature: return (value, error)
	quotient, remainder, err := divide(17, 5)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("divide(17, 5) = quotient: %d, remainder: %d\n", quotient, remainder)
	}
	
	// Error handling example
	_, _, err = divide(10, 0)
	if err != nil {
		fmt.Printf("divide(10, 0) error: %v\n", err)
	}
	
	// ============================================
	// PART 3: NAMED RETURN VALUES
	// ============================================
	
	// Named returns - initialized to zero values
	// Use sparingly - can make code less clear
	sum, count := sumValues(1, 2, 3, 4, 5)
	fmt.Printf("\nsumValues(1,2,3,4,5) = %d, count = %d\n", sum, count)
	
	// ============================================
	// PART 4: VARIADIC FUNCTIONS
	// ============================================
	
	// Variable number of arguments (like fmt.Println)
	total := addAll(1, 2, 3)
	fmt.Printf("addAll(1,2,3) = %d\n", total)
	
	// Pass slice with ... operator
	nums := []int{10, 20, 30}
	total = addAll(nums...)
	fmt.Printf("addAll(nums...) = %d\n", total)
	
	// ============================================
	// PART 5: ANONYMOUS FUNCTIONS & CLOSURES
	// ============================================
	
	// Anonymous function assigned to variable
	square := func(n int) int {
		return n * n
	}
	fmt.Printf("\nsquare(5) = %d\n", square(5))
	
	// Closure: captures variables from outer scope
	counter := makeCounter()
	fmt.Printf("Counter: %d\n", counter()) // 1
	fmt.Printf("Counter: %d\n", counter()) // 2
	fmt.Printf("Counter: %d\n", counter()) // 3
	
	// ============================================
	// PART 6: FUNCTIONS AS VALUES
	// ============================================
	
	// Functions can be passed as arguments
	numbers := []int{1, 2, 3, 4, 5}
	transformed := mapSlice(numbers, func(n int) int {
		return n * 10
	})
	fmt.Printf("\nmapSlice([1,2,3,4,5], *10) = %v\n", transformed)
	
	// Function type as parameter
	fmt.Printf("calculate(10, 5, add) = %d\n", calculate(10, 5, add))
	fmt.Printf("calculate(10, 5, subtract) = %d\n", calculate(10, 5, subtract))
	
	// ============================================
	// PART 7: DEFER
	// ============================================
	
	// Defer executes when function returns (LIFO order)
	fmt.Println("\n=== Defer Example ===")
	processFile("data.txt")
	
	// ============================================
	// PART 8: INIT FUNCTIONS
	// ============================================
	
	// init() runs before main() - for initialization
	// Multiple init() allowed, run in declaration order
	fmt.Printf("\nApp initialized with version: %s\n", appVersion)
	
	// ============================================
	// KEY TAKEAWAYS:
	// ============================================
	// 1. Multiple returns = idiomatic error handling
	// 2. Named returns - convenient but use judiciously
	// 3. Variadic functions accept any number of args
	// 4. Closures capture outer variables by reference
	// 5. Functions are values - pass them around
	// 6. Defer runs at function exit (LIFO)
}

// ============================================
// FUNCTION DEFINITIONS
// ============================================

// Basic function with single parameter
func greet(name string) {
	fmt.Printf("Hello, %s!\n", name)
}

// Function with named return type
func double(n int) int {
	return n * 2
}

// Multiple return values (Go idiom for errors)
func divide(a, b int) (quotient, remainder int, err error) {
	if b == 0 {
		return 0, 0, fmt.Errorf("%w: division by zero", ErrInvalidInput)
	}
	return a / b, a % b, nil
}

// Named return values (naked return possible, but not recommended)
func sumValues(values ...int) (sum int, count int) {
	count = len(values)
	for _, v := range values {
		sum += v
	}
	return // Naked return - implicitly returns named values
}

// Variadic function - accepts any number of arguments
func addAll(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// Closure generator - captures count variable
func makeCounter() func() int {
	count := 0 // Captured by closure
	return func() int {
		count++
		return count
	}
}

// Higher-order function: takes function as argument
func mapSlice(nums []int, fn func(int) int) []int {
	result := make([]int, len(nums))
	for i, n := range nums {
		result[i] = fn(n)
	}
	return result
}

// Operation type for function arguments
type Operation func(int, int) int

func add(a, b int) int      { return a + b }
func subtract(a, b int) int { return a - b }

func calculate(a, b int, op Operation) int {
	return op(a, b)
}

// Defer demonstration
func processFile(filename string) {
	fmt.Printf("Opening file: %s\n", filename)
	defer fmt.Printf("Closing file: %s\n", filename) // Runs when function exits
	
	fmt.Println("Processing file contents...")
	// Multiple defers stack in LIFO order
	defer fmt.Println("  [Cleanup] Flushing buffers...")
	defer fmt.Println("  [Cleanup] Releasing file handle...")
	// Output order: Processing -> Releasing -> Flushing -> Closing
}

// Package-level variable initialized before main
var appVersion string

func init() {
	appVersion = "1.0.0" // Runs automatically before main()
}
