# Example 8: Pointers 👉

## Overview

Learn about pointers - variables that store memory addresses. Understanding pointers is crucial for efficient Go programming.

## What You'll Learn

- ✅ Pointer basics and syntax
- ✅ Address operator (&) and dereference operator (*)
- ✅ Pointers with functions
- ✅ Pointers with structs
- ✅ When to use pointers
- ✅ Common pointer patterns

## Code Explanation

### 1. What is a Pointer?

A pointer is a variable that stores the **memory address** of another variable.

```go
x := 42
ptr := &x  // ptr stores the address of x

fmt.Println(x)    // 42 (value)
fmt.Println(&x)   // 0xc0000... (address)
fmt.Println(ptr)  // 0xc0000... (same address)
fmt.Println(*ptr) // 42 (value at address)
```

### 2. Pointer Operators

#### & (Address Operator)

Gets the memory address of a variable:

```go
x := 10
ptr := &x  // ptr = address of x
```

#### * (Dereference Operator)

Gets the value at a memory address:

```go
value := *ptr  // Get value at address
*ptr = 20      // Set value at address
```

**Type notation:** `*int` means "pointer to int"

### 3. Declaring Pointers

```go
// Method 1: Declare then assign
var ptr *int
x := 42
ptr = &x

// Method 2: Short declaration
y := 100
ptr2 := &y

// Method 3: Using new
ptr3 := new(int)  // Allocates memory, returns pointer
*ptr3 = 200
```

### 4. Zero Value: nil

The zero value of a pointer is `nil`:

```go
var ptr *int
if ptr == nil {
    fmt.Println("Pointer is nil")
}

// Dereferencing nil causes panic!
// fmt.Println(*ptr)  // PANIC!
```

**Always check for nil before dereferencing!**

### 5. Pointers with Functions

#### Pass by Value (Copy)

```go
func double(x int) {
    x = x * 2  // Modifies copy
}

a := 5
double(a)
// a is still 5
```

#### Pass by Pointer (Reference)

```go
func double(x *int) {
    *x = *x * 2  // Modifies original
}

a := 5
double(&a)
// a is now 10
```

**Why use pointers?**
- Modify the original value
- Avoid copying large data structures
- More efficient for large structs

### 6. Pointers with Structs

```go
type Person struct {
    Name string
    Age  int
}

// Pass by value (copy)
func updateValue(p Person) {
    p.Age = 100  // Doesn't affect original
}

// Pass by pointer (reference)
func updatePointer(p *Person) {
    p.Age = 100  // Modifies original
}

person := Person{Name: "Alice", Age: 25}
updatePointer(&person)
// person.Age is now 100
```

#### Automatic Dereferencing

Go automatically dereferences struct pointers:

```go
p := &Person{Name: "Bob", Age: 30}
p.Age = 31        // Same as (*p).Age = 31
```

### 7. Reference Types

Some types are already references - no pointer needed:

#### Slices

```go
func modify(s []int) {
    s[0] = 999  // Modifies original slice
}

slice := []int{1, 2, 3}
modify(slice)
// slice is now [999, 2, 3]
```

**But:** To modify slice itself (length/capacity), use pointer:

```go
func appendTo(s *[]int) {
    *s = append(*s, 4)
}
```

#### Maps

```go
func modify(m map[string]int) {
    m["key"] = 100  // Modifies original map
}
```

#### Channels

```go
func send(ch chan int) {
    ch <- 42  // Sends to original channel
}
```

### 8. Common Patterns

#### Swap Function

```go
func swap(a, b *int) {
    *a, *b = *b, *a
}

x, y := 10, 20
swap(&x, &y)
// x=20, y=10
```

#### Optional Return (nil for not found)

```go
func findUser(id int) *User {
    if found {
        return &user
    }
    return nil
}

user := findUser(1)
if user != nil {
    // Use user
}
```

#### Initialization

```go
func initConfig(cfg *Config) {
    cfg.Host = "localhost"
    cfg.Port = 8080
}

config := &Config{}
initConfig(config)
```

#### Linked Structures

```go
type Node struct {
    Value int
    Next  *Node  // Pointer to next node
}

node1 := &Node{Value: 1}
node2 := &Node{Value: 2}
node1.Next = node2
```

### 9. When to Use Pointers

#### Use Pointers When:

✅ **Need to modify** the original value
```go
func increment(x *int) { *x++ }
```

✅ **Large structs** (avoid copying)
```go
func process(data *LargeStruct) { }
```

✅ **Optional values** (nil = not present)
```go
func find() *Result { return nil }
```

✅ **Shared state** (multiple references)
```go
cache := &Cache{}
```

#### Use Values When:

✅ **Small types** (int, bool, small structs)
```go
func add(a, b int) int { }
```

✅ **Immutability** desired
```go
func format(p Point) string { }
```

✅ **No modification** needed
```go
func display(p Person) { }
```

### 10. Pointer Arithmetic

**Go does NOT support pointer arithmetic!**

```go
ptr++  // Error! Not allowed in Go
```

This is a safety feature. Use slices instead.

## How to Run

```bash
cd example8-pointers
go run main.go
```

## Expected Output

```
=== Pointers in Go ===

--- Pointer Basics ---
x = 42
Address of x: 0xc000018030
...
✅ You've mastered pointers in Go!
```

## Common Mistakes to Avoid

1. ❌ **Dereferencing nil pointer**
   ```go
   var ptr *int
   fmt.Println(*ptr)  // PANIC!
   ```
   ✅ Check: `if ptr != nil { ... }`

2. ❌ **Forgetting & when passing to pointer parameter**
   ```go
   func modify(x *int) { }
   modify(10)  // Error!
   ```
   ✅ `modify(&x)`

3. ❌ **Using pointer when value is better**
   ```go
   func add(a, b *int) int {  // Unnecessary
   ```
   ✅ `func add(a, b int) int {`

4. ❌ **Comparing pointer values instead of what they point to**
   ```go
   if ptr1 == ptr2 {  // Compares addresses
   ```
   ✅ `if *ptr1 == *ptr2 {  // Compares values`

5. ❌ **Modifying through value receiver**
   ```go
   func (p Person) SetAge(age int) {
       p.Age = age  // Doesn't work!
   }
   ```
   ✅ `func (p *Person) SetAge(age int) {`

## Try It Yourself! 🎯

1. Create a function that swaps two strings using pointers
2. Implement a counter that increments through a pointer
3. Create a binary tree using struct pointers
4. Write a function that returns pointer to max value in slice
5. Build a simple cache using map of pointers
6. Implement a stack using pointers

## Key Takeaways

- 👉 **Pointer**: Stores memory address
- 📍 **&**: Get address of variable
- 🎯 **\***: Dereference (get value at address)
- 🔄 **Pass by pointer**: Modifies original
- 📋 **Pass by value**: Modifies copy
- 🏗️ **Structs**: Use pointers for large structs
- 🔗 **Reference types**: Slices, maps, channels already references
- ⚠️ **nil**: Always check before dereferencing
- 🚫 **No arithmetic**: Go doesn't allow pointer arithmetic

## Best Practices

1. ✅ Use pointers for large structs
2. ✅ Use pointers when modification needed
3. ✅ Check for nil before dereferencing
4. ✅ Use values for small, immutable data
5. ✅ Be consistent with receiver types
6. ✅ Return pointers for optional values (nil = none)
7. ✅ Don't over-use pointers - values are often better

## Memory Safety

Go provides memory safety:
- ✅ No pointer arithmetic
- ✅ Garbage collection (automatic memory management)
- ✅ No manual memory allocation/deallocation
- ✅ No dangling pointers
- ✅ No buffer overflows (with bounds checking)

## Performance Considerations

**Pointers can be:**
- ⚡ **Faster**: Avoid copying large structs
- 🐌 **Slower**: Extra indirection, pointer chasing
- 💾 **Memory**: Pointers themselves use memory

**Rule of thumb:**
- Small data (< 64 bytes): Use values
- Large data: Use pointers
- When in doubt: Profile!

## Next Steps

Congratulations! You've completed the basic Go training examples. 

**Continue learning:**
- Interfaces and polymorphism
- Concurrency (goroutines and channels)
- Error handling patterns
- Testing
- Packages and modules
- Standard library

---

**Pointers are powerful but use them wisely!** Prefer values when possible, pointers when necessary.
