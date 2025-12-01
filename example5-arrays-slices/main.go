package main

import "fmt"

func main() {
	fmt.Println("=== Arrays and Slices in Go ===")

	// ===== 1. ARRAYS =====
	fmt.Println("\n--- Arrays ---")

	// Array declaration with size
	var numbers [5]int
	fmt.Printf("Empty array: %v\n", numbers) // [0 0 0 0 0]

	// Initialize with values
	primes := [5]int{2, 3, 5, 7, 11}
	fmt.Printf("Primes: %v\n", primes)

	// Let Go count the size
	colors := [...]string{"red", "green", "blue"}
	fmt.Printf("Colors: %v (length: %d)\n", colors, len(colors))

	// Access elements
	fmt.Printf("First prime: %d\n", primes[0])
	fmt.Printf("Last prime: %d\n", primes[4])

	// Modify elements
	numbers[0] = 10
	numbers[1] = 20
	fmt.Printf("Modified array: %v\n", numbers)

	// Array length
	fmt.Printf("Array length: %d\n", len(primes))

	// Iterate over array
	fmt.Print("Iterating: ")
	for i := 0; i < len(primes); i++ {
		fmt.Printf("%d ", primes[i])
	}
	fmt.Println()

	// Iterate with range
	fmt.Print("Using range: ")
	for index, value := range primes {
		fmt.Printf("[%d]=%d ", index, value)
	}
	fmt.Println()

	// ===== 2. SLICES =====
	fmt.Println("\n--- Slices ---")

	// Slice declaration (no size)
	var scores []int
	fmt.Printf("Empty slice: %v (length: %d, capacity: %d)\n", scores, len(scores), cap(scores))

	// Create slice with make
	grades := make([]int, 3)      // length 3, capacity 3
	fmt.Printf("Made slice: %v\n", grades)

	capacitySlice := make([]int, 3, 5) // length 3, capacity 5
	fmt.Printf("Slice with capacity: %v (len: %d, cap: %d)\n", capacitySlice, len(capacitySlice), cap(capacitySlice))

	// Slice literal
	fruits := []string{"apple", "banana", "cherry"}
	fmt.Printf("Fruits: %v\n", fruits)

	// ===== 3. SLICE OPERATIONS =====
	fmt.Println("\n--- Slice Operations ---")

	// Append elements
	fruits = append(fruits, "date")
	fmt.Printf("After append: %v\n", fruits)

	// Append multiple elements
	fruits = append(fruits, "elderberry", "fig")
	fmt.Printf("After multiple append: %v\n", fruits)

	// Append slice to slice
	moreFruits := []string{"grape", "honeydew"}
	fruits = append(fruits, moreFruits...)
	fmt.Printf("After appending slice: %v\n", fruits)

	// Slicing (creating sub-slices)
	nums := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Printf("Original: %v\n", nums)
	fmt.Printf("nums[2:5]: %v\n", nums[2:5])   // [2 3 4]
	fmt.Printf("nums[:4]: %v\n", nums[:4])     // [0 1 2 3]
	fmt.Printf("nums[6:]: %v\n", nums[6:])     // [6 7 8 9]
	fmt.Printf("nums[:]: %v\n", nums[:])       // [0 1 2 3 4 5 6 7 8 9]

	// Copy slices
	source := []int{1, 2, 3}
	destination := make([]int, len(source))
	copied := copy(destination, source)
	fmt.Printf("Copied %d elements: %v\n", copied, destination)

	// ===== 4. SLICE INTERNALS =====
	fmt.Println("\n--- Slice Internals ---")

	// Slices are references to arrays
	original := []int{1, 2, 3, 4, 5}
	reference := original
	reference[0] = 999
	fmt.Printf("Original: %v\n", original)   // [999 2 3 4 5] - changed!
	fmt.Printf("Reference: %v\n", reference) // [999 2 3 4 5]

	// Slicing shares underlying array
	slice1 := []int{1, 2, 3, 4, 5}
	slice2 := slice1[1:4]
	slice2[0] = 100
	fmt.Printf("Slice1: %v\n", slice1) // [1 100 3 4 5] - changed!
	fmt.Printf("Slice2: %v\n", slice2) // [100 3 4]

	// ===== 5. MULTI-DIMENSIONAL SLICES =====
	fmt.Println("\n--- Multi-dimensional Slices ---")

	// 2D slice (slice of slices)
	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}
	fmt.Println("Matrix:")
	for i, row := range matrix {
		fmt.Printf("Row %d: %v\n", i, row)
	}

	// Access element
	fmt.Printf("Element [1][2]: %d\n", matrix[1][2]) // 6

	// ===== 6. COMMON OPERATIONS =====
	fmt.Println("\n--- Common Operations ---")

	// Check if slice is empty
	var emptySlice []int
	if len(emptySlice) == 0 {
		fmt.Println("Slice is empty")
	}

	// Remove element at index
	items := []string{"a", "b", "c", "d", "e"}
	indexToRemove := 2
	items = append(items[:indexToRemove], items[indexToRemove+1:]...)
	fmt.Printf("After removing index 2: %v\n", items) // [a b d e]

	// Insert element at index
	items = []string{"a", "b", "d", "e"}
	indexToInsert := 2
	valueToInsert := "c"
	items = append(items[:indexToInsert], append([]string{valueToInsert}, items[indexToInsert:]...)...)
	fmt.Printf("After inserting 'c' at index 2: %v\n", items) // [a b c d e]

	// Reverse slice
	toReverse := []int{1, 2, 3, 4, 5}
	for i, j := 0, len(toReverse)-1; i < j; i, j = i+1, j-1 {
		toReverse[i], toReverse[j] = toReverse[j], toReverse[i]
	}
	fmt.Printf("Reversed: %v\n", toReverse)

	// ===== 7. PRACTICAL EXAMPLES =====
	fmt.Println("\n--- Practical Examples ---")

	// Filter even numbers
	allNumbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	evenNumbers := filterEven(allNumbers)
	fmt.Printf("Even numbers: %v\n", evenNumbers)

	// Find maximum
	values := []int{15, 42, 8, 23, 16}
	max := findMaxInSlice(values)
	fmt.Printf("Maximum value: %d\n", max)

	// Sum of slice
	sum := sumSlice(values)
	fmt.Printf("Sum: %d\n", sum)

	// Contains check
	names := []string{"Alice", "Bob", "Charlie"}
	if contains(names, "Bob") {
		fmt.Println("Bob is in the list")
	}

	// Remove duplicates
	withDuplicates := []int{1, 2, 2, 3, 3, 3, 4, 5, 5}
	unique := removeDuplicates(withDuplicates)
	fmt.Printf("Unique values: %v\n", unique)

	fmt.Println("\n✅ You've mastered arrays and slices!")
}

// ===== HELPER FUNCTIONS =====

// Filter even numbers from slice
func filterEven(numbers []int) []int {
	var result []int
	for _, num := range numbers {
		if num%2 == 0 {
			result = append(result, num)
		}
	}
	return result
}

// Find maximum in slice
func findMaxInSlice(numbers []int) int {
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

// Sum all elements in slice
func sumSlice(numbers []int) int {
	sum := 0
	for _, num := range numbers {
		sum += num
	}
	return sum
}

// Check if slice contains value
func contains(slice []string, value string) bool {
	for _, item := range slice {
		if item == value {
			return true
		}
	}
	return false
}

// Remove duplicates from slice
func removeDuplicates(numbers []int) []int {
	seen := make(map[int]bool)
	var result []int
	for _, num := range numbers {
		if !seen[num] {
			seen[num] = true
			result = append(result, num)
		}
	}
	return result
}
