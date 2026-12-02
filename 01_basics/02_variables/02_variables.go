package main

import "fmt"

// Package-level constants (visible throughout this package)
const (
	AppName = "Go Learning" // Public (capitalized = exported)
	version = "1.0.0"       // Private (lowercase = unexported)
)

// Package-level variables (initialized before main runs)
var (
	counter int // Zero-value: 0 (int defaults to zero, not undefined!)
)

func main() {
	// ============================================
	// 1. VARIABLE DECLARATIONS - ZERO VALUES
	// ============================================
	
	// 'var' declares a variable with zero value initialization
	// Go NEVER has undefined memory - everything starts at zero
	var name string    // Zero value: "" (empty string)
	var age int        // Zero value: 0
	var isStudent bool // Zero value: false
	var salary float64 // Zero value: 0.0
	
	fmt.Println("=== Zero Values (Go's Safety Feature) ===")
	fmt.Printf("name (string): %q (len=%d)\n", name, len(name))
	fmt.Printf("age (int): %d\n", age)
	fmt.Printf("isStudent (bool): %t\n", isStudent)
	fmt.Printf("salary (float64): %.2f\n", salary)
	
	// ============================================
	// 2. SHORT VARIABLE DECLARATION (:=)
	// ============================================
	
	// ':=' declares AND initializes (only inside functions)
	// Go infers type from right-hand side
	language := "Go"        // string
	experience := 2         // int
	salaryFloat := 75000.50 // float64 (Go uses float64 by default)
	isActive := true        // bool
	
	fmt.Println("\n=== Short Declaration (:=) ===")
	fmt.Printf("language: %s (type: %T)\n", language, language)
	fmt.Printf("experience: %d (type: %T)\n", experience, experience)
	fmt.Printf("salaryFloat: %.2f (type: %T)\n", salaryFloat, salaryFloat)
	fmt.Printf("isActive: %t (type: %T)\n", isActive, isActive)
	
	// ============================================
	// 3. DECLARATION WITH EXPLICIT TYPE
	// ============================================
	
	// Use when zero value matters or type differs from inferred
	// var name type = value
	var score int32 = 95    // Explicit int32 (not int64)
	var pi float32 = 3.1415 // Explicit float32 (not float64)
	
	fmt.Println("\n=== Explicit Type Declaration ===")
	fmt.Printf("score: %d (type: %T)\n", score, score)
	fmt.Printf("pi: %.4f (type: %T)\n", pi, pi)
	
	// ============================================
	// 4. MULTIPLE VARIABLE DECLARATION
	// ============================================
	
	// Declare multiple variables at once
	var (
		width  int     = 100
		height int     = 50
		area   float64 = float64(width * height)
	)
	
	// Or in one line
	x, y, z := 1, 2, 3
	
	// Reassign (use '=' not ':=')
	x, y = y, x // Swap values - Go allows multiple assignment
	
	fmt.Println("\n=== Multiple Declarations ===")
	fmt.Printf("Width=%d, Height=%d, Area=%.0f\n", width, height, area)
	fmt.Printf("x=%d, y=%d, z=%d (after swap: x, y = y, x)\n", x, y, z)
	
	// ============================================
	// 5. BLANK IDENTIFIER (_)
	// ============================================
	
	// '_' discards values - useful when you don't need a return value
	_, remainder := 17, 5 // Discard quotient, keep remainder
	fmt.Printf("\n=== Blank Identifier ===\n")
	fmt.Printf("17 %% 5 = %d (quotient discarded)\n", remainder)
	
	// ============================================
	// KEY TAKEAWAYS:
	// 1. Zero values prevent undefined behavior
	// 2. ':=' is for function scope only
	// 3. Capitalized = exported, lowercase = private
	// 4. '_' discards values you don't need
	// 5. Go infers types automatically
	// ============================================
}
