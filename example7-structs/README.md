# Example 7: Structs 🏗️

## Overview

Learn about structs - Go's way of creating custom data types by grouping related data together.

## What You'll Learn

- ✅ Struct definition and creation
- ✅ Accessing and modifying fields
- ✅ Struct pointers
- ✅ Embedded structs (composition)
- ✅ Struct methods
- ✅ Practical struct patterns

## Code Explanation

### 1. Defining Structs

A struct is a collection of fields:

```go
type Person struct {
    Name string
    Age  int
}
```

**Naming convention:** Use PascalCase for exported structs (visible outside package).

### 2. Creating Struct Instances

#### Method 1: Named Fields (Recommended)

```go
person := Person{
    Name: "Alice",
    Age:  25,
}
```

- Most readable
- Order doesn't matter
- Can omit fields (get zero values)

#### Method 2: Positional

```go
person := Person{"Bob", 30}
```

- Must match field order
- Must provide all fields
- Less readable, not recommended

#### Method 3: Zero Value

```go
var person Person
// person.Name = ""
// person.Age = 0
```

#### Method 4: Using new

```go
person := new(Person)  // Returns *Person
person.Name = "Charlie"
```

### 3. Accessing Fields

```go
// Read
name := person.Name
age := person.Age

// Write
person.Name = "Alice Smith"
person.Age = 26
```

### 4. Struct Pointers

```go
// Create pointer
ptr := &Person{Name: "David", Age: 40}

// Access fields (Go auto-dereferences)
name := ptr.Name        // Same as (*ptr).Name
ptr.Age = 41            // Same as (*ptr).Age = 41
```

**Why use pointers?**
- Avoid copying large structs
- Allow methods to modify the struct
- More efficient

### 5. Embedded Structs (Composition)

Go doesn't have inheritance, but has composition:

```go
type Address struct {
    Street string
    City   string
}

type Employee struct {
    Person   // Embedded (anonymous field)
    Address  // Another embedded field
    ID     int
    Salary float64
}

emp := Employee{
    Person: Person{Name: "Emma", Age: 28},
    Address: Address{City: "NYC"},
    ID: 1001,
}

// Access embedded fields directly
fmt.Println(emp.Name)  // From Person
fmt.Println(emp.City)  // From Address

// Or through embedded struct
fmt.Println(emp.Person.Name)
```

**Benefits:**
- Code reuse
- Clear relationships
- Promotes composition over inheritance

### 6. Struct Methods

Methods are functions with a receiver:

```go
// Value receiver (doesn't modify original)
func (p Person) Greet() {
    fmt.Printf("Hello, I'm %s\n", p.Name)
}

// Pointer receiver (can modify original)
func (p *Person) SetName(name string) {
    p.Name = name
}

// Usage
person := Person{Name: "Alice", Age: 25}
person.Greet()
person.SetName("Alice Smith")
```

#### Value vs Pointer Receiver

**Value Receiver:**
- Gets a copy
- Cannot modify original
- Use for small structs or read-only operations

**Pointer Receiver:**
- Gets reference
- Can modify original
- Use for large structs or when modification needed

**Rule of thumb:** If any method needs a pointer receiver, use pointer receivers for all methods.

### 7. Comparing Structs

```go
p1 := Person{Name: "Alice", Age: 25}
p2 := Person{Name: "Alice", Age: 25}

if p1 == p2 {
    fmt.Println("Equal")
}
```

**Note:** Only works if all fields are comparable (no slices, maps, or functions).

### 8. Anonymous Structs

For one-time use:

```go
config := struct {
    Host string
    Port int
}{
    Host: "localhost",
    Port: 8080,
}
```

**Use cases:**
- Temporary data structures
- Test data
- JSON unmarshaling

### 9. Collections of Structs

#### Slice of Structs

```go
people := []Person{
    {Name: "Alice", Age: 25},
    {Name: "Bob", Age: 30},
}

for _, person := range people {
    fmt.Println(person.Name)
}
```

#### Map of Structs

```go
users := map[int]User{
    1: {ID: 1, Name: "Alice"},
    2: {ID: 2, Name: "Bob"},
}
```

### 10. Struct Tags

Used for metadata (JSON, validation, database):

```go
type Product struct {
    ID    int     `json:"id"`
    Name  string  `json:"name"`
    Price float64 `json:"price,omitempty"`
}
```

## How to Run

```bash
cd example7-structs
go run main.go
```

## Expected Output

```
=== Structs in Go ===

--- Creating Structs ---
Person 1: {Name:Alice Age:25}
Person 2: {Name:Bob Age:30}
...
✅ You've mastered structs in Go!
```

## Common Patterns

### 1. Constructor Function

```go
func NewPerson(name string, age int) *Person {
    return &Person{
        Name: name,
        Age:  age,
    }
}

person := NewPerson("Alice", 25)
```

### 2. Validation

```go
func NewUser(email string) (*User, error) {
    if !isValidEmail(email) {
        return nil, errors.New("invalid email")
    }
    return &User{Email: email}, nil
}
```

### 3. Builder Pattern

```go
type UserBuilder struct {
    user User
}

func (b *UserBuilder) SetName(name string) *UserBuilder {
    b.user.Name = name
    return b
}

func (b *UserBuilder) Build() User {
    return b.user
}

// Usage
user := (&UserBuilder{}).
    SetName("Alice").
    SetAge(25).
    Build()
```

### 4. Method Chaining

```go
func (b *BankAccount) Deposit(amount float64) *BankAccount {
    b.Balance += amount
    return b
}

account.Deposit(100).Deposit(50).Withdraw(30)
```

## Common Mistakes to Avoid

1. ❌ **Forgetting pointer receiver when modifying**
   ```go
   func (p Person) SetAge(age int) {
       p.Age = age  // Won't modify original!
   }
   ```
   ✅ Use `func (p *Person) SetAge(age int)`

2. ❌ **Comparing structs with uncomparable fields**
   ```go
   type User struct {
       Name string
       Tags []string  // Slice is not comparable
   }
   if user1 == user2 {  // Error!
   ```

3. ❌ **Not initializing embedded structs**
   ```go
   emp := Employee{
       ID: 1,
       // Person not initialized - will be zero value
   }
   ```

4. ❌ **Modifying struct in range loop**
   ```go
   for _, person := range people {
       person.Age++  // Modifies copy, not original!
   }
   ```
   ✅ Use index: `people[i].Age++`

5. ❌ **Exporting fields unnecessarily**
   ```go
   type User struct {
       Password string  // Should be lowercase!
   }
   ```

## Try It Yourself! 🎯

1. Create a `Car` struct with make, model, year
2. Add methods to start, stop, and display info
3. Create a `Student` struct with grades slice
4. Add method to calculate average grade
5. Build a simple contact management system
6. Implement a shopping cart with items

## Key Takeaways

- 📦 **Definition**: `type Name struct { fields }`
- 🏗️ **Creation**: Use named fields for clarity
- 🔗 **Pointers**: Use `&` to get pointer, `*` in type
- 🎯 **Methods**: Functions with receivers
- 👉 **Receivers**: Value for read-only, pointer for modify
- 🧩 **Composition**: Embed structs instead of inheritance
- 🏷️ **Tags**: Metadata for JSON, validation, etc.
- ⚖️ **Comparison**: Works if all fields comparable

## Best Practices

1. ✅ Use named fields when creating structs
2. ✅ Use pointer receivers for methods that modify
3. ✅ Create constructor functions for complex initialization
4. ✅ Keep structs focused and cohesive
5. ✅ Use composition over inheritance
6. ✅ Export only what's necessary
7. ✅ Document exported types and methods

## When to Use Structs

- ✅ Grouping related data
- ✅ Creating domain models
- ✅ Implementing data structures
- ✅ Building APIs and services
- ✅ Configuration objects
- ✅ Database models

## Next Steps

Continue to [example8-pointers](../example8-pointers/) to dive deeper into pointers and memory!

---

**Structs are fundamental to Go!** They're the building blocks of most Go programs.
