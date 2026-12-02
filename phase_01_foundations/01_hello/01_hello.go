// Package main - Entry point for any Go executable
// Go programs start from package main and func main()
package main

import "fmt"

// main is the program entry point - Go runtime calls this automatically
func main() {
	// Print to stdout - fmt package handles formatting
	fmt.Println("Hello, Go!")
	
	/* 
		Key Concepts:
		1. Every Go file starts with 'package' declaration
		2. 'package main' = executable program (not a library)
		3. func main() = entry point (only one per executable)
		4. Imports bring external packages
		5. Go uses double quotes for strings (single quotes only for runes)
	*/
}
