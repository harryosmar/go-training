package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println("=== Functions in Go ===")

	// ===== 1. CALLING FUNCTIONS =====
	fmt.Println("\n--- Basic Function Calls ---")

	// Simple function call
	greet()

	// Function with parameters
	greetPerson("Alice")

	// Function with return value
	result := add(5, 3)
	fmt.Printf("5 + 3 = %d\n", result)

	// Using return value directly
	fmt.Printf("10 + 7 = %d\n", add(10, 7))

	// ===== 2. MULTIPLE RETURN VALUES =====
	fmt.Println("\n--- Multiple Return Values ---")

	// Function returning multiple values
	sum, product := calculate(4, 5)
	fmt.Printf("Sum: %d, Product: %d\n", sum, product)

	// Ignoring return values with _
	onlySum, _ := calculate(3, 7)
	fmt.Printf("Only sum: %d\n", onlySum)

	// Common pattern: returning value and error
	quotient, err := divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("10 / 2 = %.2f\n", quotient)
	}

	// Division by zero
	_, err = divide(10, 0)
	if err != nil {
		fmt.Println("Error:", err)
	}

	// ===== 3. NAMED RETURN VALUES =====
	fmt.Println("\n--- Named Return Values ---")

	area, perimeter := rectangleStats(5, 3)
	fmt.Printf("Rectangle 5x3 - Area: %d, Perimeter: %d\n", area, perimeter)

	// ===== 4. VARIADIC FUNCTIONS =====
	fmt.Println("\n--- Variadic Functions ---")

	// Function that accepts variable number of arguments
	fmt.Printf("Sum of 1,2,3: %d\n", sumAll(1, 2, 3))
	fmt.Printf("Sum of 1,2,3,4,5: %d\n", sumAll(1, 2, 3, 4, 5))
	fmt.Printf("Sum of nothing: %d\n", sumAll())

	// Passing a slice to variadic function
	numbers := []int{10, 20, 30, 40}
	fmt.Printf("Sum of slice: %d\n", sumAll(numbers...))

	// ===== 5. FUNCTIONS AS VALUES =====
	fmt.Println("\n--- Functions as Values ---")

	// Assign function to variable
	myFunc := add
	fmt.Printf("Using function variable: %d\n", myFunc(8, 2))

	// Pass function as parameter
	result = applyOperation(10, 5, add)
	fmt.Printf("Apply add: %d\n", result)

	result = applyOperation(10, 5, multiply)
	fmt.Printf("Apply multiply: %d\n", result)

	// ===== 6. ANONYMOUS FUNCTIONS =====
	fmt.Println("\n--- Anonymous Functions ---")

	// Define and call immediately
	func() {
		fmt.Println("This is an anonymous function")
	}()

	// Anonymous function with parameters
	func(name string) {
		fmt.Printf("Hello, %s!\n", name)
	}("Bob")

	// Assign anonymous function to variable
	square := func(x int) int {
		return x * x
	}
	fmt.Printf("Square of 7: %d\n", square(7))

	// ===== 7. CLOSURES =====
	fmt.Println("\n--- Closures ---")

	// Function that returns a function
	counter := makeCounter()
	fmt.Println("Counter:", counter()) // 1
	fmt.Println("Counter:", counter()) // 2
	fmt.Println("Counter:", counter()) // 3

	// Another counter instance
	counter2 := makeCounter()
	fmt.Println("Counter2:", counter2()) // 1

	// ===== 8. PRACTICAL EXAMPLES =====
	fmt.Println("\n--- Practical Examples ---")

	// Check if number is even
	if isEven(10) {
		fmt.Println("10 is even")
	}

	// Find maximum
	max := findMax(15, 23, 8, 42, 16)
	fmt.Printf("Maximum: %d\n", max)

	// Reverse a string
	reversed := reverseString("Hello")
	fmt.Printf("Reversed: %s\n", reversed)

	// Check palindrome
	word := "racecar"
	if isPalindrome(word) {
		fmt.Printf("%s is a palindrome\n", word)
	}

	// Fibonacci
	fmt.Print("Fibonacci sequence: ")
	for i := 0; i < 10; i++ {
		fmt.Printf("%d ", fibonacci(i))
	}
	fmt.Println()

	fmt.Println("\n✅ You've mastered functions in Go!")
}

// ===== FUNCTION DEFINITIONS =====

// Simple function with no parameters or return value
func greet() {
	fmt.Println("Hello, World!")
}

// Function with parameter
func greetPerson(name string) {
	fmt.Printf("Hello, %s!\n", name)
}

// Function with parameters and return value
func add(a int, b int) int {
	return a + b
}

// Shorter syntax when parameters have same type
func multiply(a, b int) int {
	return a * b
}

// Function with multiple return values
func calculate(a, b int) (int, int) {
	sum := a + b
	product := a * b
	return sum, product
}

// Function returning value and error (common pattern)
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide by zero")
	}
	return a / b, nil
}

// Named return values
func rectangleStats(length, width int) (area int, perimeter int) {
	area = length * width
	perimeter = 2 * (length + width)
	return // naked return (returns named values)
}

// Variadic function (accepts variable number of arguments)
func sumAll(numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

// Function that takes another function as parameter
func applyOperation(a, b int, operation func(int, int) int) int {
	return operation(a, b)
}

// Function that returns a function (closure)
func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// Check if number is even
func isEven(n int) bool {
	return n%2 == 0
}

// Find maximum in variadic arguments
func findMax(numbers ...int) int {
	if len(numbers) == 0 {
		return 0
	}
	max := numbers[0]
	for _, num := range numbers {
		if num > max {
			max = num
		}
	}
	return max
}

// Reverse a string
func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// Check if string is palindrome
func isPalindrome(s string) bool {
	s = strings.ToLower(s)
	return s == reverseString(s)
}

// Calculate fibonacci number (recursive)
func fibonacci(n int) int {
	if n <= 1 {
		return n
	}
	return fibonacci(n-1) + fibonacci(n-2)
}
