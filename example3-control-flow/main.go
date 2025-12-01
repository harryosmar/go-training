package main

import "fmt"

func main() {
	fmt.Println("=== Control Flow in Go ===")

	// ===== 1. IF STATEMENTS =====
	fmt.Println("\n--- If Statements ---")

	age := 20

	// Simple if
	if age >= 18 {
		fmt.Println("You are an adult")
	}

	// If-else
	if age >= 21 {
		fmt.Println("You can drink alcohol in the US")
	} else {
		fmt.Println("You cannot drink alcohol in the US yet")
	}

	// If-else if-else
	score := 85
	if score >= 90 {
		fmt.Println("Grade: A")
	} else if score >= 80 {
		fmt.Println("Grade: B")
	} else if score >= 70 {
		fmt.Println("Grade: C")
	} else {
		fmt.Println("Grade: F")
	}

	// If with short statement (variable scoped to if block)
	if temperature := 75; temperature > 80 {
		fmt.Println("It's hot outside!")
	} else if temperature > 60 {
		fmt.Printf("Nice weather! Temperature: %d°F\n", temperature)
	} else {
		fmt.Println("It's cold outside!")
	}
	// Note: temperature variable is not accessible here

	// ===== 2. SWITCH STATEMENTS =====
	fmt.Println("\n--- Switch Statements ---")

	// Basic switch
	day := "Monday"
	switch day {
	case "Monday":
		fmt.Println("Start of the work week")
	case "Friday":
		fmt.Println("TGIF!")
	case "Saturday", "Sunday":
		fmt.Println("Weekend!")
	default:
		fmt.Println("Midweek day")
	}

	// Switch with expression
	hour := 14
	switch {
	case hour < 12:
		fmt.Println("Good morning!")
	case hour < 18:
		fmt.Println("Good afternoon!")
	default:
		fmt.Println("Good evening!")
	}

	// Switch with short statement
	switch time := "evening"; time {
	case "morning":
		fmt.Println("Time for breakfast")
	case "afternoon":
		fmt.Println("Time for lunch")
	case "evening":
		fmt.Println("Time for dinner")
	default:
		fmt.Println("Time for a snack")
	}

	// Type switch (advanced - for interfaces)
	var value interface{} = 42
	switch v := value.(type) {
	case int:
		fmt.Printf("Integer: %d\n", v)
	case string:
		fmt.Printf("String: %s\n", v)
	case bool:
		fmt.Printf("Boolean: %t\n", v)
	default:
		fmt.Printf("Unknown type: %T\n", v)
	}

	// ===== 3. FOR LOOPS =====
	fmt.Println("\n--- For Loops ---")

	// Traditional for loop
	fmt.Println("Counting 1 to 5:")
	for i := 1; i <= 5; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// While-style loop (Go only has 'for')
	fmt.Println("\nCountdown from 5:")
	count := 5
	for count > 0 {
		fmt.Printf("%d ", count)
		count--
	}
	fmt.Println("Blast off!")

	// Infinite loop with break
	fmt.Println("\nInfinite loop with break:")
	counter := 0
	for {
		counter++
		if counter > 3 {
			break // Exit the loop
		}
		fmt.Printf("Iteration %d\n", counter)
	}

	// Continue statement
	fmt.Println("\nSkipping even numbers:")
	for i := 1; i <= 10; i++ {
		if i%2 == 0 {
			continue // Skip even numbers
		}
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// Nested loops
	fmt.Println("\nMultiplication table (3x3):")
	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			fmt.Printf("%d ", i*j)
		}
		fmt.Println()
	}

	// Range loop (for arrays/slices - preview)
	fmt.Println("\nIterating over a slice:")
	numbers := []int{10, 20, 30, 40, 50}
	for index, value := range numbers {
		fmt.Printf("Index %d: Value %d\n", index, value)
	}

	// Range with only value
	fmt.Println("\nOnly values:")
	for _, value := range numbers {
		fmt.Printf("%d ", value)
	}
	fmt.Println()

	// ===== 4. PRACTICAL EXAMPLES =====
	fmt.Println("\n--- Practical Examples ---")

	// Example 1: Check if number is positive, negative, or zero
	num := -5
	if num > 0 {
		fmt.Printf("%d is positive\n", num)
	} else if num < 0 {
		fmt.Printf("%d is negative\n", num)
	} else {
		fmt.Printf("%d is zero\n", num)
	}

	// Example 2: Sum of numbers 1 to 10
	sum := 0
	for i := 1; i <= 10; i++ {
		sum += i
	}
	fmt.Printf("Sum of 1 to 10: %d\n", sum)

	// Example 3: Find factorial
	n := 5
	factorial := 1
	for i := 1; i <= n; i++ {
		factorial *= i
	}
	fmt.Printf("Factorial of %d: %d\n", n, factorial)

	// Example 4: FizzBuzz (classic programming challenge)
	fmt.Println("\nFizzBuzz (1-15):")
	for i := 1; i <= 15; i++ {
		if i%15 == 0 {
			fmt.Print("FizzBuzz ")
		} else if i%3 == 0 {
			fmt.Print("Fizz ")
		} else if i%5 == 0 {
			fmt.Print("Buzz ")
		} else {
			fmt.Printf("%d ", i)
		}
	}
	fmt.Println()

	fmt.Println("\n✅ You've mastered control flow in Go!")
}
