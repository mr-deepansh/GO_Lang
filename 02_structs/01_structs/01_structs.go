// =============================================================================
// STRUCTS & METHODS - Value vs Pointer Receivers
// =============================================================================
// Struct: Collection of fields (like class without inheritance)
// Method: Function with receiver argument
// Composition: Embed structs instead of inheritance
// =============================================================================

package main

import "fmt"

// User struct - basic entity
type User struct {
	Name string
	Age  int
}

// Admin embeds User (composition, not inheritance)
type Admin struct {
	User      // Embedded struct (promotes fields)
	Role string
}

func main() {
	// ============================================
	// PART 1: STRUCT INITIALIZATION
	// ============================================
	
	// Zero value initialization
	var u1 User
	fmt.Printf("Zero value: %+v\n", u1)
	
	// Named field initialization (recommended)
	u2 := User{Name: "Alice", Age: 25}
	fmt.Printf("Named init: %+v\n", u2)
	
	// Positional initialization (not recommended for clarity)
	u3 := User{"Bob", 30}
	fmt.Printf("Positional: %+v\n", u3)
	
	// Pointer initialization
	u4 := &User{Name: "Charlie", Age: 35}
	fmt.Printf("Pointer: %+v (type: %T)\n", u4, u4)

	// ============================================
	// PART 2: METHODS (VALUE vs POINTER)
	// ============================================
	
	user := User{Name: "Deepansh", Age: 21}
	
	// Value receiver - returns modified copy
	user.UpdateAgeValue(22)
	fmt.Printf("\nAfter UpdateAgeValue: %+v (unchanged)\n", user)
	
	// Pointer receiver - modifies original
	user.UpdateAgePointer(22)
	fmt.Printf("After UpdateAgePointer: %+v (changed)\n", user)

	// ============================================
	// PART 3: COMPOSITION (EMBEDDING)
	// ============================================
	
	admin := Admin{
		User: User{Name: "Admin", Age: 30},
		Role: "SuperAdmin",
	}
	
	// Access promoted fields directly
	fmt.Printf("\nAdmin name: %s (from embedded User)\n", admin.Name)
	fmt.Printf("Admin details: %+v\n", admin)

	// ============================================
	// KEY TAKEAWAYS:
	// ============================================
	// 1. Use pointer receiver to modify struct
	// 2. Use value receiver for read-only methods
	// 3. Be consistent: if one method uses pointer, all should
	// 4. Embed structs for composition, not inheritance
}

// UpdateAgeValue uses value receiver - returns copy
func (u User) UpdateAgeValue(newAge int) {
	u.Age = newAge // Modifies COPY, original unchanged
}

// UpdateAgePointer uses pointer receiver - modifies original
func (u *User) UpdateAgePointer(newAge int) {
	u.Age = newAge // Modifies ORIGINAL
}
