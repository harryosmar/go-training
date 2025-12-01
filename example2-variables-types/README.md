# Example 2: Variables and Data Types 📊

## Overview

Learn how to declare variables, understand Go's basic data types, work with constants, and perform type conversions.

## What You'll Learn

- ✅ Three ways to declare variables
- ✅ Basic data types (int, float, bool, string)
- ✅ Constants
- ✅ Zero values (default values)
- ✅ Type conversion

## Code Explanation

### 1. Variable Declaration

Go provides three ways to declare variables:

#### Method 1: var with explicit type

```go
var name string = "John Doe"
var age int = 25
```

- Use `var` keyword
- Specify the type explicitly
- Can be used inside or outside functions

#### Method 2: var with type inference

```go
var city = "New York"      // Go infers: string
var temperature = 72.5     // Go infers: float64
```

- Go automatically determines the type
- Cleaner syntax
- Still uses `var` keyword

#### Method 3: Short declaration `:=` (Most Common)

```go
country := "USA"
population := 331000000
```

- **Only works inside functions**
- Most concise and commonly used
- Type is automatically inferred
- Cannot be used for package-level variables

#### Multiple Variables

```go
// Same type
var x, y, z int = 1, 2, 3

// Different types
firstName, lastName, yearBorn := "Jane", "Smith", 1995
```

### 2. Basic Data Types

#### Integer Types

| Type | Size | Range |
|------|------|-------|
| `int8` | 8 bits | -128 to 127 |
| `int16` | 16 bits | -32,768 to 32,767 |
| `int32` | 32 bits | -2 billion to 2 billion |
| `int64` | 64 bits | Very large range |
| `int` | Platform dependent | 32 or 64 bits |

```go
var age int = 25
var smallNumber int8 = 127
var bigNumber int64 = 9223372036854775807
```

#### Unsigned Integers (Only Positive)

| Type | Size | Range |
|------|------|-------|
| `uint8` | 8 bits | 0 to 255 |
| `uint16` | 16 bits | 0 to 65,535 |
| `uint32` | 32 bits | 0 to 4 billion |
| `uint64` | 64 bits | Very large |
| `uint` | Platform dependent | 32 or 64 bits |
| `byte` | Alias for uint8 | 0 to 255 |

```go
var positiveNumber uint = 100
var byteValue byte = 255
```

#### Float Types

```go
var price float32 = 19.99           // 32-bit floating point
var preciseValue float64 = 3.14159  // 64-bit (more precise)
```

- `float32`: ~6-7 decimal digits precision
- `float64`: ~15-16 decimal digits precision (default for decimals)

#### Boolean Type

```go
var isActive bool = true
var isComplete bool = false
```

- Only two values: `true` or `false`
- Used for conditions and logic

#### String Type

```go
var greeting string = "Hello, Go!"

// Multi-line string using backticks
var multiLine string = `This is a
multi-line string
using backticks`
```

- Double quotes `"..."` for regular strings
- Backticks `` `...` `` for raw/multi-line strings
- Strings are immutable (cannot be changed)

### 3. Constants

```go
const pi = 3.14159
const appName = "Go Training"
const maxUsers = 1000
```

- Declared with `const` keyword
- **Cannot be changed** after declaration
- Must be assigned at compile time
- More efficient than variables

#### Multiple Constants

```go
const (
    StatusActive   = "active"
    StatusInactive = "inactive"
    StatusPending  = "pending"
)
```

### 4. Zero Values (Default Values)

When you declare a variable without initializing it, Go assigns a "zero value":

| Type | Zero Value |
|------|------------|
| `int`, `int8`, `int16`, etc. | `0` |
| `float32`, `float64` | `0.0` |
| `bool` | `false` |
| `string` | `""` (empty string) |
| Pointers, slices, maps | `nil` |

```go
var defaultInt int           // 0
var defaultFloat float64     // 0.0
var defaultBool bool         // false
var defaultString string     // ""
```

**Important:** There's no "undefined" or "null" for basic types in Go!

### 5. Type Conversion

Go requires **explicit type conversion** (no automatic conversion):

```go
var intValue int = 42
var floatValue float64 = float64(intValue)  // Convert int to float64
var backToInt int = int(floatValue)         // Convert float64 to int
```

**Warning:** Converting from float to int truncates the decimal part:

```go
var x float64 = 3.99
var y int = int(x)  // y = 3 (not 4!)
```

## How to Run

```bash
cd example2-variables-types
go run main.go
```

## Expected Output

```
=== Variables and Data Types in Go ===

Method 1 - Name: John Doe, Age: 25
Method 2 - City: New York, Temperature: 72.5°F
Method 3 - Country: USA, Population: 331000000
...
✅ You've learned about variables and data types!
```

## Common Mistakes to Avoid

1. ❌ **Using := outside functions**
   ```go
   package main
   name := "John"  // Error! Use var at package level
   ```

2. ❌ **Unused variables** (Go doesn't allow this)
   ```go
   func main() {
       name := "John"  // Error: name declared but not used
   }
   ```

3. ❌ **Trying to change constants**
   ```go
   const pi = 3.14
   pi = 3.14159  // Error! Cannot assign to constant
   ```

4. ❌ **Implicit type conversion**
   ```go
   var x int = 10
   var y float64 = x  // Error! Must use float64(x)
   ```

5. ❌ **Redeclaring with :=**
   ```go
   name := "John"
   name := "Jane"  // Error! Use = for reassignment
   ```

## Try It Yourself! 🎯

1. Create variables for a product: name, price, quantity, inStock
2. Declare constants for tax rate and shipping cost
3. Calculate the total price with tax
4. Print a formatted receipt
5. Experiment with different data types

## Key Takeaways

- 📝 Three ways to declare: `var name type = value`, `var name = value`, `name := value`
- 🔢 Basic types: `int`, `float64`, `bool`, `string`
- 🔒 Constants use `const` and cannot be changed
- 0️⃣ Uninitialized variables get zero values
- 🔄 Type conversion must be explicit: `float64(intValue)`
- ⚠️ Go is strict: no unused variables, no implicit conversions

## Next Steps

Continue to [example3-control-flow](../example3-control-flow/) to learn about if statements, loops, and switches!

---

**Practice makes perfect!** Try creating different variables and see how they behave.
