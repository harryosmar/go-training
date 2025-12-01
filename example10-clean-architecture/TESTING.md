# Testing Guide 🧪

## Overview

This document explains the testing strategy for the clean architecture example. Each layer is independently testable, demonstrating one of the key benefits of clean architecture.

## Test Structure

```
example9-clean-architecture/
├── repository/
│   ├── user_repository.go
│   └── user_repository_test.go      ✅ Repository tests
├── usecase/
│   ├── user_usecase.go
│   └── user_usecase_test.go         ✅ UseCase tests (with mocks)
└── handler/
    ├── user_handler.go
    └── user_handler_test.go         ✅ Handler tests (with mocks)
```

## Running Tests

### Run All Tests

```bash
cd example9-clean-architecture
go test ./...
```

### Run Tests with Coverage

```bash
go test ./... -cover
```

### Run Tests with Detailed Coverage

```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Run Tests for Specific Package

```bash
# Repository tests
go test ./repository -v

# UseCase tests
go test ./usecase -v

# Handler tests
go test ./handler -v
```

### Run Specific Test

```bash
go test ./repository -run TestCreateUser -v
```

## Test Layers

### 1. Repository Layer Tests

**File:** `repository/user_repository_test.go`

**What's Tested:**
- ✅ CRUD operations (Create, Read, Update, Delete)
- ✅ Data validation
- ✅ Duplicate detection
- ✅ Pagination
- ✅ Filtering and search
- ✅ Error handling

**Example:**
```go
func TestCreateUser(t *testing.T) {
    repo := NewInMemoryUserRepository()
    
    user := &entity.User{
        Username: "testuser",
        Email:    "test@example.com",
    }
    
    err := repo.Create(user)
    if err != nil {
        t.Errorf("Expected no error, got %v", err)
    }
}
```

**Key Tests:**
- `TestCreateUser` - User creation
- `TestGetUserByID` - Retrieval by ID
- `TestGetUserByUsername` - Retrieval by username
- `TestUpdateUser` - User updates
- `TestDeleteUser` - User deletion
- `TestListUsers` - Pagination and filtering

**Why No Mocks?**
Repository tests use the actual in-memory implementation because:
- It's the data access layer (bottom of the stack)
- No external dependencies to mock
- Tests verify the implementation itself

### 2. UseCase Layer Tests

**File:** `usecase/user_usecase_test.go`

**What's Tested:**
- ✅ Business logic validation
- ✅ Business rules enforcement
- ✅ Error handling
- ✅ Entity ↔ DTO conversion
- ✅ Orchestration between repositories

**Mock Implementation:**
```go
type MockUserRepository struct {
    users map[int]*entity.User
    // ... mock methods
}

func (m *MockUserRepository) Create(user *entity.User) error {
    // Mock implementation
}
```

**Example:**
```go
func TestCreateUser_Success(t *testing.T) {
    mockRepo := NewMockUserRepository()
    useCase := NewUserUseCase(mockRepo)
    
    req := dto.CreateUserRequest{
        Username: "testuser",
        Email:    "test@example.com",
        Password: "password123",
        FullName: "Test User",
    }
    
    user, err := useCase.CreateUser(req)
    if err != nil {
        t.Errorf("Expected no error, got %v", err)
    }
}
```

**Key Tests:**
- `TestCreateUser_Success` - Successful creation
- `TestCreateUser_InvalidUsername` - Username validation
- `TestCreateUser_InvalidEmail` - Email validation
- `TestCreateUser_ShortPassword` - Password validation
- `TestCreateUser_DuplicateUsername` - Duplicate handling
- `TestGetUser_Success` - User retrieval
- `TestUpdateUser_Success` - User updates
- `TestDeleteUser_Success` - User deletion
- `TestLogin_Success` - Authentication
- `TestLogin_InvalidPassword` - Wrong password

**Why Mock Repository?**
- Tests focus on business logic, not data access
- Faster tests (no database)
- Controlled test scenarios
- Isolated from repository implementation

### 3. Handler Layer Tests

**File:** `handler/user_handler_test.go`

**What's Tested:**
- ✅ HTTP request parsing
- ✅ Request validation
- ✅ Response formatting
- ✅ Status codes
- ✅ Error responses
- ✅ Method validation

**Mock Implementation:**
```go
type MockUserUseCase struct {
    createUserFunc func(req dto.CreateUserRequest) (*dto.UserResponse, error)
    // ... other mock functions
}
```

**Example:**
```go
func TestCreateUser_Success(t *testing.T) {
    mockUseCase := &MockUserUseCase{
        createUserFunc: func(req dto.CreateUserRequest) (*dto.UserResponse, error) {
            return &dto.UserResponse{
                ID:       1,
                Username: req.Username,
            }, nil
        },
    }
    
    handler := NewUserHandler(mockUseCase)
    
    reqBody := dto.CreateUserRequest{
        Username: "testuser",
        Email:    "test@example.com",
        Password: "password123",
        FullName: "Test User",
    }
    
    body, _ := json.Marshal(reqBody)
    req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBuffer(body))
    w := httptest.NewRecorder()
    
    handler.CreateUser(w, req)
    
    if w.Code != http.StatusCreated {
        t.Errorf("Expected status %d, got %d", http.StatusCreated, w.Code)
    }
}
```

**Key Tests:**
- `TestCreateUser_Success` - Successful request
- `TestCreateUser_InvalidJSON` - Malformed JSON
- `TestCreateUser_UseCaseError` - Business logic errors
- `TestCreateUser_WrongMethod` - HTTP method validation
- `TestGetUser_Success` - GET requests
- `TestGetUser_MissingID` - Missing parameters
- `TestGetUser_InvalidID` - Invalid parameters
- `TestGetUser_NotFound` - 404 handling
- `TestUpdateUser_Success` - PUT requests
- `TestDeleteUser_Success` - DELETE requests
- `TestListUsers_Success` - List with pagination
- `TestLogin_Success` - Authentication endpoint
- `TestLogin_InvalidCredentials` - Auth failures

**Why Mock UseCase?**
- Tests focus on HTTP handling, not business logic
- Faster tests
- Controlled responses
- Isolated from business logic implementation

## Testing Patterns

### 1. Table-Driven Tests

Test multiple scenarios efficiently:

```go
func TestCreateUser_InvalidUsername(t *testing.T) {
    testCases := []struct {
        name     string
        username string
    }{
        {"too short", "ab"},
        {"too long", "verylongusernamethatexceedslimit"},
        {"invalid chars", "user@name"},
    }
    
    for _, tc := range testCases {
        t.Run(tc.name, func(t *testing.T) {
            // Test logic
        })
    }
}
```

### 2. Mock Pattern

Create flexible mocks with function fields:

```go
type MockRepository struct {
    createFunc func(*entity.User) error
    getFunc    func(int) (*entity.User, error)
}

func (m *MockRepository) Create(user *entity.User) error {
    if m.createFunc != nil {
        return m.createFunc(user)
    }
    return errors.New("not implemented")
}
```

### 3. HTTP Testing

Use `httptest` for handler tests:

```go
req := httptest.NewRequest(http.MethodPost, "/users", body)
w := httptest.NewRecorder()

handler.CreateUser(w, req)

if w.Code != http.StatusCreated {
    t.Errorf("Expected status %d, got %d", http.StatusCreated, w.Code)
}
```

### 4. Assertion Helpers

Keep tests readable:

```go
func assertEqual(t *testing.T, expected, actual interface{}) {
    if expected != actual {
        t.Errorf("Expected %v, got %v", expected, actual)
    }
}
```

## Test Coverage Goals

### Minimum Coverage Targets

- **Repository Layer:** 80%+ (data access is critical)
- **UseCase Layer:** 90%+ (business logic must be thorough)
- **Handler Layer:** 80%+ (HTTP handling is important)

### What to Test

✅ **Do Test:**
- Happy paths (success scenarios)
- Error paths (failure scenarios)
- Edge cases (boundary conditions)
- Validation logic
- Business rules
- Error handling

❌ **Don't Test:**
- Third-party libraries
- Generated code
- Trivial getters/setters
- Framework code

## Benefits of This Testing Approach

### 1. **Fast Tests**
- Mocks eliminate external dependencies
- No database required
- Tests run in milliseconds

### 2. **Isolated Tests**
- Each layer tested independently
- Failures are easy to locate
- Changes don't break unrelated tests

### 3. **Maintainable Tests**
- Clear test structure
- Easy to understand
- Easy to modify

### 4. **Confidence**
- High coverage
- Multiple test levels
- Catches bugs early

### 5. **Documentation**
- Tests show how to use the code
- Examples of valid inputs
- Expected behaviors

## Common Testing Mistakes

### 1. ❌ Testing Implementation Details

```go
// Bad: Testing internal state
if repo.nextID != 2 {
    t.Error("nextID should be 2")
}
```

✅ **Better: Test behavior**
```go
// Good: Testing observable behavior
user, err := repo.GetByID(1)
if err != nil || user == nil {
    t.Error("User should exist")
}
```

### 2. ❌ Brittle Tests

```go
// Bad: Depends on exact error message
if err.Error() != "user not found" {
    t.Error("Wrong error")
}
```

✅ **Better: Test error existence**
```go
// Good: Just check error occurred
if err == nil {
    t.Error("Expected error")
}
```

### 3. ❌ Testing Multiple Things

```go
// Bad: Tests creation AND retrieval
func TestCreateAndGet(t *testing.T) {
    repo.Create(user)
    retrieved, _ := repo.GetByID(user.ID)
    // ...
}
```

✅ **Better: Separate tests**
```go
// Good: One test per concern
func TestCreate(t *testing.T) { /* ... */ }
func TestGet(t *testing.T) { /* ... */ }
```

### 4. ❌ No Test Cleanup

```go
// Bad: State leaks between tests
func TestA(t *testing.T) {
    repo.Create(user) // Still there for TestB!
}
```

✅ **Better: Fresh state**
```go
// Good: New instance per test
func TestA(t *testing.T) {
    repo := NewInMemoryUserRepository()
    // ...
}
```

## Running Tests in CI/CD

### GitHub Actions Example

```yaml
name: Tests
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v2
      - uses: actions/setup-go@v2
        with:
          go-version: 1.21
      - run: go test ./... -cover
```

### Test Commands

```bash
# Run tests
go test ./...

# With coverage
go test ./... -coverprofile=coverage.out

# With race detection
go test ./... -race

# Verbose output
go test ./... -v

# Specific package
go test ./usecase -v

# Specific test
go test ./usecase -run TestCreateUser -v
```

## Best Practices

1. ✅ **Write tests first** (TDD) or alongside code
2. ✅ **Keep tests simple** and focused
3. ✅ **Use descriptive names** (TestCreateUser_DuplicateUsername)
4. ✅ **Test one thing** per test function
5. ✅ **Use table-driven tests** for multiple scenarios
6. ✅ **Mock external dependencies** (database, APIs)
7. ✅ **Don't mock what you own** (test real implementations when possible)
8. ✅ **Test behavior, not implementation**
9. ✅ **Keep tests independent** (no shared state)
10. ✅ **Make tests readable** (clear arrange-act-assert)

## Next Steps

- Add integration tests (test multiple layers together)
- Add end-to-end tests (test full API)
- Add benchmark tests (performance)
- Add load tests (stress testing)
- Set up continuous integration
- Track coverage over time

---

**Testing is not optional!** It's an essential part of clean architecture and professional development.
