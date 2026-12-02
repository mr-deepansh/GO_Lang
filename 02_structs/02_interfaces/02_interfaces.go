// =============================================================================
// INTERFACES - Duck Typing & Implicit Implementation
// =============================================================================
// Interface = contract with method signatures
// No explicit "implements" keyword - implicit satisfaction
// Empty interface (interface{}) = any type
// =============================================================================

package main

import "fmt"

// Speaker interface - any type with Speak() method satisfies this
type Speaker interface {
	Speak() string
}

// Animal struct - no interface declaration needed
type Animal struct {
	Name string
}

// Animal implicitly implements Speaker
func (a Animal) Speak() string {
	return a.Name + " makes a sound"
}

// Robot struct
type Robot struct {
	Model string
}

// Robot also implements Speaker (different implementation)
func (r Robot) Speak() string {
	return "Beep boop, I am " + r.Model
}

func main() {
	// ============================================
	// PART 1: POLYMORPHISM WITH INTERFACES
	// ============================================
	
	animals := []Speaker{
		Animal{Name: "Dog"},
		Robot{Model: "R2D2"},
	}
	
	for _, a := range animals {
		fmt.Println(a.Speak())
	}
	
	// ============================================
	// PART 2: EMPTY INTERFACE (any type)
	// ============================================
	
	// interface{} can hold any value
	var x interface{} = 42
	fmt.Printf("x = %v (type: %T)\n", x, x)
	
	x = "hello"
	fmt.Printf("x = %v (type: %T)\n", x, x)
	
	// Type assertion: extract underlying value
	if str, ok := x.(string); ok {
		fmt.Printf("String value: %s\n", str)
	}
	
	// ============================================
	// PART 3: TYPE SWITCH
	// ============================================
	
	describe(42)
	describe("hello")
	describe(3.14)
	describe(Animal{Name: "Cat"})

	// ============================================
	// KEY TAKEAWAYS:
	// ============================================
	// 1. Interfaces are satisfied implicitly
	// 2. Keep interfaces small (1-2 methods)
	// 3. Define interfaces where you USE them
	// 4. Use type assertions carefully (check ok)
}

// describe uses type switch to handle different types
func describe(v interface{}) {
	switch val := v.(type) {
	case int:
		fmt.Printf("Integer: %d\n", val)
	case string:
		fmt.Printf("String: %s\n", val)
	case float64:
		fmt.Printf("Float: %.2f\n", val)
	case Speaker:
		fmt.Printf("Speaker says: %s\n", val.Speak())
	default:
		fmt.Printf("Unknown type: %T\n", val)
	}
}
