package main

import (
	"context"
	"fmt"
	"math/rand"
	"time"
)

func main() {
	fmt.Println("=== Go Context Examples ===")

	// Example 1: Basic context creation
	example1BasicContext()

	// Example 2: Context with cancellation
	example2ContextWithCancel()

	// Example 3: Context with timeout
	example3ContextWithTimeout()

	// Example 4: Context with deadline
	example4ContextWithDeadline()

	// Example 5: Context with values (session context)
	example5ContextWithValues()

	// Example 6: Real-world HTTP request simulation
	example6HTTPRequestSimulation()

	// Example 7: Multiple goroutines with cancellation
	example7MultipleGoroutines()

	// Example 8: Database query with timeout
	example8DatabaseQueryTimeout()
}

// Example 1: Basic context creation
func example1BasicContext() {
	fmt.Println("--- Example 1: Basic Context ---")

	// Background context - used as root context
	ctx := context.Background()
	fmt.Printf("Background context: %v\n", ctx)

	// TODO context - placeholder when you're not sure which context to use
	todoCtx := context.TODO()
	fmt.Printf("TODO context: %v\n", todoCtx)

	fmt.Println()
}

// Example 2: Context with cancellation
func example2ContextWithCancel() {
	fmt.Println("--- Example 2: Context with Cancel ---")

	// Create a cancellable context
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // Always call cancel to release resources

	// Start a goroutine that listens for cancellation
	go func() {
		select {
		case <-ctx.Done():
			fmt.Println("  Goroutine: Received cancellation signal")
			fmt.Println("  Goroutine: Error:", ctx.Err())
			return
		}
	}()

	// Simulate some work
	time.Sleep(100 * time.Millisecond)

	// Cancel the context
	fmt.Println("  Main: Cancelling context...")
	cancel()

	// Give goroutine time to process cancellation
	time.Sleep(100 * time.Millisecond)
	fmt.Println()
}

// Example 3: Context with timeout
func example3ContextWithTimeout() {
	fmt.Println("--- Example 3: Context with Timeout ---")

	// Create context that automatically cancels after 2 seconds
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Simulate a long-running operation
	fmt.Println("  Starting operation with 2-second timeout...")
	startTime := time.Now()

	select {
	case <-time.After(3 * time.Second):
		// This won't execute because context times out first
		fmt.Println("  Operation completed")
	case <-ctx.Done():
		elapsed := time.Since(startTime)
		fmt.Printf("  Operation cancelled after %.2f seconds\n", elapsed.Seconds())
		fmt.Println("  Error:", ctx.Err()) // context deadline exceeded
	}

	fmt.Println()
}

// Example 4: Context with deadline
func example4ContextWithDeadline() {
	fmt.Println("--- Example 4: Context with Deadline ---")

	// Set a specific deadline (1 second from now)
	deadline := time.Now().Add(1 * time.Second)
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()

	fmt.Printf("  Deadline set for: %s\n", deadline.Format("15:04:05"))
	fmt.Println("  Waiting for deadline...")

	<-ctx.Done()
	fmt.Println("  Deadline reached!")
	fmt.Println("  Error:", ctx.Err())
	fmt.Println()
}

// Example 5: Context with values (session context)
func example5ContextWithValues() {
	fmt.Println("--- Example 5: Context with Values (Session) ---")

	// Create context with user information
	ctx := context.Background()
	ctx = context.WithValue(ctx, "userID", "12345")
	ctx = context.WithValue(ctx, "username", "john_doe")
	ctx = context.WithValue(ctx, "role", "admin")
	ctx = context.WithValue(ctx, "requestID", "req-abc-123")

	// Pass context through function calls
	processRequest(ctx)

	fmt.Println()
}

func processRequest(ctx context.Context) {
	// Retrieve values from context
	userID := ctx.Value("userID")
	username := ctx.Value("username")
	role := ctx.Value("role")
	requestID := ctx.Value("requestID")

	fmt.Printf("  Processing request: %v\n", requestID)
	fmt.Printf("  User ID: %v\n", userID)
	fmt.Printf("  Username: %v\n", username)
	fmt.Printf("  Role: %v\n", role)

	// Pass to another function
	authenticateUser(ctx)
}

func authenticateUser(ctx context.Context) {
	role := ctx.Value("role")
	username := ctx.Value("username")

	fmt.Printf("  Authenticating user: %v with role: %v\n", username, role)

	if role == "admin" {
		fmt.Println("  ✓ Admin access granted")
	} else {
		fmt.Println("  ✗ Limited access")
	}
}

// Example 6: Real-world HTTP request simulation
func example6HTTPRequestSimulation() {
	fmt.Println("--- Example 6: HTTP Request Simulation ---")

	// Simulate an HTTP request with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// Add request metadata
	ctx = context.WithValue(ctx, "requestID", "req-xyz-789")
	ctx = context.WithValue(ctx, "userAgent", "Mozilla/5.0")

	fmt.Println("  Making API call...")
	result, err := makeAPICall(ctx, "https://api.example.com/users")

	if err != nil {
		fmt.Printf("  ✗ API call failed: %v\n", err)
	} else {
		fmt.Printf("  ✓ API call succeeded: %s\n", result)
	}

	fmt.Println()
}

func makeAPICall(ctx context.Context, url string) (string, error) {
	// Simulate API call that might take variable time
	requestID := ctx.Value("requestID")
	fmt.Printf("  [%v] Calling: %s\n", requestID, url)

	// Simulate random response time (1-4 seconds)
	responseTime := time.Duration(rand.Intn(4)+1) * time.Second

	select {
	case <-time.After(responseTime):
		return "Success: User data retrieved", nil
	case <-ctx.Done():
		return "", ctx.Err() // Return timeout or cancellation error
	}
}

// Example 7: Multiple goroutines with cancellation
func example7MultipleGoroutines() {
	fmt.Println("--- Example 7: Multiple Goroutines with Cancellation ---")

	ctx, cancel := context.WithCancel(context.Background())

	// Start multiple workers
	for i := 1; i <= 3; i++ {
		go worker(ctx, i)
	}

	// Let workers run for a bit
	time.Sleep(2 * time.Second)

	// Cancel all workers at once
	fmt.Println("  Main: Cancelling all workers...")
	cancel()

	// Give workers time to clean up
	time.Sleep(500 * time.Millisecond)
	fmt.Println()
}

func worker(ctx context.Context, id int) {
	fmt.Printf("  Worker %d: Started\n", id)

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("  Worker %d: Shutting down... (%v)\n", id, ctx.Err())
			return
		case <-time.After(500 * time.Millisecond):
			fmt.Printf("  Worker %d: Working...\n", id)
		}
	}
}

// Example 8: Database query with timeout
func example8DatabaseQueryTimeout() {
	fmt.Println("--- Example 8: Database Query with Timeout ---")

	// Set a 2-second timeout for database query
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Add query metadata
	ctx = context.WithValue(ctx, "queryID", "query-001")
	ctx = context.WithValue(ctx, "userID", "user-123")

	fmt.Println("  Executing database query...")
	users, err := queryDatabase(ctx, "SELECT * FROM users WHERE active = true")

	if err != nil {
		fmt.Printf("  ✗ Query failed: %v\n", err)
	} else {
		fmt.Printf("  ✓ Query succeeded: Found %d users\n", len(users))
		for _, user := range users {
			fmt.Printf("    - %s\n", user)
		}
	}

	fmt.Println()
}

func queryDatabase(ctx context.Context, query string) ([]string, error) {
	queryID := ctx.Value("queryID")
	fmt.Printf("  [%v] Executing: %s\n", queryID, query)

	// Simulate database query (random time: 1-3 seconds)
	queryTime := time.Duration(rand.Intn(3)+1) * time.Second

	// Channel to receive results
	resultChan := make(chan []string)
	errorChan := make(chan error)

	// Execute query in goroutine
	go func() {
		time.Sleep(queryTime) // Simulate query execution
		// Simulate successful query
		resultChan <- []string{"Alice", "Bob", "Charlie"}
	}()

	// Wait for result or timeout
	select {
	case result := <-resultChan:
		fmt.Printf("  Query completed in %.2f seconds\n", queryTime.Seconds())
		return result, nil
	case err := <-errorChan:
		return nil, err
	case <-ctx.Done():
		return nil, fmt.Errorf("query timeout: %w", ctx.Err())
	}
}

/*
OUTPUT EXAMPLE:

=== Go Context Examples ===

--- Example 1: Basic Context ---
Background context: context.Background
TODO context: context.TODO

--- Example 2: Context with Cancel ---
  Main: Cancelling context...
  Goroutine: Received cancellation signal
  Goroutine: Error: context canceled

--- Example 3: Context with Timeout ---
  Starting operation with 2-second timeout...
  Operation cancelled after 2.00 seconds
  Error: context deadline exceeded

--- Example 4: Context with Deadline ---
  Deadline set for: 14:30:45
  Waiting for deadline...
  Deadline reached!
  Error: context deadline exceeded

--- Example 5: Context with Values (Session) ---
  Processing request: req-abc-123
  User ID: 12345
  Username: john_doe
  Role: admin
  Authenticating user: john_doe with role: admin
  ✓ Admin access granted

--- Example 6: HTTP Request Simulation ---
  Making API call...
  [req-xyz-789] Calling: https://api.example.com/users
  ✓ API call succeeded: Success: User data retrieved

--- Example 7: Multiple Goroutines with Cancellation ---
  Worker 1: Started
  Worker 2: Started
  Worker 3: Started
  Worker 1: Working...
  Worker 2: Working...
  Worker 3: Working...
  Worker 1: Working...
  Worker 2: Working...
  Worker 3: Working...
  Main: Cancelling all workers...
  Worker 1: Shutting down... (context canceled)
  Worker 2: Shutting down... (context canceled)
  Worker 3: Shutting down... (context canceled)

--- Example 8: Database Query with Timeout ---
  Executing database query...
  [query-001] Executing: SELECT * FROM users WHERE active = true
  Query completed in 2.00 seconds
  ✓ Query succeeded: Found 3 users
    - Alice
    - Bob
    - Charlie
*/
