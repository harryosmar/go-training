# Example 3: Control Flow 🔀

## Overview

Learn how to control the flow of your program using if statements, switch statements, and loops.

## What You'll Learn

- ✅ If/else statements
- ✅ Switch statements
- ✅ For loops (the only loop in Go!)
- ✅ Break and continue
- ✅ Range loops

## Code Explanation

### 1. If Statements

#### Simple If

```go
if age >= 18 {
    fmt.Println("You are an adult")
}
```

- Condition must be a boolean expression
- No parentheses `()` required around condition
- Curly braces `{}` are required

#### If-Else

```go
if age >= 21 {
    fmt.Println("Can drink")
} else {
    fmt.Println("Cannot drink")
}
```

#### If-Else If-Else

```go
if score >= 90 {
    fmt.Println("Grade: A")
} else if score >= 80 {
    fmt.Println("Grade: B")
} else {
    fmt.Println("Grade: F")
}
```

#### If with Short Statement

```go
if temperature := 75; temperature > 80 {
    fmt.Println("Hot!")
} else {
    fmt.Println("Nice!")
}
// temperature is not accessible here
```

- Variable declared before `;` is scoped to the if block
- Useful for limiting variable scope

### 2. Switch Statements

Go's switch is more powerful than in many languages!

#### Basic Switch

```go
switch day {
case "Monday":
    fmt.Println("Start of week")
case "Friday":
    fmt.Println("TGIF!")
case "Saturday", "Sunday":  // Multiple values
    fmt.Println("Weekend!")
default:
    fmt.Println("Midweek")
}
```

**Key differences from other languages:**
- **No break needed** - cases don't fall through by default
- Can have multiple values in one case
- Cases can be expressions, not just constants

#### Switch without Expression

```go
hour := 14
switch {
case hour < 12:
    fmt.Println("Morning")
case hour < 18:
    fmt.Println("Afternoon")
default:
    fmt.Println("Evening")
}
```

- Acts like if-else if-else chain
- Very readable for complex conditions

#### Switch with Short Statement

```go
switch time := getTime(); time {
case "morning":
    fmt.Println("Breakfast")
case "evening":
    fmt.Println("Dinner")
}
```

#### Type Switch

```go
var value interface{} = 42
switch v := value.(type) {
case int:
    fmt.Printf("Integer: %d\n", v)
case string:
    fmt.Printf("String: %s\n", v)
default:
    fmt.Printf("Unknown: %T\n", v)
}
```

- Used to determine the type of an interface value
- More advanced - you'll learn about interfaces later

### 3. For Loops

**Go only has one loop keyword: `for`**

But it can be used in multiple ways!

#### Traditional For Loop

```go
for i := 1; i <= 5; i++ {
    fmt.Println(i)
}
```

- `i := 1` - initialization
- `i <= 5` - condition
- `i++` - post statement

#### While-Style Loop

```go
count := 5
for count > 0 {
    fmt.Println(count)
    count--
}
```

- Only has a condition
- Like `while` in other languages

#### Infinite Loop

```go
for {
    // Runs forever until break
    if someCondition {
        break
    }
}
```

- No condition means loop forever
- Use `break` to exit

#### Range Loop

```go
numbers := []int{10, 20, 30}
for index, value := range numbers {
    fmt.Printf("Index %d: %d\n", index, value)
}
```

- Iterates over arrays, slices, maps, strings
- Returns index and value
- Use `_` to ignore index: `for _, value := range numbers`

### 4. Break and Continue

#### Break

```go
for i := 1; i <= 10; i++ {
    if i == 5 {
        break  // Exit loop completely
    }
    fmt.Println(i)
}
// Output: 1 2 3 4
```

#### Continue

```go
for i := 1; i <= 5; i++ {
    if i == 3 {
        continue  // Skip to next iteration
    }
    fmt.Println(i)
}
// Output: 1 2 4 5
```

## How to Run

```bash
cd example3-control-flow
go run main.go
```

## Expected Output

```
=== Control Flow in Go ===

--- If Statements ---
You are an adult
You cannot drink alcohol in the US yet
Grade: B
Nice weather! Temperature: 75°F

--- Switch Statements ---
Start of the work week
Good afternoon!
...
```

## Common Patterns

### Check Even/Odd

```go
if num%2 == 0 {
    fmt.Println("Even")
} else {
    fmt.Println("Odd")
}
```

### Sum of Numbers

```go
sum := 0
for i := 1; i <= 10; i++ {
    sum += i
}
```

### Factorial

```go
factorial := 1
for i := 1; i <= n; i++ {
    factorial *= i
}
```

### FizzBuzz

```go
for i := 1; i <= 15; i++ {
    if i%15 == 0 {
        fmt.Print("FizzBuzz ")
    } else if i%3 == 0 {
        fmt.Print("Fizz ")
    } else if i%5 == 0 {
        fmt.Print("Buzz ")
    } else {
        fmt.Print(i, " ")
    }
}
```

## Common Mistakes to Avoid

1. ❌ **Parentheses around condition**
   ```go
   if (age >= 18) {  // Works but not idiomatic
   ```
   ✅ Better: `if age >= 18 {`

2. ❌ **Missing braces**
   ```go
   if age >= 18
       fmt.Println("Adult")  // Error!
   ```

3. ❌ **Using while or do-while**
   ```go
   while count > 0 {  // Error! Go doesn't have while
   ```
   ✅ Use: `for count > 0 {`

4. ❌ **Forgetting break in switch**
   ```go
   // Not needed in Go! Cases don't fall through
   ```

5. ❌ **Unused loop variable**
   ```go
   for i := 0; i < 10; i++ {
       // Error if i is not used
   }
   ```
   ✅ Use underscore: `for _ = 0; _ < 10; _ {`
   Or better: `for i := 0; i < 10; i++ {` and use `i`

## Try It Yourself! 🎯

1. Write a program that prints all even numbers from 1 to 20
2. Create a grade calculator with if-else statements
3. Use a switch to convert numbers 1-7 to day names
4. Calculate the sum of all odd numbers from 1 to 100
5. Print a multiplication table (1-10)
6. Implement a number guessing game

## Key Takeaways

- 🔀 **If statements**: No parentheses needed, braces required
- 🔄 **Switch**: No break needed, cases don't fall through
- ♾️ **For**: The only loop, but very flexible
- 🛑 **Break**: Exit loop completely
- ⏭️ **Continue**: Skip to next iteration
- 📊 **Range**: Easy iteration over collections

## Next Steps

Continue to [example4-functions](../example4-functions/) to learn how to organize your code with functions!

---

**Practice tip:** Try solving small problems using different control flow structures to get comfortable with them.
