package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

func main() {
	// ============================================
	// 1. INTEGER TYPES
	// ============================================

	// Signed integers (positive & negative)
	var i8 int8 = -128                   // Range: -128 to 127
	var i16 int16 = -32768               // Range: -32768 to 32767
	var i32 int32 = -2147483648          // Range: -2^31 to 2^31-1
	var i64 int64 = -9223372036854775808 // Range: -2^63 to 2^63-1

	// Unsigned integers (only positive)
	var u8 uint8 = 255                    // Range: 0 to 255
	var u16 uint16 = 65535                // Range: 0 to 65535
	var u32 uint32 = 4294967295           // Range: 0 to 2^32-1
	var u64 uint64 = 18446744073709551615 // Range: 0 to 2^64-1

	// Platform-dependent sizes
	_ = i8
	_ = i16
	_ = i32
	_ = i64
	_ = u8
	_ = u16
	_ = u32
	_ = u64

	fmt.Println("=== Signed Integers ===")
	fmt.Printf("int8:   %d (size: %d bytes)\n", i8, unsafe.Sizeof(i8))
	fmt.Printf("int16:  %d (size: %d bytes)\n", i16, unsafe.Sizeof(i16))
	fmt.Printf("int32:  %d (size: %d bytes)\n", i32, unsafe.Sizeof(i32))
	fmt.Printf("int64:  %d (size: %d bytes)\n", i64, unsafe.Sizeof(i64))

	fmt.Println("\n=== Unsigned Integers ===")
	fmt.Printf("uint8:  %d (size: %d bytes)\n", u8, unsafe.Sizeof(u8))
	fmt.Printf("uint16: %d (size: %d bytes)\n", u16, unsafe.Sizeof(u16))

	// int and uint - platform dependent (32 or 64 bit)
	var platformInt int // Usually 64-bit on modern systems
	fmt.Printf("\n=== Platform-Dependent ===\n")
	fmt.Printf("int: %d bits (on this system)\n", unsafe.Sizeof(platformInt)*8)

	// ============================================
	// 2. FLOATING-POINT TYPES
	// ============================================

	var f32 float32 = 3.14159265358979323846 // Parsed and just truncated
	var f64 float64 = 3.14159265358979323846 // Full precision

	fmt.Println("\n=== Floating-Point Types ===")
	fmt.Printf("float32: %.15f (precision: ~6-7 digits)\n", f32)
	fmt.Printf("float64: %.15f (precision: ~15-16 digits)\n", f64)

	// WARNING: Float precision issues
	var a float64 = 0.1
	var bFloat float64 = 0.2
	fmt.Printf("\nPrecision Warning: 0.1 + 0.2 = %.17f (!= 0.3 exactly)\n", a+bFloat)

	// ============================================
	// 3. BOOLEAN TYPE
	// ============================================

	isActive := true
	isComplete := false

	fmt.Println("\n=== Boolean Type ===")
	fmt.Printf("isActive: %t (size: 1 byte)\n", isActive)
	fmt.Printf("isComplete: %t\n", isComplete)

	// ============================================
	// 4. STRING TYPE (UTF-8 encoded)
	// ============================================

	// Strings are immutable sequences of bytes
	name := "Go Lang"
	multiline := `Line 1
Line 2
Line 3` // Raw strings (backticks) - no escape processing

	fmt.Println("\n=== String Type ===")
	fmt.Printf("Name: %q (len: %d bytes)\n", name, len(name))
	fmt.Printf("Multiline (raw string):\n%s\n", multiline)

	// UTF-8 handling
	greeting := "Hello, 世界" // Chinese characters
	fmt.Printf("\n=== UTF-8 Strings ===\n")
	fmt.Printf("String: %s\n", greeting)
	fmt.Printf("Byte length: %d bytes\n", len(greeting)) // Bytes, not runes!
	fmt.Printf("Rune count: %d characters\n", len([]rune(greeting)))

	// ============================================
	// 5. RUNE TYPE (Unicode Code Point)
	// ============================================

	// 'rune' is an alias for int32
	var ch rune = 'A'
	var emoji rune = '🚀'

	fmt.Println("\n=== Rune Type (Unicode Code Points) ===")
	fmt.Printf("Character: %c, Value: %d, Type: %s\n", ch, ch, reflect.TypeOf(ch).Name())
	fmt.Printf("Emoji: %c, Value: %d, Type: %s\n", emoji, emoji, reflect.TypeOf(emoji).Name())

	// ============================================
	// 6. BYTE TYPE (uint8 alias)
	// ============================================

	// 'byte' is an alias for uint8
	var bByte byte = 'X'                   // ASCII character
	data := []byte{72, 101, 108, 108, 111} // "Hello" in ASCII

	fmt.Println("\n=== Byte Type ===")
	fmt.Printf("Byte: %c (value: %d)\n", bByte, bByte)
	fmt.Printf("Byte slice: %s (type: %T)\n", data, data)

	// ============================================
	// KEY TAKEAWAYS:
	// ============================================
	// 1. Use int for integers unless specific size needed
	// 2. Use float64 for math (Go's default float)
	// 3. Strings are UTF-8 and immutable
	// 4. rune = int32 (for Unicode), byte = uint8 (for ASCII/binary)
	// 5. Platform-dependent types: int, uint, uintptr
	// 6. Float comparisons should use epsilon tolerance
}

// uintptr is for low-level pointer arithmetic (advanced usage)
