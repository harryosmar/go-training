package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("=== Maps in Go ===")

	// ===== 1. MAP DECLARATION =====
	fmt.Println("\n--- Map Declaration ---")

	// Using make
	ages := make(map[string]int)
	fmt.Printf("Empty map: %v\n", ages)

	// Map literal
	scores := map[string]int{
		"Alice": 95,
		"Bob":   87,
		"Carol": 92,
	}
	fmt.Printf("Scores: %v\n", scores)

	// Map with different types
	userInfo := map[string]interface{}{
		"name":    "John",
		"age":     30,
		"active":  true,
		"balance": 1500.50,
	}
	fmt.Printf("User info: %v\n", userInfo)

	// ===== 2. BASIC OPERATIONS =====
	fmt.Println("\n--- Basic Operations ---")

	// Add/Update elements
	ages["Alice"] = 25
	ages["Bob"] = 30
	ages["Carol"] = 28
	fmt.Printf("Ages: %v\n", ages)

	// Update existing
	ages["Alice"] = 26
	fmt.Printf("Updated Alice's age: %v\n", ages)

	// Access elements
	aliceAge := ages["Alice"]
	fmt.Printf("Alice's age: %d\n", aliceAge)

	// Access non-existent key (returns zero value)
	davidAge := ages["David"]
	fmt.Printf("David's age (not in map): %d\n", davidAge) // 0

	// Check if key exists (the right way!)
	age, exists := ages["Alice"]
	if exists {
		fmt.Printf("Alice exists with age: %d\n", age)
	}

	age, exists = ages["David"]
	if !exists {
		fmt.Println("David does not exist in map")
	}

	// Delete element
	delete(ages, "Bob")
	fmt.Printf("After deleting Bob: %v\n", ages)

	// Map length
	fmt.Printf("Number of entries: %d\n", len(ages))

	// ===== 3. ITERATING OVER MAPS =====
	fmt.Println("\n--- Iterating Over Maps ---")

	// Iterate with range
	fmt.Println("All scores:")
	for name, score := range scores {
		fmt.Printf("  %s: %d\n", name, score)
	}

	// Iterate only keys
	fmt.Print("Names: ")
	for name := range scores {
		fmt.Printf("%s ", name)
	}
	fmt.Println()

	// Iterate only values
	fmt.Print("Scores: ")
	for _, score := range scores {
		fmt.Printf("%d ", score)
	}
	fmt.Println()

	// ===== 4. MAPS WITH COMPLEX VALUES =====
	fmt.Println("\n--- Maps with Complex Values ---")

	// Map of slices
	studentGrades := map[string][]int{
		"Alice": {90, 85, 92},
		"Bob":   {78, 82, 88},
		"Carol": {95, 93, 97},
	}

	fmt.Println("Student grades:")
	for student, grades := range studentGrades {
		fmt.Printf("  %s: %v\n", student, grades)
	}

	// Map of maps
	cities := map[string]map[string]interface{}{
		"New York": {
			"population": 8336000,
			"country":    "USA",
		},
		"Tokyo": {
			"population": 13960000,
			"country":    "Japan",
		},
	}

	fmt.Println("\nCity information:")
	for city, info := range cities {
		fmt.Printf("  %s: %v\n", city, info)
	}

	// ===== 5. COMMON PATTERNS =====
	fmt.Println("\n--- Common Patterns ---")

	// Count occurrences
	words := []string{"apple", "banana", "apple", "cherry", "banana", "apple"}
	wordCount := make(map[string]int)
	for _, word := range words {
		wordCount[word]++
	}
	fmt.Printf("Word count: %v\n", wordCount)

	// Group by category
	items := []string{"apple", "banana", "carrot", "avocado", "broccoli", "apricot"}
	grouped := make(map[rune][]string)
	for _, item := range items {
		firstLetter := rune(item[0])
		grouped[firstLetter] = append(grouped[firstLetter], item)
	}
	fmt.Println("Grouped by first letter:")
	for letter, group := range grouped {
		fmt.Printf("  %c: %v\n", letter, group)
	}

	// Set implementation (map with bool values)
	uniqueNumbers := make(map[int]bool)
	numbers := []int{1, 2, 3, 2, 4, 3, 5, 1}
	for _, num := range numbers {
		uniqueNumbers[num] = true
	}
	fmt.Print("Unique numbers: ")
	for num := range uniqueNumbers {
		fmt.Printf("%d ", num)
	}
	fmt.Println()

	// ===== 6. SORTED ITERATION =====
	fmt.Println("\n--- Sorted Iteration ---")

	// Maps are unordered! To iterate in order, sort keys first
	products := map[string]float64{
		"laptop":  999.99,
		"mouse":   29.99,
		"keyboard": 79.99,
		"monitor": 299.99,
	}

	// Get keys and sort them
	var keys []string
	for key := range products {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	// Iterate in sorted order
	fmt.Println("Products (sorted):")
	for _, key := range keys {
		fmt.Printf("  %s: $%.2f\n", key, products[key])
	}

	// ===== 7. PRACTICAL EXAMPLES =====
	fmt.Println("\n--- Practical Examples ---")

	// Example 1: Phone book
	phoneBook := map[string]string{
		"Alice":   "555-1234",
		"Bob":     "555-5678",
		"Charlie": "555-9012",
	}

	// Look up number
	name := "Alice"
	if phone, found := phoneBook[name]; found {
		fmt.Printf("%s's phone: %s\n", name, phone)
	}

	// Example 2: Inventory system
	inventory := map[string]int{
		"apples":  50,
		"bananas": 30,
		"oranges": 25,
	}

	// Sell items
	sellItem(inventory, "apples", 10)
	sellItem(inventory, "bananas", 5)
	fmt.Printf("Inventory after sales: %v\n", inventory)

	// Example 3: Cache/Memoization
	cache := make(map[int]int)
	fmt.Printf("Fibonacci(10) = %d\n", fibonacciMemo(10, cache))
	fmt.Printf("Fibonacci(15) = %d\n", fibonacciMemo(15, cache))
	fmt.Printf("Cache size: %d\n", len(cache))

	// Example 4: Character frequency
	text := "hello world"
	freq := characterFrequency(text)
	fmt.Println("\nCharacter frequency:")
	for char, count := range freq {
		fmt.Printf("  '%c': %d\n", char, count)
	}

	fmt.Println("\n✅ You've mastered maps in Go!")
}

// ===== HELPER FUNCTIONS =====

// Sell items from inventory
func sellItem(inventory map[string]int, item string, quantity int) {
	if current, exists := inventory[item]; exists {
		if current >= quantity {
			inventory[item] -= quantity
			fmt.Printf("Sold %d %s\n", quantity, item)
		} else {
			fmt.Printf("Not enough %s in stock\n", item)
		}
	} else {
		fmt.Printf("Item %s not found\n", item)
	}
}

// Fibonacci with memoization
func fibonacciMemo(n int, cache map[int]int) int {
	// Check cache first
	if val, found := cache[n]; found {
		return val
	}

	// Base cases
	if n <= 1 {
		return n
	}

	// Calculate and cache
	result := fibonacciMemo(n-1, cache) + fibonacciMemo(n-2, cache)
	cache[n] = result
	return result
}

// Count character frequency
func characterFrequency(text string) map[rune]int {
	freq := make(map[rune]int)
	for _, char := range text {
		if char != ' ' { // Skip spaces
			freq[char]++
		}
	}
	return freq
}
