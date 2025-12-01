# Example 4: Functions 🔧

## Overview

Learn how to create and use functions in Go, including multiple return values, variadic functions, closures, and more.

## What You'll Learn

- ✅ Function declaration and calling
- ✅ Parameters and return values
- ✅ Multiple return values
- ✅ Named return values
- ✅ Variadic functions
- ✅ Functions as values
- ✅ Anonymous functions and closures

## Code Explanation

### 1. Basic Function Declaration

```go
func functionName(parameter type) returnType {
    // function body
    return value
}
```

#### Simple Function

```go
func greet() {
    fmt.Println("Hello!")
}
```

- No parameters, no return value
- Just executes code

#### Function with Parameters

```go
func greetPerson(name string) {
    fmt.Printf("Hello, %s!\n", name)
}
```

#### Function with Return Value

```go
func add(a int, b int) int {
    return a + b
}

// Shorter syntax (same type)
func multiply(a, b int) int {
    return a * b
}
```

### 2. Multiple Return Values

Go functions can return multiple values - very useful!

```go
func calculate(a, b int) (int, int) {
    sum := a + b
    product := a * b
    return sum, product
}

// Usage
sum, product := calculate(4, 5)
```

#### Common Pattern: Value and Error

```go
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("cannot divide by zero")
    }
    return a / b, nil
}

// Usage
result, err := divide(10, 2)
if err != nil {
    fmt.Println("Error:", err)
} else {
    fmt.Println("Result:", result)
}
```

**Why this pattern?**
- Go doesn't have exceptions
- Functions return errors explicitly
- Caller must handle errors

#### Ignoring Return Values

```go
sum, _ := calculate(3, 7)  // Ignore product
```

Use `_` (blank identifier) to ignore values you don't need.

### 3. Named Return Values

```go
func rectangleStats(length, width int) (area int, perimeter int) {
    area = length * width
    perimeter = 2 * (length + width)
    return  // "naked return" - returns named values
}
```

**Benefits:**
- Self-documenting
- Can use naked return
- Variables are pre-declared

**Warning:** Naked returns can reduce readability in long functions.

### 4. Variadic Functions

Accept variable number of arguments:

```go
func sumAll(numbers ...int) int {
    total := 0
    for _, num := range numbers {
        total += num
    }
    return total
}

// Usage
sumAll(1, 2, 3)           // 6
sumAll(1, 2, 3, 4, 5)     // 15
sumAll()                   // 0

// Pass slice
nums := []int{10, 20, 30}
sumAll(nums...)            // 60
```

**Key points:**
- `...type` syntax
- Must be last parameter
- Received as a slice
- Use `...` to unpack slice when calling

### 5. Functions as Values

Functions are first-class citizens in Go!

```go
// Assign to variable
myFunc := add
result := myFunc(5, 3)

// Pass as parameter
func applyOperation(a, b int, op func(int, int) int) int {
    return op(a, b)
}

result = applyOperation(10, 5, add)
result = applyOperation(10, 5, multiply)
```

### 6. Anonymous Functions

Functions without names:

```go
// Define and call immediately
func() {
    fmt.Println("Anonymous function")
}()

// With parameters
func(name string) {
    fmt.Printf("Hello, %s!\n", name)
}("Alice")

// Assign to variable
square := func(x int) int {
    return x * x
}
result := square(5)  // 25
```

### 7. Closures

Functions that "remember" their environment:

```go
func makeCounter() func() int {
    count := 0  // This variable is "captured"
    return func() int {
        count++
        return count
    }
}

counter := makeCounter()
fmt.Println(counter())  // 1
fmt.Println(counter())  // 2
fmt.Println(counter())  // 3
```

**How it works:**
- Inner function has access to outer function's variables
- Variables are "captured" and persist between calls
- Each call to `makeCounter()` creates a new closure with its own `count`

## Function Patterns

### Error Handling Pattern

```go
result, err := someFunction()
if err != nil {
    // Handle error
    return err
}
// Use result
```

### Validation Pattern

```go
func validateAge(age int) error {
    if age < 0 {
        return fmt.Errorf("age cannot be negative")
    }
    if age > 150 {
        return fmt.Errorf("age too high")
    }
    return nil
}
```

### Builder Pattern

```go
func buildMessage(parts ...string) string {
    return strings.Join(parts, " ")
}
```

## How to Run

```bash
cd example4-functions
go run main.go
```

## Expected Output

```
=== Functions in Go ===

--- Basic Function Calls ---
Hello, World!
Hello, Alice!
5 + 3 = 8
...
✅ You've mastered functions in Go!
```

## Common Mistakes to Avoid

1. ❌ **Not handling errors**
   ```go
   result, _ := divide(10, 0)  // Ignoring error!
   ```

2. ❌ **Wrong number of return values**
   ```go
   func add(a, b int) int, int {  // Error! Use (int, int)
   ```

3. ❌ **Unused return values**
   ```go
   divide(10, 2)  // Error if you don't use return values
   ```
   ✅ Use: `_, _ = divide(10, 2)` or assign to variables

4. ❌ **Naked return in long functions**
   ```go
   func longFunction() (a, b, c int) {
       // 50 lines of code...
       return  // Hard to see what's returned
   }
   ```

5. ❌ **Modifying variadic parameter**
   ```go
   func modify(nums ...int) {
       nums[0] = 999  // Modifies caller's slice!
   }
   ```

## Try It Yourself! 🎯

1. Create a function that converts Celsius to Fahrenheit
2. Write a function that returns min and max of three numbers
3. Create a function that checks if a number is prime
4. Implement a function that calculates power (x^n)
5. Write a variadic function that finds the average
6. Create a closure that generates sequential IDs

## Key Takeaways

- 📝 **Syntax**: `func name(params) returnType { }`
- 🔄 **Multiple returns**: Very common, especially with errors
- 📛 **Named returns**: Self-documenting but use wisely
- 📚 **Variadic**: `...type` for variable arguments
- 🎯 **First-class**: Functions can be values
- 🔒 **Closures**: Functions that capture variables
- ⚠️ **Errors**: Always handle them, don't ignore!

## Best Practices

1. ✅ Keep functions small and focused
2. ✅ Use descriptive names
3. ✅ Return errors explicitly
4. ✅ Document exported functions
5. ✅ Prefer multiple returns over output parameters
6. ✅ Use variadic functions for flexibility

## Next Steps

Continue to [example5-arrays-slices](../example5-arrays-slices/) to learn about collections!

---

**Remember:** Functions are the building blocks of Go programs. Master them well!
