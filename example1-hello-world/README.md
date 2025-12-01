# Example 1: Hello World 👋

## Overview

This is your first Go program! It demonstrates the basic structure of a Go program and how to print output to the console.

## What You'll Learn

- ✅ Basic Go program structure
- ✅ Package declaration
- ✅ Import statements
- ✅ The main function
- ✅ Printing to console

## Code Explanation

### 1. Package Declaration

```go
package main
```

- **Every Go file** must start with a package declaration
- The `main` package is special - it tells Go this is an executable program (not a library)
- Only the `main` package can have a `main()` function that runs when you execute the program

### 2. Import Statement

```go
import "fmt"
```

- The `import` keyword brings in code from other packages
- `"fmt"` stands for "format" - it's a standard library package for formatted input/output
- Standard library packages are built into Go and always available

### 3. The Main Function

```go
func main() {
    // Your code here
}
```

- `func` is the keyword to declare a function
- `main()` is the entry point - execution starts here
- The curly braces `{}` contain the function body
- Every executable Go program must have exactly one `main()` function in the `main` package

### 4. Printing Output

#### Println - Print with newline

```go
fmt.Println("Hello, World!")
```

- Prints text to the console
- Automatically adds a newline at the end
- Can print multiple values: `fmt.Println("Hello", "World")` → `Hello World`

#### Print - Print without newline

```go
fmt.Print("Hello")
fmt.Print(" World\n")
```

- Prints without automatic newline
- Use `\n` to manually add a newline

#### Printf - Formatted print

```go
name := "Gopher"
fmt.Printf("Hello, %s!\n", name)
```

- Allows formatted output with placeholders
- `%s` = string placeholder
- `%d` = integer placeholder
- `%f` = float placeholder

## How to Run

### Option 1: Run directly (no executable created)

```bash
go run main.go
```

### Option 2: Build and run (creates executable)

```bash
# Build the executable
go build main.go

# Run it
./main
```

### Option 3: Build with custom name

```bash
go build -o hello main.go
./hello
```

## Expected Output

```
Hello, World!
Welcome to Go Programming!
This is on the same line
Hello, Gopher!
Gopher is 5 years old.

========================================
🎉 Congratulations! You ran your first Go program!
```

## Common Mistakes to Avoid

1. ❌ **Forgetting package declaration**
   ```go
   // This will NOT work
   import "fmt"
   func main() { }
   ```

2. ❌ **Wrong package name for executable**
   ```go
   package myapp  // Should be "package main"
   ```

3. ❌ **Forgetting to import fmt**
   ```go
   package main
   func main() {
       fmt.Println("Hello")  // Error: undefined: fmt
   }
   ```

4. ❌ **Unused imports** (Go is strict about this!)
   ```go
   import "fmt"
   import "strings"  // Error if you don't use strings
   ```

## Try It Yourself! 🎯

Modify the program to:

1. Print your own name and age
2. Add more formatted output with different placeholders
3. Print a simple ASCII art (like a smiley face)
4. Calculate and print 2 + 2

## Key Takeaways

- 📦 Every Go program starts with `package main`
- 📥 Use `import` to bring in external packages
- 🚀 The `main()` function is where execution begins
- 🖨️ Use `fmt.Println()`, `fmt.Print()`, or `fmt.Printf()` to print output
- 🔧 Run with `go run` or build with `go build`

## Next Steps

Move on to [example2-variables-types](../example2-variables-types/) to learn about variables and data types!

---

**Questions?** Review this example and try modifying the code. Experimentation is the best way to learn!
