package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/harryosmar/go-training/example10-clean-architecture/dto"
	"github.com/harryosmar/go-training/example10-clean-architecture/handler"
	"github.com/harryosmar/go-training/example10-clean-architecture/repository"
	"github.com/harryosmar/go-training/example10-clean-architecture/usecase"
)

func main() {
	fmt.Println("=== Clean Architecture Example ===")
	fmt.Println("Starting server on http://localhost:8080")
	fmt.Println()

	// ===== DEPENDENCY INJECTION =====
	// Build dependencies from bottom to top: Repository -> UseCase -> Handler

	// 1. Initialize Repositories (Data Access Layer)
	userRepo := repository.NewInMemoryUserRepository()
	productRepo := repository.NewInMemoryProductRepository()

	// 2. Initialize Use Cases (Business Logic Layer)
	userUseCase := usecase.NewUserUseCase(userRepo)
	productUseCase := usecase.NewProductUseCase(productRepo)

	// 3. Initialize Handlers (Presentation Layer)
	userHandler := handler.NewUserHandler(userUseCase)
	productHandler := handler.NewProductHandler(productUseCase)

	// ===== SEED SAMPLE DATA =====
	seedData(userUseCase, productUseCase)

	// ===== SETUP ROUTES =====
	mux := http.NewServeMux()

	// Register routes
	userHandler.RegisterRoutes(mux)
	productHandler.RegisterRoutes(mux)

	// Health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"healthy","service":"clean-architecture-example"}`)
	})

	// Root endpoint with API documentation
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, getAPIDocumentation())
	})

	// ===== START SERVER =====
	fmt.Println("Available endpoints:")
	fmt.Println("  GET  /health")
	fmt.Println("  GET  /")
	fmt.Println()
	fmt.Println("User endpoints:")
	fmt.Println("  POST   /users")
	fmt.Println("  GET    /users")
	fmt.Println("  GET    /users/detail?id={id}")
	fmt.Println("  PUT    /users/detail?id={id}")
	fmt.Println("  DELETE /users/detail?id={id}")
	fmt.Println("  POST   /login")
	fmt.Println()
	fmt.Println("Product endpoints:")
	fmt.Println("  POST   /products")
	fmt.Println("  GET    /products")
	fmt.Println("  GET    /products/detail?id={id}")
	fmt.Println("  PUT    /products/detail?id={id}")
	fmt.Println("  DELETE /products/detail?id={id}")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop the server")
	fmt.Println()

	// Start HTTP server
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}

// seedData creates sample data for testing
func seedData(userUseCase *usecase.UserUseCase, productUseCase *usecase.ProductUseCase) {
	ctx := context.Background()
	fmt.Println("Seeding sample data...")

	// Create sample users
	users := []struct {
		username string
		email    string
		fullName string
	}{
		{"alice", "alice@example.com", "Alice Johnson"},
		{"bob", "bob@example.com", "Bob Smith"},
		{"carol", "carol@example.com", "Carol Williams"},
	}

	for _, u := range users {
		_, err := userUseCase.CreateUser(ctx, dto.CreateUserRequest{
			Username: u.username,
			Email:    u.email,
			Password: "password123",
			FullName: u.fullName,
		})
		if err != nil {
			fmt.Printf("  Warning: Could not create user %s: %v\n", u.username, err)
		} else {
			fmt.Printf("  ✓ Created user: %s\n", u.username)
		}
	}

	// Create sample products
	products := []struct {
		name        string
		description string
		price       float64
		stock       int
	}{
		{"Laptop", "High-performance laptop for developers", 1299.99, 10},
		{"Wireless Mouse", "Ergonomic wireless mouse", 29.99, 50},
		{"Mechanical Keyboard", "RGB mechanical keyboard", 149.99, 25},
		{"USB-C Hub", "7-in-1 USB-C hub with HDMI", 49.99, 30},
		{"Monitor", "27-inch 4K monitor", 399.99, 15},
	}

	for _, p := range products {
		_, err := productUseCase.CreateProduct(ctx, dto.CreateProductRequest{
			Name:        p.name,
			Description: p.description,
			Price:       p.price,
			Stock:       p.stock,
			CategoryID:  1,
		})
		if err != nil {
			fmt.Printf("  Warning: Could not create product %s: %v\n", p.name, err)
		} else {
			fmt.Printf("  ✓ Created product: %s\n", p.name)
		}
	}

	fmt.Println("Sample data seeded successfully!")
	fmt.Println()
}

// getAPIDocumentation returns HTML documentation for the API
func getAPIDocumentation() string {
	return `
<!DOCTYPE html>
<html>
<head>
    <title>Clean Architecture API</title>
    <style>
        body { font-family: Arial, sans-serif; max-width: 1200px; margin: 0 auto; padding: 20px; }
        h1 { color: #333; }
        h2 { color: #666; margin-top: 30px; }
        .endpoint { background: #f5f5f5; padding: 15px; margin: 10px 0; border-radius: 5px; }
        .method { display: inline-block; padding: 5px 10px; border-radius: 3px; font-weight: bold; color: white; }
        .get { background: #61affe; }
        .post { background: #49cc90; }
        .put { background: #fca130; }
        .delete { background: #f93e3e; }
        code { background: #e8e8e8; padding: 2px 6px; border-radius: 3px; }
        pre { background: #2d2d2d; color: #f8f8f8; padding: 15px; border-radius: 5px; overflow-x: auto; }
    </style>
</head>
<body>
    <h1>🏗️ Clean Architecture API Example</h1>
    <p>This is a demonstration of clean architecture in Go with proper separation of concerns.</p>
    
    <h2>Architecture Layers</h2>
    <ul>
        <li><strong>Entity:</strong> Core domain models (User, Product)</li>
        <li><strong>DTO:</strong> Data Transfer Objects for API requests/responses</li>
        <li><strong>Repository:</strong> Data access layer (in-memory implementation)</li>
        <li><strong>UseCase:</strong> Business logic layer</li>
        <li><strong>Handler:</strong> HTTP request/response handling</li>
    </ul>

    <h2>👤 User Endpoints</h2>
    
    <div class="endpoint">
        <span class="method post">POST</span> <code>/users</code>
        <p>Create a new user</p>
        <pre>{
  "username": "john",
  "email": "john@example.com",
  "password": "password123",
  "full_name": "John Doe"
}</pre>
    </div>

    <div class="endpoint">
        <span class="method get">GET</span> <code>/users?page=1&page_size=10&search=alice</code>
        <p>List users with pagination and search</p>
    </div>

    <div class="endpoint">
        <span class="method get">GET</span> <code>/users/detail?id=1</code>
        <p>Get user by ID</p>
    </div>

    <div class="endpoint">
        <span class="method put">PUT</span> <code>/users/detail?id=1</code>
        <p>Update user information</p>
        <pre>{
  "full_name": "John Smith",
  "email": "john.smith@example.com"
}</pre>
    </div>

    <div class="endpoint">
        <span class="method delete">DELETE</span> <code>/users/detail?id=1</code>
        <p>Delete user</p>
    </div>

    <div class="endpoint">
        <span class="method post">POST</span> <code>/login</code>
        <p>User login</p>
        <pre>{
  "username": "alice",
  "password": "password123"
}</pre>
    </div>

    <h2>📦 Product Endpoints</h2>
    
    <div class="endpoint">
        <span class="method post">POST</span> <code>/products</code>
        <p>Create a new product</p>
        <pre>{
  "name": "Laptop",
  "description": "High-performance laptop",
  "price": 1299.99,
  "stock": 10,
  "category_id": 1
}</pre>
    </div>

    <div class="endpoint">
        <span class="method get">GET</span> <code>/products?page=1&page_size=10&search=laptop</code>
        <p>List products with pagination and filters</p>
    </div>

    <div class="endpoint">
        <span class="method get">GET</span> <code>/products/detail?id=1</code>
        <p>Get product by ID</p>
    </div>

    <div class="endpoint">
        <span class="method put">PUT</span> <code>/products/detail?id=1</code>
        <p>Update product information</p>
        <pre>{
  "name": "Gaming Laptop",
  "price": 1499.99,
  "stock": 5
}</pre>
    </div>

    <div class="endpoint">
        <span class="method delete">DELETE</span> <code>/products/detail?id=1</code>
        <p>Delete product</p>
    </div>

    <h2>🧪 Try It Out</h2>
    <p>Use curl or any HTTP client to test the endpoints:</p>
    <pre>curl http://localhost:8080/users
curl http://localhost:8080/products
curl -X POST http://localhost:8080/login -d '{"username":"alice","password":"password123"}'</pre>

    <h2>📚 Sample Data</h2>
    <p>The application is pre-seeded with sample users and products for testing.</p>
    <ul>
        <li>Users: alice, bob, carol (password: password123)</li>
        <li>Products: Laptop, Mouse, Keyboard, USB Hub, Monitor</li>
    </ul>
</body>
</html>
`
}
