package main

import "fmt"

// ============================================
// CONSTANTS - Compile-time known values
// ============================================

const (
	// Untyped constants - flexibility with type
	AppVersion = "1.0.0"
	MaxSize    = 100
	Pi         = 3.14159
)

// --------------------------------------------
// IOTA - Constant Generator (Auto-increment)
// --------------------------------------------

type Weekday int

const (
	Sunday    Weekday = iota // 0
	Monday                   // 1
	Tuesday                  // 2
	Wednesday                // 3
	Thursday                 // 4
	Friday                   // 5
	Saturday                 // 6
)

// Bitwise flags using iota
type Permission uint8

const (
	Read    Permission = 1 << iota // 1 (0001)
	Write                          // 2 (0010)
	Execute                        // 4 (0100)
	Delete                         // 8 (1000)
)

func main() {
	fmt.Println("=== Basic Constants ===")
	fmt.Printf("AppVersion: %s\n", AppVersion)
	fmt.Printf("MaxSize: %d\n", MaxSize)
	fmt.Printf("Pi: %f\n", Pi)

	// Untyped constants can be used flexibly
	var a int = MaxSize     // Works as int
	var b float64 = MaxSize // Works as float64
	var c int64 = MaxSize   // Works as int64

	fmt.Println("\n=== Untyped Constant Flexibility ===")
	fmt.Printf("int: %d, float64: %.1f, int64: %d\n", a, b, c)

	// ----------------------------------------
	// IOTA USAGE
	// ----------------------------------------

	fmt.Println("\n=== IOTA for Enumerations ===")
	fmt.Println("Weekdays:")
	fmt.Printf("  Sunday = %d\n", Sunday)
	fmt.Printf("  Monday = %d\n", Monday)
	fmt.Printf("  Tuesday = %d\n", Tuesday)

	// Bitwise operations with iota constants
	fmt.Println("\n=== IOTA for Bitwise Flags ===")
	userPerms := Read | Write // Combine permissions
	fmt.Printf("Read | Write = %d (binary: %04b)\n", userPerms, userPerms)

	// Check permissions
	fmt.Printf("Has Read permission: %t\n", userPerms&Read != 0)
	fmt.Printf("Has Write permission: %t\n", userPerms&Write != 0)
	fmt.Printf("Has Execute permission: %t\n", userPerms&Execute != 0)

	// ----------------------------------------
	// ENUM PATTERN (Best Practice)
	// ----------------------------------------

	fmt.Println("\n=== Enum Pattern with String Method ===")
	today := Monday
	fmt.Printf("Today is: %s (value: %d)\n", today.String(), today)

	// ----------------------------------------
	// KEY TAKEAWAYS:
	// 1. Constants are compile-time known
	// 2. Untyped constants offer flexibility
	// 3. Use iota for enumerations & bitwise flags
	// 4. iota resets to 0 in each const block
	// 5. Add String() for readable enum output
	// ----------------------------------------
}

// SafeSwitch ensures only valid weekdays
func (d Weekday) String() string {
	return [...]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}[d]
}
