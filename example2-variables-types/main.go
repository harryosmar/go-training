package main

import "fmt"

func main() {
	fmt.Println("=== Variables and Data Types in Go ===\n")

	// ===== 1. VARIABLE DECLARATION =====
	
	// Method 1: var keyword with type
	var name string = "John Doe"
	var age int = 25
	fmt.Printf("Method 1 - Name: %s, Age: %d\n", name, age)

	// Method 2: var keyword with type inference (Go figures out the type)
	var city = "New York"  // Go knows this is a string
	var temperature = 72.5 // Go knows this is a float64
	fmt.Printf("Method 2 - City: %s, Temperature: %.1f°F\n", city, temperature)

	// Method 3: Short declaration := (most common, only inside functions)
	country := "USA"
	population := 331000000
	fmt.Printf("Method 3 - Country: %s, Population: %d\n", country, population)

	// Multiple variable declaration
	var x, y, z int = 1, 2, 3
	fmt.Printf("Multiple vars: x=%d, y=%d, z=%d\n", x, y, z)

	// Multiple variables with different types
	firstName, lastName, yearBorn := "Jane", "Smith", 1995
	fmt.Printf("Person: %s %s, born in %d\n\n", firstName, lastName, yearBorn)

	// ===== 2. BASIC DATA TYPES =====
	
	fmt.Println("=== Basic Data Types ===")

	// Integer types
	var smallInt int8 = 127          // -128 to 127
	var regularInt int = 42          // Platform dependent (32 or 64 bit)
	var bigInt int64 = 9223372036854775807
	fmt.Printf("Integers: int8=%d, int=%d, int64=%d\n", smallInt, regularInt, bigInt)

	// Unsigned integers (only positive)
	var positiveInt uint = 100
	var byteValue byte = 255 // byte is alias for uint8
	fmt.Printf("Unsigned: uint=%d, byte=%d\n", positiveInt, byteValue)

	// Float types
	var price float32 = 19.99
	var preciseValue float64 = 3.14159265359
	fmt.Printf("Floats: float32=%.2f, float64=%.10f\n", price, preciseValue)

	// Boolean type
	var isActive bool = true
	var isComplete bool = false
	fmt.Printf("Booleans: isActive=%t, isComplete=%t\n", isActive, isComplete)

	// String type
	var greeting string = "Hello, Go!"
	var multiLine string = `This is a
multi-line string
using backticks`
	fmt.Printf("String: %s\n", greeting)
	fmt.Printf("Multi-line:\n%s\n\n", multiLine)

	// ===== 3. CONSTANTS =====
	
	fmt.Println("=== Constants ===")
	
	// Constants cannot be changed after declaration
	const pi = 3.14159
	const appName = "Go Training"
	const maxUsers = 1000
	
	fmt.Printf("Pi: %.5f\n", pi)
	fmt.Printf("App: %s\n", appName)
	fmt.Printf("Max Users: %d\n\n", maxUsers)

	// Multiple constants
	const (
		StatusActive   = "active"
		StatusInactive = "inactive"
		StatusPending  = "pending"
	)
	fmt.Printf("Statuses: %s, %s, %s\n\n", StatusActive, StatusInactive, StatusPending)

	// ===== 4. ZERO VALUES =====
	
	fmt.Println("=== Zero Values (Default Values) ===")
	
	// Variables declared without initial value get "zero values"
	var defaultInt int
	var defaultFloat float64
	var defaultBool bool
	var defaultString string
	
	fmt.Printf("Default int: %d\n", defaultInt)         // 0
	fmt.Printf("Default float: %.1f\n", defaultFloat)   // 0.0
	fmt.Printf("Default bool: %t\n", defaultBool)       // false
	fmt.Printf("Default string: '%s'\n\n", defaultString) // "" (empty string)

	// ===== 5. TYPE CONVERSION =====
	
	fmt.Println("=== Type Conversion ===")
	
	var intValue int = 42
	var floatValue float64 = float64(intValue) // Convert int to float64
	var backToInt int = int(floatValue)        // Convert float64 to int
	
	fmt.Printf("Original int: %d\n", intValue)
	fmt.Printf("Converted to float: %.1f\n", floatValue)
	fmt.Printf("Back to int: %d\n\n", backToInt)

	// ===== 6. PRACTICAL EXAMPLE =====
	
	fmt.Println("=== Practical Example: User Profile ===")
	
	// Creating a simple user profile
	username := "gopher123"
	userAge := 28
	userEmail := "gopher@example.com"
	isPremium := true
	accountBalance := 150.75
	
	fmt.Println("User Profile:")
	fmt.Printf("  Username: %s\n", username)
	fmt.Printf("  Age: %d years old\n", userAge)
	fmt.Printf("  Email: %s\n", userEmail)
	fmt.Printf("  Premium Member: %t\n", isPremium)
	fmt.Printf("  Account Balance: $%.2f\n", accountBalance)

	fmt.Println("\n✅ You've learned about variables and data types!")
}
