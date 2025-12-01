# Example 5: Arrays and Slices 📚

## Overview

Learn about Go's two main collection types: arrays (fixed size) and slices (dynamic size). Slices are used much more frequently in Go.

## What You'll Learn

- ✅ Array declaration and usage
- ✅ Slice basics
- ✅ Slice operations (append, copy, slicing)
- ✅ Understanding slice internals
- ✅ Common slice patterns

## Code Explanation

### 1. Arrays

Arrays have a **fixed size** determined at compile time.

#### Declaration

```go
var numbers [5]int                    // [0 0 0 0 0]
primes := [5]int{2, 3, 5, 7, 11}     // With values
colors := [...]string{"red", "green"} // Let Go count
```

#### Key Points

- Size is part of the type: `[5]int` ≠ `[10]int`
- Fixed size, cannot grow or shrink
- Values are copied when passed to functions
- Zero value: all elements are zero values

#### Operations

```go
// Access
first := primes[0]

// Modify
primes[0] = 13

// Length
len(primes)  // 5

// Iterate
for i := 0; i < len(primes); i++ {
    fmt.Println(primes[i])
}

// Range
for index, value := range primes {
    fmt.Printf("%d: %d\n", index, value)
}
```

### 2. Slices

Slices are **dynamic** and much more commonly used than arrays.

#### Declaration

```go
// Empty slice
var scores []int

// Using make (length, capacity)
grades := make([]int, 3)       // len=3, cap=3
grades := make([]int, 3, 5)    // len=3, cap=5

// Slice literal
fruits := []string{"apple", "banana"}
```

#### Length vs Capacity

- **Length**: Number of elements in the slice
- **Capacity**: Number of elements in underlying array

```go
s := make([]int, 3, 5)
len(s)  // 3
cap(s)  // 5
```

### 3. Slice Operations

#### Append

```go
fruits := []string{"apple"}
fruits = append(fruits, "banana")           // Add one
fruits = append(fruits, "cherry", "date")   // Add multiple
fruits = append(fruits, moreFruits...)      // Add slice
```

**Important:** Always assign result back to the slice!

#### Slicing (Sub-slices)

```go
nums := []int{0, 1, 2, 3, 4, 5}

nums[2:5]   // [2 3 4] - from index 2 to 4
nums[:3]    // [0 1 2] - from start to index 2
nums[3:]    // [3 4 5] - from index 3 to end
nums[:]     // [0 1 2 3 4 5] - entire slice
```

**Syntax:** `slice[start:end]` (end is exclusive)

#### Copy

```go
source := []int{1, 2, 3}
dest := make([]int, len(source))
n := copy(dest, source)  // Returns number copied
```

**Important:** Destination must have enough space!

### 4. Slice Internals

Slices are **references** to underlying arrays!

```go
original := []int{1, 2, 3}
reference := original
reference[0] = 999
// original is now [999 2 3] - they share the array!
```

#### Sub-slices Share Memory

```go
slice1 := []int{1, 2, 3, 4, 5}
slice2 := slice1[1:4]  // [2 3 4]
slice2[0] = 100
// slice1 is now [1 100 3 4 5] - modified!
```

**To avoid this:** Use `copy()` to create independent slice.

### 5. Common Patterns

#### Check if Empty

```go
if len(slice) == 0 {
    // Empty
}
```

**Note:** Don't compare to `nil` for length check!

#### Remove Element

```go
// Remove element at index i
slice = append(slice[:i], slice[i+1:]...)
```

#### Insert Element

```go
// Insert value at index i
slice = append(slice[:i], append([]Type{value}, slice[i:]...)...)
```

#### Reverse Slice

```go
for i, j := 0, len(slice)-1; i < j; i, j = i+1, j-1 {
    slice[i], slice[j] = slice[j], slice[i]
}
```

#### Filter

```go
func filterEven(numbers []int) []int {
    var result []int
    for _, num := range numbers {
        if num%2 == 0 {
            result = append(result, num)
        }
    }
    return result
}
```

#### Contains

```go
func contains(slice []string, value string) bool {
    for _, item := range slice {
        if item == value {
            return true
        }
    }
    return false
}
```

### 6. Multi-dimensional Slices

```go
// 2D slice
matrix := [][]int{
    {1, 2, 3},
    {4, 5, 6},
    {7, 8, 9},
}

// Access
value := matrix[1][2]  // 6

// Iterate
for i, row := range matrix {
    for j, val := range row {
        fmt.Printf("[%d][%d] = %d\n", i, j, val)
    }
}
```

## How to Run

```bash
cd example5-arrays-slices
go run main.go
```

## Expected Output

```
=== Arrays and Slices in Go ===

--- Arrays ---
Empty array: [0 0 0 0 0]
Primes: [2 3 5 7 11]
...
✅ You've mastered arrays and slices!
```

## Arrays vs Slices

| Feature | Array | Slice |
|---------|-------|-------|
| Size | Fixed | Dynamic |
| Type | `[5]int` | `[]int` |
| Passed to function | By value (copied) | By reference |
| Can grow | No | Yes (append) |
| Usage | Rare | Very common |

## Common Mistakes to Avoid

1. ❌ **Forgetting to assign append result**
   ```go
   append(slice, value)  // Wrong! Result is lost
   ```
   ✅ `slice = append(slice, value)`

2. ❌ **Assuming slices are independent**
   ```go
   slice2 := slice1
   slice2[0] = 999  // Modifies slice1 too!
   ```

3. ❌ **Out of bounds access**
   ```go
   slice := []int{1, 2, 3}
   value := slice[5]  // Panic!
   ```

4. ❌ **Comparing slices with ==**
   ```go
   if slice1 == slice2 {  // Error! Can't compare
   ```
   ✅ Use a loop or `reflect.DeepEqual()`

5. ❌ **Not checking length before access**
   ```go
   if slice[0] == 1 {  // Panic if empty!
   ```
   ✅ `if len(slice) > 0 && slice[0] == 1 {`

## Try It Yourself! 🎯

1. Create a slice of your favorite foods
2. Add and remove items
3. Write a function to find the minimum value
4. Implement a function to check if slice is sorted
5. Create a function to merge two slices
6. Build a simple to-do list using slices

## Key Takeaways

- 📏 **Arrays**: Fixed size, rarely used
- 🔄 **Slices**: Dynamic, most common collection
- ➕ **Append**: Always assign result back
- 🔗 **References**: Slices share underlying arrays
- 📋 **Copy**: Use `copy()` for independent slices
- 🎯 **Range**: Best way to iterate
- ⚠️ **Bounds**: Always check length before accessing

## Best Practices

1. ✅ Prefer slices over arrays
2. ✅ Pre-allocate with `make()` if size is known
3. ✅ Use `append()` to grow slices
4. ✅ Check length before accessing elements
5. ✅ Use `copy()` when you need independence
6. ✅ Use range for iteration

## Next Steps

Continue to [example6-maps](../example6-maps/) to learn about key-value storage!

---

**Slices are fundamental in Go!** Practice these operations until they become second nature.
