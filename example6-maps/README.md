# Example 6: Maps 🗺️

## Overview

Learn about maps - Go's built-in hash table / dictionary type for storing key-value pairs.

## What You'll Learn

- ✅ Map declaration and initialization
- ✅ Adding, updating, and deleting entries
- ✅ Checking if keys exist
- ✅ Iterating over maps
- ✅ Common map patterns
- ✅ Practical use cases

## Code Explanation

### 1. Map Declaration

Maps store key-value pairs. Syntax: `map[KeyType]ValueType`

#### Using make

```go
ages := make(map[string]int)
```

#### Map Literal

```go
scores := map[string]int{
    "Alice": 95,
    "Bob":   87,
    "Carol": 92,
}
```

#### Empty Map

```go
var m map[string]int  // nil map - cannot add to it!
m = make(map[string]int)  // Now you can use it
```

**Important:** A nil map can be read from but not written to!

### 2. Basic Operations

#### Add/Update

```go
ages["Alice"] = 25     // Add
ages["Alice"] = 26     // Update (same syntax)
```

#### Access

```go
age := ages["Alice"]   // Get value
age := ages["David"]   // Returns zero value if not found (0 for int)
```

#### Check Existence (Important!)

```go
age, exists := ages["Alice"]
if exists {
    fmt.Println("Found:", age)
} else {
    fmt.Println("Not found")
}

// Short form
if age, exists := ages["Alice"]; exists {
    fmt.Println(age)
}
```

**Why check?** Zero value could be actual value or missing key!

#### Delete

```go
delete(ages, "Bob")
```

- Safe to delete non-existent keys (no error)
- Reduces map size

#### Length

```go
len(ages)  // Number of key-value pairs
```

### 3. Iterating Over Maps

#### Both Key and Value

```go
for name, score := range scores {
    fmt.Printf("%s: %d\n", name, score)
}
```

#### Only Keys

```go
for name := range scores {
    fmt.Println(name)
}
```

#### Only Values

```go
for _, score := range scores {
    fmt.Println(score)
}
```

**Important:** Map iteration order is **random**! Don't rely on it.

### 4. Maps with Complex Types

#### Map of Slices

```go
studentGrades := map[string][]int{
    "Alice": {90, 85, 92},
    "Bob":   {78, 82, 88},
}
```

#### Map of Maps

```go
cities := map[string]map[string]interface{}{
    "New York": {
        "population": 8336000,
        "country":    "USA",
    },
}
```

#### Map of Structs (Preview)

```go
users := map[int]User{
    1: {Name: "Alice", Age: 25},
    2: {Name: "Bob", Age: 30},
}
```

### 5. Common Patterns

#### Counting Occurrences

```go
words := []string{"apple", "banana", "apple"}
count := make(map[string]int)
for _, word := range words {
    count[word]++  // Increment (zero value is 0)
}
// Result: map[apple:2 banana:1]
```

#### Grouping

```go
items := []string{"apple", "banana", "avocado"}
grouped := make(map[rune][]string)
for _, item := range items {
    firstLetter := rune(item[0])
    grouped[firstLetter] = append(grouped[firstLetter], item)
}
```

#### Set Implementation

```go
set := make(map[int]bool)
set[1] = true
set[2] = true

// Check membership
if set[1] {
    fmt.Println("1 is in set")
}

// Or use empty struct (more memory efficient)
set2 := make(map[int]struct{})
set2[1] = struct{}{}
```

#### Caching/Memoization

```go
cache := make(map[int]int)

func fibonacci(n int) int {
    if val, found := cache[n]; found {
        return val
    }
    // Calculate and cache
    result := // ... calculation
    cache[n] = result
    return result
}
```

### 6. Sorted Iteration

Maps are unordered. To iterate in order:

```go
// 1. Extract keys
var keys []string
for key := range myMap {
    keys = append(keys, key)
}

// 2. Sort keys
sort.Strings(keys)

// 3. Iterate using sorted keys
for _, key := range keys {
    fmt.Println(key, myMap[key])
}
```

## How to Run

```bash
cd example6-maps
go run main.go
```

## Expected Output

```
=== Maps in Go ===

--- Map Declaration ---
Empty map: map[]
Scores: map[Alice:95 Bob:87 Carol:92]
...
✅ You've mastered maps in Go!
```

## Common Use Cases

### 1. Configuration

```go
config := map[string]string{
    "host": "localhost",
    "port": "8080",
    "env":  "development",
}
```

### 2. Counting

```go
// Count word frequency
wordCount := make(map[string]int)
for _, word := range words {
    wordCount[word]++
}
```

### 3. Lookup Tables

```go
statusCodes := map[int]string{
    200: "OK",
    404: "Not Found",
    500: "Internal Server Error",
}
```

### 4. Caching

```go
cache := make(map[string]interface{})
if val, found := cache[key]; found {
    return val
}
// Calculate and cache
```

### 5. Deduplication

```go
seen := make(map[string]bool)
var unique []string
for _, item := range items {
    if !seen[item] {
        seen[item] = true
        unique = append(unique, item)
    }
}
```

## Common Mistakes to Avoid

1. ❌ **Not checking if key exists**
   ```go
   age := ages["Unknown"]  // Returns 0, not error!
   ```
   ✅ `age, exists := ages["Unknown"]`

2. ❌ **Writing to nil map**
   ```go
   var m map[string]int
   m["key"] = 1  // Panic!
   ```
   ✅ `m = make(map[string]int)`

3. ❌ **Comparing maps with ==**
   ```go
   if map1 == map2 {  // Error! Can't compare
   ```
   ✅ Use a loop or `reflect.DeepEqual()`

4. ❌ **Relying on iteration order**
   ```go
   // Order is random and changes!
   ```
   ✅ Sort keys if order matters

5. ❌ **Concurrent access without locking**
   ```go
   // Unsafe if multiple goroutines access
   ```
   ✅ Use `sync.Mutex` or `sync.Map`

## Try It Yourself! 🎯

1. Create a phone book with names and numbers
2. Count letter frequency in a sentence
3. Build a simple inventory system
4. Implement a word translator (English to Spanish)
5. Create a student grade tracker
6. Build a simple cache for expensive calculations

## Key Takeaways

- 🗺️ **Syntax**: `map[KeyType]ValueType`
- ➕ **Add/Update**: `map[key] = value`
- 🔍 **Check**: `value, exists := map[key]`
- 🗑️ **Delete**: `delete(map, key)`
- 🔄 **Iterate**: Use `range` (order is random!)
- 0️⃣ **Zero value**: Returns zero value for missing keys
- 🚫 **Nil map**: Can read but not write
- 📊 **Common uses**: Counting, grouping, caching, sets

## Best Practices

1. ✅ Always check if key exists when it matters
2. ✅ Initialize with `make()` before writing
3. ✅ Use `delete()` to remove entries
4. ✅ Don't rely on iteration order
5. ✅ Consider `sync.Map` for concurrent access
6. ✅ Use maps for O(1) lookups

## Performance Notes

- **Lookup**: O(1) average case
- **Insert**: O(1) average case
- **Delete**: O(1) average case
- **Memory**: More than slices but very efficient
- **Growth**: Automatically resizes

## Next Steps

Continue to [example7-structs](../example7-structs/) to learn about custom data types!

---

**Maps are essential in Go!** They're used everywhere for fast lookups and data organization.
