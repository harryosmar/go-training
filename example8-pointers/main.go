package main

import "fmt"

func main() {
	fmt.Println("=== Pointers in Go ===")

	// ===== 1. POINTER BASICS =====
	fmt.Println("\n--- Pointer Basics ---")

	// Regular variable
	x := 42
	fmt.Printf("x = %d\n", x)
	fmt.Printf("Address of x: %p\n", &x)

	// Pointer variable (stores memory address)
	var ptr *int
	ptr = &x
	fmt.Printf("ptr = %p (address it stores)\n", ptr)
	fmt.Printf("*ptr = %d (value at that address)\n", *ptr)

	// & = address operator (get address of variable)
	// * = dereference operator (get value at address)

	// ===== 2. DECLARING POINTERS =====
	fmt.Println("\n--- Declaring Pointers ---")

	// Method 1: Declare then assign
	var p1 *int
	y := 100
	p1 = &y
	fmt.Printf("p1 points to: %d\n", *p1)

	// Method 2: Short declaration
	z := 200
	p2 := &z
	fmt.Printf("p2 points to: %d\n", *p2)

	// Method 3: Using new (allocates memory, returns pointer)
	p3 := new(int)
	*p3 = 300
	fmt.Printf("p3 points to: %d\n", *p3)

	// ===== 3. ZERO VALUE OF POINTERS =====
	fmt.Println("\n--- Zero Value ---")

	var nilPtr *int
	fmt.Printf("Nil pointer: %v\n", nilPtr)
	if nilPtr == nil {
		fmt.Println("Pointer is nil (doesn't point to anything)")
	}

	// Dereferencing nil pointer causes panic!
	// fmt.Println(*nilPtr)  // DON'T DO THIS!

	// ===== 4. MODIFYING VALUES THROUGH POINTERS =====
	fmt.Println("\n--- Modifying Through Pointers ---")

	value := 10
	fmt.Printf("Before: value = %d\n", value)

	valuePtr := &value
	*valuePtr = 20 // Modify value through pointer
	fmt.Printf("After: value = %d\n", value)

	// ===== 5. POINTERS WITH FUNCTIONS =====
	fmt.Println("\n--- Pointers with Functions ---")

	// Pass by value (copy)
	a := 5
	fmt.Printf("Before doubleValue: a = %d\n", a)
	doubleValue(a)
	fmt.Printf("After doubleValue: a = %d (unchanged)\n", a)

	// Pass by pointer (reference)
	fmt.Printf("Before doublePointer: a = %d\n", a)
	doublePointer(&a)
	fmt.Printf("After doublePointer: a = %d (changed!)\n", a)

	// ===== 6. POINTERS WITH STRUCTS =====
	fmt.Println("\n--- Pointers with Structs ---")

	// Create struct
	person1 := Person{Name: "Alice", Age: 25}
	fmt.Printf("person1: %+v\n", person1)

	// Pass by value (copy)
	updatePersonValue(person1)
	fmt.Printf("After updatePersonValue: %+v (unchanged)\n", person1)

	// Pass by pointer (reference)
	updatePersonPointer(&person1)
	fmt.Printf("After updatePersonPointer: %+v (changed!)\n", person1)

	// Pointer to struct
	person2 := &Person{Name: "Bob", Age: 30}
	fmt.Printf("person2: %+v\n", person2)

	// Go automatically dereferences
	person2.Age = 31 // Same as (*person2).Age = 31
	fmt.Printf("Updated person2: %+v\n", person2)

	// ===== 7. POINTERS TO POINTERS =====
	fmt.Println("\n--- Pointers to Pointers ---")

	num := 42
	ptr1 := &num
	ptr2 := &ptr1 // Pointer to pointer

	fmt.Printf("num = %d\n", num)
	fmt.Printf("*ptr1 = %d\n", *ptr1)
	fmt.Printf("**ptr2 = %d\n", **ptr2)

	**ptr2 = 100 // Modify through pointer to pointer
	fmt.Printf("After modification: num = %d\n", num)

	// ===== 8. POINTERS WITH SLICES =====
	fmt.Println("\n--- Pointers with Slices ---")

	// Slices are already reference types!
	slice := []int{1, 2, 3}
	fmt.Printf("Before: %v\n", slice)

	modifySlice(slice) // No pointer needed
	fmt.Printf("After: %v (changed!)\n", slice)

	// But pointer to slice is different
	appendToSlice(&slice)
	fmt.Printf("After append: %v\n", slice)

	// ===== 9. POINTERS WITH MAPS =====
	fmt.Println("\n--- Pointers with Maps ---")

	// Maps are also reference types
	ages := map[string]int{"Alice": 25, "Bob": 30}
	fmt.Printf("Before: %v\n", ages)

	modifyMap(ages) // No pointer needed
	fmt.Printf("After: %v (changed!)\n", ages)

	// ===== 10. PRACTICAL EXAMPLES =====
	fmt.Println("\n--- Practical Examples ---")

	// Example 1: Swap two values
	x1, x2 := 10, 20
	fmt.Printf("Before swap: x1=%d, x2=%d\n", x1, x2)
	swap(&x1, &x2)
	fmt.Printf("After swap: x1=%d, x2=%d\n", x1, x2)

	// Example 2: Initialize struct
	user := &User{}
	initializeUser(user)
	fmt.Printf("Initialized user: %+v\n", user)

	// Example 3: Linked list node
	node1 := &Node{Value: 1}
	node2 := &Node{Value: 2}
	node3 := &Node{Value: 3}

	node1.Next = node2
	node2.Next = node3

	fmt.Println("Linked list:")
	printList(node1)

	// Example 4: Optional values
	result := findUser("Alice")
	if result != nil {
		fmt.Printf("Found user: %+v\n", result)
	} else {
		fmt.Println("User not found")
	}

	// ===== 11. WHEN TO USE POINTERS =====
	fmt.Println("\n--- When to Use Pointers ---")

	// Large struct - use pointer to avoid copying
	largeData := &LargeStruct{
		Data: [1000]int{1, 2, 3}, // Large array
	}
	processLargeStruct(largeData) // Efficient

	// Small struct - value is fine
	point := Point{X: 10, Y: 20}
	distance := calculateDistance(point) // Copy is cheap
	fmt.Printf("Distance: %.2f\n", distance)

	fmt.Println("\n✅ You've mastered pointers in Go!")
}

// ===== TYPE DEFINITIONS =====

type Person struct {
	Name string
	Age  int
}

type User struct {
	ID       int
	Username string
	Email    string
}

type Node struct {
	Value int
	Next  *Node // Pointer to next node
}

type LargeStruct struct {
	Data [1000]int
}

type Point struct {
	X, Y float64
}

// ===== FUNCTION DEFINITIONS =====

// Pass by value (doesn't modify original)
func doubleValue(x int) {
	x = x * 2
	fmt.Printf("  Inside doubleValue: x = %d\n", x)
}

// Pass by pointer (modifies original)
func doublePointer(x *int) {
	*x = *x * 2
	fmt.Printf("  Inside doublePointer: *x = %d\n", *x)
}

// Pass struct by value
func updatePersonValue(p Person) {
	p.Age = 100
	fmt.Printf("  Inside updatePersonValue: %+v\n", p)
}

// Pass struct by pointer
func updatePersonPointer(p *Person) {
	p.Age = 100
	fmt.Printf("  Inside updatePersonPointer: %+v\n", p)
}

// Slices are reference types
func modifySlice(s []int) {
	s[0] = 999
}

// Append needs pointer to modify slice itself
func appendToSlice(s *[]int) {
	*s = append(*s, 4, 5, 6)
}

// Maps are reference types
func modifyMap(m map[string]int) {
	m["Charlie"] = 35
}

// Swap two values
func swap(a, b *int) {
	*a, *b = *b, *a
}

// Initialize struct through pointer
func initializeUser(u *User) {
	u.ID = 1
	u.Username = "johndoe"
	u.Email = "john@example.com"
}

// Print linked list
func printList(node *Node) {
	current := node
	for current != nil {
		fmt.Printf("%d -> ", current.Value)
		current = current.Next
	}
	fmt.Println("nil")
}

// Return pointer (or nil if not found)
func findUser(username string) *User {
	if username == "Alice" {
		return &User{
			ID:       1,
			Username: "Alice",
			Email:    "alice@example.com",
		}
	}
	return nil
}

// Process large struct efficiently
func processLargeStruct(ls *LargeStruct) {
	// Work with pointer to avoid copying
	fmt.Printf("Processing large struct with %d elements\n", len(ls.Data))
}

// Small struct - value is fine
func calculateDistance(p Point) float64 {
	return p.X + p.Y // Simplified
}
