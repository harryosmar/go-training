# Example 9: Context Package 🔄

## Overview

This example demonstrates Go's `context` package, which is essential for managing cancellation, timeouts, deadlines, and request-scoped values across API boundaries and goroutines.

## What You'll Learn

- ✅ What is context and why it's important
- ✅ Creating contexts (Background, TODO)
- ✅ Context cancellation
- ✅ Context with timeout
- ✅ Context with deadline
- ✅ Passing values through context (session data)
- ✅ Real-world use cases
- ✅ Best practices and common patterns

## What is Context?

The `context` package provides a way to carry:
1. **Cancellation signals** - Stop operations gracefully
2. **Deadlines/Timeouts** - Limit operation duration
3. **Request-scoped values** - Pass metadata (user ID, request ID, etc.)

### Why Context Matters

```go
// Without context - no way to cancel or timeout
func fetchData() ([]byte, error) {
    // This might run forever!
    return http.Get("https://slow-api.com/data")
}

// With context - can cancel or timeout
func fetchData(ctx context.Context) ([]byte, error) {
    req, _ := http.NewRequestWithContext(ctx, "GET", "https://slow-api.com/data", nil)
    resp, err := http.DefaultClient.Do(req)
    // Automatically cancelled if context times out
    return ioutil.ReadAll(resp.Body)
}
```

## Context Types

### 1. Background Context

**When to use:** Root context for main function, initialization, tests

```go
func main() {
    ctx := context.Background()
    // Use as parent for other contexts
}
```

### 2. TODO Context

**When to use:** Placeholder when you're unsure which context to use

```go
func processData() {
    ctx := context.TODO()
    // TODO: Replace with proper context later
}
```

## Context Operations

### 1. Context with Cancel

**Use case:** Manually cancel operations

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel() // Always call cancel to release resources

go func() {
    select {
    case <-ctx.Done():
        fmt.Println("Operation cancelled:", ctx.Err())
        return
    }
}()

// Cancel when needed
cancel()
```

**Real-world example:**
- User cancels a file upload
- Stop all related goroutines when one fails
- Graceful shutdown of services

### 2. Context with Timeout

**Use case:** Automatically cancel after a duration

```go
// Cancel after 5 seconds
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

select {
case result := <-doWork(ctx):
    fmt.Println("Work completed:", result)
case <-ctx.Done():
    fmt.Println("Timeout:", ctx.Err()) // context deadline exceeded
}
```

**Real-world example:**
- HTTP requests (don't wait forever)
- Database queries (prevent hanging)
- External API calls

### 3. Context with Deadline

**Use case:** Cancel at a specific time

```go
// Cancel at 3:00 PM
deadline := time.Date(2024, 12, 1, 15, 0, 0, 0, time.Local)
ctx, cancel := context.WithDeadline(context.Background(), deadline)
defer cancel()

<-ctx.Done()
fmt.Println("Deadline reached!")
```

**Real-world example:**
- Batch jobs that must complete by a certain time
- Rate limiting windows
- Scheduled task cutoffs

### 4. Context with Values

**Use case:** Pass request-scoped data

```go
// Add values to context
ctx := context.Background()
ctx = context.WithValue(ctx, "userID", "12345")
ctx = context.WithValue(ctx, "requestID", "req-abc")

// Retrieve values
userID := ctx.Value("userID").(string)
requestID := ctx.Value("requestID").(string)
```

**Real-world example:**
- User authentication info
- Request IDs for tracing
- Correlation IDs for logging
- Session data

## Real-World Use Cases

### Use Case 1: HTTP Request with Timeout

```go
func fetchUserData(ctx context.Context, userID string) (*User, error) {
    // Create HTTP request with context
    req, err := http.NewRequestWithContext(
        ctx,
        "GET",
        fmt.Sprintf("https://api.example.com/users/%s", userID),
        nil,
    )
    if err != nil {
        return nil, err
    }

    // Make request (will be cancelled if context times out)
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    // Parse response
    var user User
    json.NewDecoder(resp.Body).Decode(&user)
    return &user, nil
}

// Usage
ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
defer cancel()

user, err := fetchUserData(ctx, "123")
if err != nil {
    log.Println("Failed to fetch user:", err)
}
```

### Use Case 2: Database Query with Timeout

```go
func getUserByID(ctx context.Context, db *sql.DB, id int) (*User, error) {
    // Query with context (automatically cancelled on timeout)
    row := db.QueryRowContext(ctx, "SELECT id, name, email FROM users WHERE id = ?", id)
    
    var user User
    err := row.Scan(&user.ID, &user.Name, &user.Email)
    if err != nil {
        return nil, err
    }
    
    return &user, nil
}

// Usage
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel()

user, err := getUserByID(ctx, db, 123)
```

### Use Case 3: Multiple Goroutines with Cancellation

```go
func processFiles(ctx context.Context, files []string) error {
    // Create error group
    g, ctx := errgroup.WithContext(ctx)
    
    // Process each file in parallel
    for _, file := range files {
        file := file // Capture loop variable
        g.Go(func() error {
            return processFile(ctx, file)
        })
    }
    
    // Wait for all goroutines (cancelled if any fails)
    return g.Wait()
}

func processFile(ctx context.Context, filename string) error {
    // Check for cancellation
    select {
    case <-ctx.Done():
        return ctx.Err()
    default:
    }
    
    // Process file...
    return nil
}
```

### Use Case 4: Request Tracing with Context Values

```go
type contextKey string

const (
    requestIDKey contextKey = "requestID"
    userIDKey    contextKey = "userID"
)

// Middleware adds request ID
func requestIDMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        requestID := generateRequestID()
        ctx := context.WithValue(r.Context(), requestIDKey, requestID)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

// Handler uses request ID for logging
func handleRequest(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    requestID := ctx.Value(requestIDKey).(string)
    
    log.Printf("[%s] Processing request", requestID)
    
    // Pass context to other functions
    result, err := processData(ctx)
    if err != nil {
        log.Printf("[%s] Error: %v", requestID, err)
        http.Error(w, "Internal error", 500)
        return
    }
    
    json.NewEncoder(w).Encode(result)
}

func processData(ctx context.Context) (interface{}, error) {
    requestID := ctx.Value(requestIDKey).(string)
    log.Printf("[%s] Processing data", requestID)
    
    // All logs will have the same request ID
    return fetchFromDB(ctx)
}
```

## When to Use Context

### ✅ DO Use Context For:

1. **Cancellation**
   ```go
   ctx, cancel := context.WithCancel(context.Background())
   defer cancel()
   ```

2. **Timeouts**
   ```go
   ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
   defer cancel()
   ```

3. **Deadlines**
   ```go
   ctx, cancel := context.WithDeadline(context.Background(), deadline)
   defer cancel()
   ```

4. **Request-scoped values**
   ```go
   ctx = context.WithValue(ctx, "userID", "123")
   ctx = context.WithValue(ctx, "requestID", "req-abc")
   ```

5. **Passing through API boundaries**
   ```go
   func HandleRequest(ctx context.Context) {
       data := fetchData(ctx)
       process(ctx, data)
   }
   ```

### ❌ DON'T Use Context For:

1. **Passing optional parameters**
   ```go
   // Bad
   ctx = context.WithValue(ctx, "timeout", 5)
   
   // Good
   func fetchData(ctx context.Context, timeout time.Duration)
   ```

2. **Storing in structs**
   ```go
   // Bad
   type Server struct {
       ctx context.Context
   }
   
   // Good
   type Server struct {}
   func (s *Server) Handle(ctx context.Context)
   ```

3. **Passing nil context**
   ```go
   // Bad
   processData(nil)
   
   // Good
   processData(context.Background())
   ```

## Best Practices

### 1. Always Pass Context as First Parameter

```go
// ✅ Correct
func fetchUser(ctx context.Context, id string) (*User, error)

// ❌ Wrong
func fetchUser(id string, ctx context.Context) (*User, error)
```

### 2. Always Call cancel()

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel() // ✅ Always defer cancel to release resources
```

### 3. Don't Store Context in Structs

```go
// ❌ Wrong
type Handler struct {
    ctx context.Context
}

// ✅ Correct
type Handler struct {}

func (h *Handler) Process(ctx context.Context) error {
    // Use ctx as parameter
}
```

### 4. Use Typed Keys for Context Values

```go
// ✅ Correct - prevents key collisions
type contextKey string

const userIDKey contextKey = "userID"

ctx = context.WithValue(ctx, userIDKey, "123")
userID := ctx.Value(userIDKey).(string)

// ❌ Wrong - string keys can collide
ctx = context.WithValue(ctx, "userID", "123")
```

### 5. Check for Cancellation in Long Operations

```go
func processLargeDataset(ctx context.Context, data []Item) error {
    for i, item := range data {
        // Check for cancellation periodically
        if i%100 == 0 {
            select {
            case <-ctx.Done():
                return ctx.Err()
            default:
            }
        }
        
        processItem(item)
    }
    return nil
}
```

### 6. Propagate Context Through Call Chain

```go
func HandleHTTPRequest(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context() // Get context from request
    
    // Pass context to all downstream calls
    user, err := getUser(ctx, userID)
    if err != nil {
        return
    }
    
    orders, err := getOrders(ctx, user.ID)
    if err != nil {
        return
    }
}

func getUser(ctx context.Context, id string) (*User, error) {
    // Pass context to database
    return db.QueryUser(ctx, id)
}

func getOrders(ctx context.Context, userID string) ([]Order, error) {
    // Pass context to database
    return db.QueryOrders(ctx, userID)
}
```

## Common Patterns

### Pattern 1: Timeout with Fallback

```go
func fetchWithFallback(ctx context.Context) (string, error) {
    ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
    defer cancel()
    
    resultChan := make(chan string)
    errorChan := make(chan error)
    
    go func() {
        result, err := fetchFromPrimarySource(ctx)
        if err != nil {
            errorChan <- err
            return
        }
        resultChan <- result
    }()
    
    select {
    case result := <-resultChan:
        return result, nil
    case <-ctx.Done():
        // Timeout - try fallback
        return fetchFromCache()
    }
}
```

### Pattern 2: Fan-Out with Context

```go
func processMultipleSources(ctx context.Context, sources []string) ([]Result, error) {
    resultChan := make(chan Result, len(sources))
    errorChan := make(chan error, len(sources))
    
    for _, source := range sources {
        go func(s string) {
            result, err := fetchFromSource(ctx, s)
            if err != nil {
                errorChan <- err
                return
            }
            resultChan <- result
        }(source)
    }
    
    var results []Result
    for i := 0; i < len(sources); i++ {
        select {
        case result := <-resultChan:
            results = append(results, result)
        case err := <-errorChan:
            return nil, err
        case <-ctx.Done():
            return nil, ctx.Err()
        }
    }
    
    return results, nil
}
```

### Pattern 3: Graceful Shutdown

```go
func runServer(ctx context.Context) error {
    server := &http.Server{Addr: ":8080"}
    
    // Start server in goroutine
    go func() {
        if err := server.ListenAndServe(); err != nil {
            log.Println("Server error:", err)
        }
    }()
    
    // Wait for context cancellation
    <-ctx.Done()
    
    // Graceful shutdown with timeout
    shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    
    return server.Shutdown(shutdownCtx)
}

// Usage
ctx, cancel := context.WithCancel(context.Background())

// Handle OS signals
sigChan := make(chan os.Signal, 1)
signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

go func() {
    <-sigChan
    cancel() // Trigger graceful shutdown
}()

runServer(ctx)
```

## Context Errors

```go
// Check which error occurred
select {
case <-ctx.Done():
    switch ctx.Err() {
    case context.Canceled:
        fmt.Println("Operation was cancelled")
    case context.DeadlineExceeded:
        fmt.Println("Operation timed out")
    }
}
```

## Running the Example

```bash
cd example9-context
go run main.go
```

## Key Takeaways

- 🔄 **Context** = Cancellation + Timeouts + Values
- ⏱️ **Timeout** = Automatic cancellation after duration
- 📅 **Deadline** = Cancellation at specific time
- 🔑 **Values** = Request-scoped data (user ID, request ID)
- 🎯 **First Parameter** = Always pass context as first param
- 🧹 **Always Cancel** = Call `defer cancel()` to release resources
- 🚫 **Don't Store** = Never store context in structs
- ✅ **Propagate** = Pass context through entire call chain
- 🔍 **Check Cancellation** = Periodically check `ctx.Done()` in loops
- 📝 **Typed Keys** = Use custom types for context value keys

## Common Use Cases Summary

| Use Case | Context Type | Example |
|----------|-------------|---------|
| HTTP Request | WithTimeout | API calls with 5s timeout |
| Database Query | WithTimeout | Queries with 2s timeout |
| Batch Processing | WithCancel | Cancel all workers at once |
| Graceful Shutdown | WithCancel | Stop server on SIGTERM |
| Request Tracing | WithValue | Pass request ID through layers |
| User Session | WithValue | Pass user info to handlers |
| Scheduled Tasks | WithDeadline | Jobs that must finish by 5 PM |
| External API | WithTimeout | Third-party service calls |

## Next Steps

- Practice using context in HTTP handlers
- Implement graceful shutdown in your services
- Add request tracing with context values
- Use context for database operations
- Study the `errgroup` package for advanced patterns

---

**Context is essential for production Go code!** Master it to write robust, cancellable, and traceable applications.
