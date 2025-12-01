// Package declaration - Every Go file must belong to a package
// The "main" package is special - it defines an executable program
package main

// Import statement - brings in code from other packages
// "fmt" is a standard library package for formatted I/O (input/output)
// "strings" provides string manipulation functions
import (
	"fmt"
	"strings"
)

// The main function - the entry point of the program
// When you run a Go program, execution starts here
func main() {
	// Println prints text to the console with a newline at the end
	fmt.Println("Hello, World!")
	
	// You can print multiple values separated by spaces
	fmt.Println("Welcome to", "Go", "Programming!")
	
	// Print without a newline using Print
	fmt.Print("This is ")
	fmt.Print("on the same line\n") // \n adds a newline manually
	
	// Printf allows formatted output (like printf in C)
	name := "Gopher"
	fmt.Printf("Hello, %s!\n", name)
	
	// More formatting examples
	age := 5
	fmt.Printf("%s is %d years old.\n", name, age)
	
	// Print a separator using strings.Repeat
	fmt.Println("\n" + strings.Repeat("=", 40))
	fmt.Println("🎉 Congratulations! You ran your first Go program!")
}
