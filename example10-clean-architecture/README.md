# Example 9: Clean Architecture 🏗️

## Overview

This example demonstrates **Clean Architecture** principles in Go with proper separation of concerns. The application is organized into distinct layers, each with specific responsibilities.

## What You'll Learn

- ✅ Clean Architecture principles
- ✅ Separation of concerns
- ✅ Dependency injection
- ✅ Layer responsibilities (Entity, DTO, Repository, UseCase, Handler)
- ✅ Building maintainable and testable code

## Architecture Layers

```
┌─────────────────────────────────────────────────────────┐
│                      Handler Layer                       │
│         (HTTP Request/Response, Validation)              │
│              handler/user_handler.go                     │
│              handler/product_handler.go                  │
└────────────────────┬────────────────────────────────────┘
                     │ calls
                     ▼
┌─────────────────────────────────────────────────────────┐
│                     UseCase Layer                        │
│              (Business Logic, Orchestration)             │
│              usecase/user_usecase.go                     │
│              usecase/product_usecase.go                  │
└────────────────────┬────────────────────────────────────┘
                     │ uses
                     ▼
┌─────────────────────────────────────────────────────────┐
│                   Repository Layer                       │
│              (Data Access, Persistence)                  │
│            repository/user_repository.go                 │
│            repository/product_repository.go              │
└────────────────────┬────────────────────────────────────┘
                     │ returns
                     ▼
┌─────────────────────────────────────────────────────────┐
│                     Entity Layer                         │
│              (Core Domain Models)                        │
│                  entity/user.go                          │
└─────────────────────────────────────────────────────────┘

                     ▲
                     │ uses for transfer
                     │
┌─────────────────────────────────────────────────────────┐
│                      DTO Layer                           │
│         (Data Transfer Objects, API Models)              │
│                dto/user_dto.go                           │
│               dto/product_dto.go                         │
│                dto/response.go                           │
└─────────────────────────────────────────────────────────┘
```

## Directory Structure

```
example9-clean-architecture/
├── main.go                      # Application entry point
├── README.md                    # This file
│
├── entity/                      # Domain models (database tables)
│   └── user.go                  # User, Product, Order entities
│
├── dto/                         # Data Transfer Objects
│   ├── user_dto.go              # User request/response DTOs
│   ├── product_dto.go           # Product request/response DTOs
│   └── response.go              # Generic API response wrapper
│
├── repository/                  # Data access layer
│   ├── user_repository.go       # User data operations
│   └── product_repository.go    # Product data operations
│
├── usecase/                     # Business logic layer
│   ├── user_usecase.go          # User business logic
│   └── product_usecase.go       # Product business logic
│
└── handler/                     # HTTP handlers
    ├── user_handler.go          # User HTTP endpoints
    └── product_handler.go       # Product HTTP endpoints
```

## Layer Responsibilities

### 1. Entity Layer (`entity/`)

**Purpose:** Core domain models representing database tables/data structures.

**Characteristics:**
- Pure data structures
- No business logic
- Database field mappings
- Represents the "truth" of your data

**Example:**
```go
type User struct {
    ID        int       `db:"id"`
    Username  string    `db:"username"`
    Email     string    `db:"email"`
    Password  string    `db:"password"`
    CreatedAt time.Time `db:"created_at"`
}
```

### 2. DTO Layer (`dto/`)

**Purpose:** Data Transfer Objects for API communication.

**Characteristics:**
- Request/Response structures
- Validation tags
- Excludes sensitive data (e.g., passwords)
- API-specific fields

**Example:**
```go
type CreateUserRequest struct {
    Username string `json:"username" validate:"required,min=3"`
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required,min=8"`
}

type UserResponse struct {
    ID       int    `json:"id"`
    Username string `json:"username"`
    Email    string `json:"email"`
    // Password is NOT included
}
```

**Why separate from Entity?**
- Entity = internal representation
- DTO = external representation
- Different validation rules
- Security (hide sensitive fields)

### 3. Repository Layer (`repository/`)

**Purpose:** Data access and persistence operations.

**Characteristics:**
- CRUD operations
- Database queries
- Returns entities
- Interface-based (allows different implementations)

**Example:**
```go
type UserRepository interface {
    Create(user *entity.User) error
    GetByID(id int) (*entity.User, error)
    Update(user *entity.User) error
    Delete(id int) error
}
```

**Benefits:**
- Easy to swap implementations (SQL, NoSQL, in-memory)
- Testable with mocks
- Isolates data access logic

### 4. UseCase Layer (`usecase/`)

**Purpose:** Business logic and orchestration.

**Characteristics:**
- Implements business rules
- Validates business constraints
- Orchestrates between repositories
- Converts between entities and DTOs

**Example:**
```go
func (uc *UserUseCase) CreateUser(req dto.CreateUserRequest) (*dto.UserResponse, error) {
    // 1. Business validation
    if err := uc.validateUsername(req.Username); err != nil {
        return nil, err
    }
    
    // 2. Check business rules
    if _, err := uc.userRepo.GetByUsername(req.Username); err == nil {
        return nil, errors.New("username already exists")
    }
    
    // 3. Create entity
    user := &entity.User{
        Username: req.Username,
        Password: uc.hashPassword(req.Password),
    }
    
    // 4. Save via repository
    if err := uc.userRepo.Create(user); err != nil {
        return nil, err
    }
    
    // 5. Convert to DTO and return
    return uc.entityToResponse(user), nil
}
```

**Responsibilities:**
- Business validation
- Business logic
- Transaction management
- Error handling

### 5. Handler Layer (`handler/`)

**Purpose:** HTTP request/response handling.

**Characteristics:**
- Parses HTTP requests
- Validates request format
- Calls use cases
- Formats HTTP responses
- HTTP status codes

**Example:**
```go
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
    // 1. Parse request
    var req dto.CreateUserRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        h.respondError(w, http.StatusBadRequest, "Invalid request")
        return
    }
    
    // 2. Call use case
    user, err := h.userUseCase.CreateUser(req)
    if err != nil {
        h.respondError(w, http.StatusBadRequest, err.Error())
        return
    }
    
    // 3. Return response
    h.respondSuccess(w, http.StatusCreated, user, "User created")
}
```

**Responsibilities:**
- HTTP-specific logic only
- Request parsing
- Response formatting
- Status codes
- No business logic!

## Dependency Flow

```
Handler → UseCase → Repository → Entity
   ↓         ↓
  DTO       DTO
```

**Key principle:** Dependencies point inward!
- Handler depends on UseCase
- UseCase depends on Repository
- Repository depends on Entity
- Entity depends on nothing

## How to Run

### Start the Server

```bash
cd example9-clean-architecture
go run main.go
```

The server will start on `http://localhost:8080`

### Test the API

#### Create a User
```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john",
    "email": "john@example.com",
    "password": "password123",
    "full_name": "John Doe"
  }'
```

#### List Users
```bash
curl http://localhost:8080/users?page=1&page_size=10
```

#### Get User by ID
```bash
curl http://localhost:8080/users/detail?id=1
```

#### Login
```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "alice",
    "password": "password123"
  }'
```

#### Create a Product
```bash
curl -X POST http://localhost:8080/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Laptop",
    "description": "High-performance laptop",
    "price": 1299.99,
    "stock": 10,
    "category_id": 1
  }'
```

#### List Products
```bash
curl http://localhost:8080/products?page=1&page_size=10
```

### View API Documentation

Open your browser and navigate to:
```
http://localhost:8080/
```

## Benefits of Clean Architecture

### 1. **Testability**
Each layer can be tested independently:
```go
// Test UseCase with mock repository
mockRepo := &MockUserRepository{}
useCase := NewUserUseCase(mockRepo)
```

### 2. **Maintainability**
- Clear separation of concerns
- Easy to locate code
- Changes are isolated

### 3. **Flexibility**
- Swap implementations easily
- Change database without touching business logic
- Change API format without touching business logic

### 4. **Scalability**
- Add new features without breaking existing code
- Multiple developers can work on different layers

### 5. **Reusability**
- Business logic can be reused across different interfaces (HTTP, gRPC, CLI)
- Repository can be reused across different use cases

## Common Patterns

### 1. Dependency Injection

```go
// In main.go
userRepo := repository.NewInMemoryUserRepository()
userUseCase := usecase.NewUserUseCase(userRepo)
userHandler := handler.NewUserHandler(userUseCase)
```

### 2. Interface-Based Design

```go
type UserRepository interface {
    Create(user *entity.User) error
    // ...
}

// Can have multiple implementations
type InMemoryUserRepository struct { }
type PostgresUserRepository struct { }
type MongoUserRepository struct { }
```

### 3. DTO Conversion

```go
// Entity to DTO
func (uc *UserUseCase) entityToResponse(user *entity.User) *dto.UserResponse {
    return &dto.UserResponse{
        ID:       user.ID,
        Username: user.Username,
        Email:    user.Email,
        // Password excluded!
    }
}
```

### 4. Error Handling

```go
// UseCase returns business errors
if err := uc.validateUsername(req.Username); err != nil {
    return nil, err
}

// Handler converts to HTTP errors
if err != nil {
    h.respondError(w, http.StatusBadRequest, err.Error())
    return
}
```

## Best Practices

1. ✅ **Keep layers independent** - Don't mix concerns
2. ✅ **Use interfaces** - Enables testing and flexibility
3. ✅ **Validate at boundaries** - Handler validates HTTP, UseCase validates business
4. ✅ **Convert at boundaries** - Entity ↔ DTO conversion in UseCase
5. ✅ **No business logic in handlers** - Keep them thin
6. ✅ **No HTTP in use cases** - Keep them framework-agnostic
7. ✅ **Single responsibility** - Each layer has one job

## Common Mistakes to Avoid

1. ❌ **Business logic in handlers**
   ```go
   // Wrong!
   func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
       if len(req.Username) < 3 {  // Business logic!
   ```

2. ❌ **HTTP in use cases**
   ```go
   // Wrong!
   func (uc *UseCase) CreateUser(w http.ResponseWriter, r *http.Request) {
   ```

3. ❌ **Direct entity exposure**
   ```go
   // Wrong!
   func (h *Handler) GetUser() *entity.User {  // Exposes password!
   ```

4. ❌ **Skipping layers**
   ```go
   // Wrong!
   handler → repository  // Skips use case!
   ```

## Go Naming Conventions 📝

This project follows idiomatic Go naming conventions. Understanding these patterns is crucial for writing clean, maintainable Go code.

### File and Folder Naming

#### Folder Names
```
✅ CORRECT - lowercase, singular
repository/
usecase/
handler/
entity/
dto/

❌ INCORRECT
Repository/          # Don't capitalize
repositories/        # Don't pluralize
user-repository/     # Don't use hyphens
user_repository/     # Don't use underscores for folders
```

**Rule:** Folder names should be **lowercase, singular, no separators**

#### File Names
```
✅ CORRECT - lowercase with underscores
user_repository.go
user_usecase.go
product_handler.go
user_repository_test.go

❌ INCORRECT
UserRepository.go    # Don't capitalize
userRepository.go    # Don't use camelCase
user-repository.go   # Don't use hyphens
repository.go        # Be specific
```

**Rule:** File names should be **lowercase with underscores** (snake_case)

**Special Files:**
- Test files: `*_test.go` (e.g., `user_repository_test.go`)
- Main package: `main.go`

### Struct Naming

#### Public Structs (Exported)
```go
✅ CORRECT - PascalCase starting with capital letter
type UserRepository struct { }
type ProductUseCase struct { }
type CreateUserRequest struct { }
type APIResponse struct { }

❌ INCORRECT
type userRepository struct { }    // Private (lowercase)
type User_Repository struct { }   // No underscores
type IUserRepository struct { }   // No "I" prefix
type UserRepositoryImpl struct { } // No "Impl" suffix
```

**Rule:** Public structs use **PascalCase** starting with **capital letter**

#### Private Structs (Unexported)
```go
✅ CORRECT - camelCase starting with lowercase letter
type inMemoryUserRepository struct { }
type validationError struct { }
type config struct { }

❌ INCORRECT
type InMemoryUserRepository struct { } // This is public!
type in_memory_user_repository struct { } // No underscores
```

**Rule:** Private structs use **camelCase** starting with **lowercase letter**

### Function and Method Naming

#### Public Functions (Exported)
```go
✅ CORRECT - PascalCase starting with capital letter
func NewUserRepository() *UserRepository { }
func CreateUser(ctx context.Context, req dto.CreateUserRequest) { }
func GetByID(ctx context.Context, id int) { }
func (uc *UserUseCase) ListUsers(ctx context.Context, req dto.ListUsersRequest) { }

❌ INCORRECT
func newUserRepository() { }        // Private (lowercase)
func New_User_Repository() { }      // No underscores
func getUserByID() { }              // Private (lowercase)
func Get_By_ID() { }                // No underscores
```

**Rule:** Public functions use **PascalCase** starting with **capital letter**

#### Private Functions (Unexported)
```go
✅ CORRECT - camelCase starting with lowercase letter
func validateEmail(email string) error { }
func hashPassword(password string) string { }
func (uc *UserUseCase) entityToResponse(user *entity.User) *dto.UserResponse { }
func (h *UserHandler) respondError(w http.ResponseWriter, code int, msg string) { }

❌ INCORRECT
func ValidateEmail() { }            // This is public!
func validate_email() { }           // No underscores
func Validate_Email() { }           // No underscores
```

**Rule:** Private functions use **camelCase** starting with **lowercase letter**

### Variable Naming

#### Public Variables (Exported)
```go
✅ CORRECT
var DefaultTimeout = 30 * time.Second
var MaxRetries = 3
const APIVersion = "v1"

❌ INCORRECT
var defaultTimeout = 30 * time.Second  // Private
var Default_Timeout = 30               // No underscores
var DEFAULT_TIMEOUT = 30               // Not Go style
```

#### Private Variables (Unexported)
```go
✅ CORRECT
var errNotFound = errors.New("not found")
var maxConnections = 100
const defaultPageSize = 10

❌ INCORRECT
var ErrNotFound = errors.New("not found")  // This is public!
var max_connections = 100                   // No underscores
```

#### Local Variables
```go
✅ CORRECT - Short names in small scopes
func GetUser(ctx context.Context, id int) (*User, error) {
    u, err := repo.GetByID(ctx, id)
    if err != nil {
        return nil, err
    }
    return u, nil
}

// Longer names for larger scopes
func ProcessUsers(ctx context.Context) error {
    userRepository := NewUserRepository()
    userList, err := userRepository.List(ctx, 100, 0, "", nil)
    // ...
}
```

**Common short names:**
- `ctx` - context.Context
- `err` - error
- `i`, `j`, `k` - loop indices
- `v` - value
- `ok` - boolean result
- `r` - http.Request
- `w` - http.ResponseWriter

### Interface Naming

```go
✅ CORRECT - Describe behavior, often end with "-er"
type UserRepository interface { }
type Reader interface { }
type Writer interface { }
type Closer interface { }
type UserUseCaseInterface interface { }

❌ INCORRECT
type IUserRepository interface { }           // No "I" prefix
type UserRepositoryInterface interface { }   // Redundant "Interface"
type UserRepositoryImpl interface { }        // No "Impl"
```

### Receiver Names

```go
✅ CORRECT - Consistent, short (1-2 letters)
func (uc *UserUseCase) CreateUser(ctx context.Context, req dto.CreateUserRequest) { }
func (uc *UserUseCase) GetUser(ctx context.Context, id int) { }
func (uc *UserUseCase) UpdateUser(ctx context.Context, id int, req dto.UpdateUserRequest) { }

func (r *InMemoryUserRepository) Create(ctx context.Context, user *entity.User) { }
func (r *InMemoryUserRepository) GetByID(ctx context.Context, id int) { }

❌ INCORRECT
func (this *UserUseCase) CreateUser() { }      // Don't use "this"
func (self *UserUseCase) CreateUser() { }      // Don't use "self"
func (u *UserUseCase) CreateUser() { }         // Inconsistent
func (useCase *UserUseCase) GetUser() { }      // Too long
```

**Rule:** Use the **same short receiver name** (1-2 letters) consistently across all methods of a type

### Package Naming

```go
✅ CORRECT - lowercase, singular, no underscores
package repository
package usecase
package handler
package dto
package entity

❌ INCORRECT
package Repository      // Don't capitalize
package repositories    // Don't pluralize
package user_repository // Don't use underscores
package repo           // Don't abbreviate
```

### Real Examples from This Project

#### File Structure
```
example9-clean-architecture/
├── entity/
│   └── user.go                    # lowercase with underscore
├── dto/
│   ├── user_dto.go               # lowercase with underscore
│   ├── product_dto.go
│   └── response.go
├── repository/
│   ├── user_repository.go        # lowercase with underscore
│   ├── user_repository_test.go   # test suffix
│   └── product_repository.go
├── usecase/
│   ├── user_usecase.go
│   ├── user_usecase_test.go
│   └── user_usecase_interface.go
└── handler/
    ├── user_handler.go
    ├── user_handler_test.go
    └── product_handler.go
```

#### Struct Examples
```go
// Public structs (exported)
type User struct { }                    // Entity
type UserResponse struct { }            // DTO
type UserRepository interface { }       // Interface
type UserUseCase struct { }            // UseCase
type InMemoryUserRepository struct { }  // Implementation

// Private structs (unexported)
type validationError struct { }
type config struct { }
```

#### Function Examples
```go
// Public functions (exported)
func NewUserUseCase(repo repository.UserRepository) *UserUseCase { }
func (uc *UserUseCase) CreateUser(ctx context.Context, req dto.CreateUserRequest) { }
func (r *InMemoryUserRepository) GetByID(ctx context.Context, id int) { }

// Private functions (unexported)
func (uc *UserUseCase) validateEmail(email string) error { }
func (uc *UserUseCase) hashPassword(password string) string { }
func (uc *UserUseCase) entityToResponse(user *entity.User) *dto.UserResponse { }
```

### Quick Reference Table

| Item | Public (Exported) | Private (Unexported) |
|------|------------------|---------------------|
| **Folder** | `repository/` | N/A (all lowercase) |
| **File** | `user_repository.go` | N/A (all lowercase) |
| **Struct** | `UserRepository` | `inMemoryCache` |
| **Function** | `CreateUser()` | `validateEmail()` |
| **Method** | `GetByID()` | `entityToResponse()` |
| **Variable** | `DefaultTimeout` | `maxRetries` |
| **Constant** | `APIVersion` | `defaultPageSize` |
| **Interface** | `UserRepository` | `validator` |
| **Receiver** | `(uc *UserUseCase)` | Same pattern |

### Why These Conventions Matter

1. **Visibility Control**: Capital = Public, lowercase = Private
2. **Consistency**: All Go code follows these patterns
3. **Tooling**: `go fmt`, `golint`, IDEs expect these conventions
4. **Readability**: Instantly recognize public vs private
5. **Community**: Easier collaboration with other Go developers

### Common Mistakes to Avoid

```go
❌ Don't use underscores in type names
type User_Repository struct { }

❌ Don't use "I" prefix for interfaces
type IUserRepository interface { }

❌ Don't use "Impl" suffix
type UserRepositoryImpl struct { }

❌ Don't capitalize package names
package Repository

❌ Don't use hyphens in file names
user-repository.go

❌ Don't use camelCase for file names
userRepository.go

❌ Don't pluralize folder names
repositories/

❌ Don't use "this" or "self" for receivers
func (this *UserUseCase) Create() { }
```

## Key Takeaways

- 🏗️ **Clean Architecture** = Separation of concerns
- 📦 **Entity** = Domain models (database)
- 📋 **DTO** = API models (external)
- 💾 **Repository** = Data access
- 🧠 **UseCase** = Business logic
- 🌐 **Handler** = HTTP layer
- ➡️ **Dependencies** = Point inward
- 🔄 **Conversion** = Entity ↔ DTO at boundaries
- 🧪 **Testable** = Each layer independent
- 🔧 **Flexible** = Easy to change implementations
- 📝 **Naming** = Follow Go conventions (capital = public, lowercase = private)

## Testing 🧪

This example includes comprehensive unit tests for all layers!

### Run Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test ./... -cover

# Run specific layer
go test ./repository -v
go test ./usecase -v
go test ./handler -v
```

### Test Files

- `repository/user_repository_test.go` - Repository layer tests
- `usecase/user_usecase_test.go` - UseCase layer tests with mocks
- `handler/user_handler_test.go` - Handler layer tests with mocks

### What's Tested

✅ **Repository Layer** (80+ tests)
- CRUD operations
- Data validation
- Pagination and filtering
- Error handling

✅ **UseCase Layer** (20+ tests)
- Business logic validation
- Business rules enforcement
- Entity ↔ DTO conversion
- Authentication logic

✅ **Handler Layer** (15+ tests)
- HTTP request parsing
- Response formatting
- Status codes
- Error responses

See [TESTING.md](./TESTING.md) for detailed testing documentation.

## Next Steps

- Add authentication middleware
- Implement JWT tokens
- Add database integration (PostgreSQL, MySQL)
- Add integration tests
- Implement logging and monitoring
- Add API versioning
- Implement rate limiting

---

**Clean Architecture makes your code maintainable, testable, and scalable!** Start with clear boundaries and stick to the principles.
