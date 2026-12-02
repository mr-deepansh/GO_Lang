// =============================================================================
// ERROR HANDLING - Custom Errors, Wrapping, Is/As
// =============================================================================
// Errors are values - never ignore them
// Use sentinel errors for known failure modes
// Wrap errors with context using fmt.Errorf
// =============================================================================

package main

import (
	"errors"
	"fmt"
)

// Sentinel errors - predefined error values
var (
	ErrNotFound   = errors.New("resource not found")
	ErrPermission = errors.New("permission denied")
)

// CustomError demonstrates implementing error interface
type CustomError struct {
	Code    int
	Message string
	Cause   error
}

// Error implements the error interface
func (e *CustomError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

// Unwrap allows errors.Is and errors.As to work
func (e *CustomError) Unwrap() error {
	return e.Cause
}

func main() {
	// ============================================
	// PART 1: BASIC ERROR HANDLING
	// ============================================
	
	if err := process(5); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	
	// ============================================
	// PART 2: WRAPPING ERRORS
	// ============================================
	
	if err := fetchUser(999); err != nil {
		fmt.Printf("\nWrapped error: %v\n", err)
		
		// Check if error wraps a specific error
		if errors.Is(err, ErrNotFound) {
			fmt.Println("  -> It's a NotFound error!")
		}
	}
	
	// ============================================
	// PART 3: CUSTOM ERROR TYPES
	// ============================================
	
	err := validate(-1)
	if err != nil {
		// Type assertion to access custom fields
		var customErr *CustomError
		if errors.As(err, &customErr) {
			fmt.Printf("\nCustom error - Code: %d, Message: %s\n", customErr.Code, customErr.Message)
		}
	}

	// ============================================
	// KEY TAKEAWAYS:
	// ============================================
	// 1. Always check errors - never ignore
	// 2. Use %w verb to wrap errors
	// 3. errors.Is() checks error chain
	// 4. errors.As() extracts specific error types
}

// process demonstrates basic error handling
func process(id int) error {
	if id < 0 {
		return fmt.Errorf("invalid id %d: %w", id, ErrNotFound)
	}
	return nil
}

// fetchUser demonstrates error wrapping
func fetchUser(id int) error {
	if id > 100 {
		return fmt.Errorf("fetchUser(%d): %w", id, ErrNotFound)
	}
	return nil
}

// validate demonstrates custom error
func validate(value int) error {
	if value < 0 {
		return &CustomError{
			Code:    400,
			Message: "value cannot be negative",
		}
	}
	return nil
}
