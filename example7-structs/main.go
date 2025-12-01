package main

import (
	"fmt"
	"time"
)

// ===== STRUCT DEFINITIONS =====

// Simple struct
type Person struct {
	Name string
	Age  int
}

// Struct with various field types
type User struct {
	ID        int
	Username  string
	Email     string
	Active    bool
	CreatedAt time.Time
}

// Struct with embedded fields (composition)
type Address struct {
	Street  string
	City    string
	Country string
	ZipCode string
}

type Employee struct {
	Person  // Embedded struct (anonymous field)
	Address // Another embedded struct
	ID      int
	Salary  float64
	Title   string
}

// Struct with tags (used for JSON, database, etc.)
type Product struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}

func main() {
	fmt.Println("=== Structs in Go ===")

	// ===== 1. CREATING STRUCTS =====
	fmt.Println("\n--- Creating Structs ---")

	// Method 1: Using field names
	person1 := Person{
		Name: "Alice",
		Age:  25,
	}
	fmt.Printf("Person 1: %+v\n", person1)

	// Method 2: Positional (not recommended)
	person2 := Person{"Bob", 30}
	fmt.Printf("Person 2: %+v\n", person2)

	// Method 3: Zero value
	var person3 Person
	fmt.Printf("Person 3 (zero value): %+v\n", person3)

	// Method 4: Using new (returns pointer)
	person4 := new(Person)
	person4.Name = "Charlie"
	person4.Age = 35
	fmt.Printf("Person 4 (pointer): %+v\n", person4)

	// ===== 2. ACCESSING FIELDS =====
	fmt.Println("\n--- Accessing Fields ---")

	user := User{
		ID:        1,
		Username:  "johndoe",
		Email:     "john@example.com",
		Active:    true,
		CreatedAt: time.Now(),
	}

	// Access fields
	fmt.Printf("Username: %s\n", user.Username)
	fmt.Printf("Email: %s\n", user.Email)
	fmt.Printf("Active: %t\n", user.Active)

	// Modify fields
	user.Active = false
	user.Email = "newemail@example.com"
	fmt.Printf("Updated user: %+v\n", user)

	// ===== 3. STRUCT POINTERS =====
	fmt.Println("\n--- Struct Pointers ---")

	// Create pointer to struct
	ptr := &Person{Name: "David", Age: 40}
	fmt.Printf("Pointer: %+v\n", ptr)

	// Access fields through pointer (Go automatically dereferences)
	fmt.Printf("Name: %s\n", ptr.Name) // Same as (*ptr).Name
	ptr.Age = 41
	fmt.Printf("Updated age: %d\n", ptr.Age)

	// ===== 4. EMBEDDED STRUCTS =====
	fmt.Println("\n--- Embedded Structs ---")

	employee := Employee{
		Person: Person{
			Name: "Emma",
			Age:  28,
		},
		Address: Address{
			Street:  "123 Main St",
			City:    "New York",
			Country: "USA",
			ZipCode: "10001",
		},
		ID:     1001,
		Salary: 75000.00,
		Title:  "Software Engineer",
	}

	// Access embedded fields directly
	fmt.Printf("Employee name: %s\n", employee.Name) // From Person
	fmt.Printf("Employee city: %s\n", employee.City) // From Address
	fmt.Printf("Employee title: %s\n", employee.Title)

	// Or access through embedded struct
	fmt.Printf("Full person: %+v\n", employee.Person)
	fmt.Printf("Full address: %+v\n", employee.Address)

	// ===== 5. STRUCT METHODS =====
	fmt.Println("\n--- Struct Methods ---")

	p := Person{Name: "Frank", Age: 45}

	// Call methods
	p.Greet()
	p.HaveBirthday()
	fmt.Printf("After birthday: %+v\n", p)

	// Pointer receiver method
	p.SetName("Franklin")
	fmt.Printf("After name change: %+v\n", p)

	// ===== 6. COMPARING STRUCTS =====
	fmt.Println("\n--- Comparing Structs ---")

	p1 := Person{Name: "Alice", Age: 25}
	p2 := Person{Name: "Alice", Age: 25}
	p3 := Person{Name: "Bob", Age: 30}

	fmt.Printf("p1 == p2: %t\n", p1 == p2) // true
	fmt.Printf("p1 == p3: %t\n", p1 == p3) // false

	// ===== 7. ANONYMOUS STRUCTS =====
	fmt.Println("\n--- Anonymous Structs ---")

	// Useful for one-time use
	config := struct {
		Host string
		Port int
	}{
		Host: "localhost",
		Port: 8080,
	}
	fmt.Printf("Config: %+v\n", config)

	// ===== 8. SLICES OF STRUCTS =====
	fmt.Println("\n--- Slices of Structs ---")

	people := []Person{
		{Name: "Alice", Age: 25},
		{Name: "Bob", Age: 30},
		{Name: "Carol", Age: 28},
	}

	fmt.Println("People:")
	for i, person := range people {
		fmt.Printf("  %d: %s (%d years old)\n", i+1, person.Name, person.Age)
	}

	// ===== 9. MAPS OF STRUCTS =====
	fmt.Println("\n--- Maps of Structs ---")

	users := map[int]User{
		1: {ID: 1, Username: "alice", Email: "alice@example.com", Active: true},
		2: {ID: 2, Username: "bob", Email: "bob@example.com", Active: true},
		3: {ID: 3, Username: "carol", Email: "carol@example.com", Active: false},
	}

	fmt.Println("Users:")
	for id, user := range users {
		fmt.Printf("  ID %d: %s (%s) - Active: %t\n", id, user.Username, user.Email, user.Active)
	}

	// ===== 10. PRACTICAL EXAMPLES =====
	fmt.Println("\n--- Practical Examples ---")

	// Example 1: Rectangle with methods
	rect := Rectangle{Width: 10, Height: 5}
	fmt.Printf("Rectangle: %+v\n", rect)
	fmt.Printf("Area: %.2f\n", rect.Area())
	fmt.Printf("Perimeter: %.2f\n", rect.Perimeter())

	// Example 2: Bank account
	account := BankAccount{
		AccountNumber: "123456",
		Owner:         "John Doe",
		Balance:       1000.00,
	}
	account.Deposit(500)
	account.Withdraw(200)
	account.Withdraw(2000) // Should fail
	fmt.Printf("Final balance: $%.2f\n", account.Balance)

	// Example 3: Book library
	library := []Book{
		{Title: "Go Programming", Author: "John Doe", Year: 2020, Available: true},
		{Title: "Web Development", Author: "Jane Smith", Year: 2021, Available: false},
		{Title: "Data Structures", Author: "Bob Johnson", Year: 2019, Available: true},
	}

	fmt.Println("\nAvailable books:")
	for _, book := range library {
		if book.Available {
			book.Display()
		}
	}

	fmt.Println("\n✅ You've mastered structs in Go!")
}

// ===== METHOD DEFINITIONS =====

// Method with value receiver (doesn't modify original)
func (p Person) Greet() {
	fmt.Printf("Hello, my name is %s and I'm %d years old.\n", p.Name, p.Age)
}

// Method with value receiver
func (p Person) HaveBirthday() {
	p.Age++ // This won't modify the original!
	fmt.Println("Happy birthday! (but age won't change)")
}

// Method with pointer receiver (can modify original)
func (p *Person) SetName(newName string) {
	p.Name = newName
}

// Rectangle struct and methods
type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// Bank account struct and methods
type BankAccount struct {
	AccountNumber string
	Owner         string
	Balance       float64
}

func (b *BankAccount) Deposit(amount float64) {
	if amount > 0 {
		b.Balance += amount
		fmt.Printf("Deposited $%.2f. New balance: $%.2f\n", amount, b.Balance)
	}
}

func (b *BankAccount) Withdraw(amount float64) {
	if amount > 0 && amount <= b.Balance {
		b.Balance -= amount
		fmt.Printf("Withdrew $%.2f. New balance: $%.2f\n", amount, b.Balance)
	} else {
		fmt.Printf("Cannot withdraw $%.2f. Insufficient funds.\n", amount)
	}
}

// Book struct and methods
type Book struct {
	Title     string
	Author    string
	Year      int
	Available bool
}

func (b Book) Display() {
	fmt.Printf("  '%s' by %s (%d)\n", b.Title, b.Author, b.Year)
}
