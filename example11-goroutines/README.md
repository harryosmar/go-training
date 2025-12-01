# Example 11: Advanced Goroutines & Concurrency Patterns 🔀

## Overview

This example demonstrates advanced Go concurrency patterns using goroutines and channels. Learn how to build robust, concurrent applications with proper synchronization, graceful shutdown, and error handling.

## What You'll Learn

- ✅ Goroutines basics and concurrent execution
- ✅ WaitGroup for synchronization
- ✅ Channels for communication
- ✅ Buffered vs unbuffered channels
- ✅ Worker Pool pattern
- ✅ Fan-Out Fan-In pattern
- ✅ Pipeline pattern
- ✅ Graceful shutdown with context
- ✅ Retry logic with goroutines
- ✅ Rate limiting
- ✅ Signal handling for clean exits

## Reference Repository

This example is inspired by patterns from:
**[harryosmar/go-routine-patterns](https://github.com/harryosmar/go-routine-patterns)**

A comprehensive collection of Go concurrency patterns with visual sequence diagrams covering:
- Graceful shutdown with context and WaitGroup
- Signal handling for clean exits
- Worker pool implementation with dynamic tasks
- Retry logic with safe channel operations
- Timeout-based shutdown
- Error handling and logging

## Goroutines Basics

### What is a Goroutine?

A goroutine is a lightweight thread managed by the Go runtime. They're cheap to create and efficient to run.

```go
// Sequential execution
doTask("A")
doTask("B")
doTask("C")

// Concurrent execution
go doTask("A")  // Runs in separate goroutine
go doTask("B")  // Runs in separate goroutine
go doTask("C")  // Runs in separate goroutine
```

**Key Points:**
- Goroutines are NOT OS threads (much lighter)
- Thousands of goroutines can run on a few OS threads
- Go runtime handles scheduling
- Start with `go` keyword

## Synchronization with WaitGroup

### Problem: How to wait for goroutines to finish?

```go
var wg sync.WaitGroup

for i := 1; i <= 3; i++ {
    wg.Add(1)  // Increment counter
    go func(id int) {
        defer wg.Done()  // Decrement when done
        // Do work...
    }(i)
}

wg.Wait()  // Block until counter reaches 0
```

**When to use:**
- Need to wait for multiple goroutines
- Don't need results from goroutines
- Simple synchronization

## Channels for Communication

### Unbuffered Channels

```go
ch := make(chan int)  // Unbuffered

// Send blocks until receive is ready
go func() {
    ch <- 42  // Blocks here
}()

value := <-ch  // Receive unblocks send
```

**Characteristics:**
- Send blocks until receiver is ready
- Receive blocks until sender is ready
- Synchronous communication
- No storage capacity

### Buffered Channels

```go
ch := make(chan int, 3)  // Buffer size 3

ch <- 1  // Doesn't block
ch <- 2  // Doesn't block
ch <- 3  // Doesn't block
ch <- 4  // Blocks! Buffer full

<-ch  // Receive, now buffer has space
```

**Characteristics:**
- Send blocks only when buffer is full
- Receive blocks only when buffer is empty
- Asynchronous communication
- Has storage capacity

### Channel Operations

```go
// Send
ch <- value

// Receive
value := <-ch

// Receive and check if closed
value, ok := <-ch
if !ok {
    // Channel is closed
}

// Close channel (sender's responsibility)
close(ch)

// Range over channel (until closed)
for value := range ch {
    // Process value
}
```

## Concurrency Patterns

### Pattern 1: Worker Pool

**Use case:** Fixed number of workers processing many jobs

```go
const numWorkers = 3
jobs := make(chan Job, 100)
results := make(chan Result, 100)

// Start workers
for w := 1; w <= numWorkers; w++ {
    go worker(w, jobs, results)
}

// Send jobs
for j := range jobList {
    jobs <- j
}
close(jobs)

// Collect results
for r := range results {
    // Process result
}
```

**Benefits:**
- Control concurrency level
- Efficient resource usage
- Easy to scale

**When to use:**
- CPU-bound tasks
- Rate limiting
- Resource pooling (DB connections, etc.)

### Pattern 2: Fan-Out Fan-In

**Use case:** Distribute work to multiple workers, then combine results

```go
// Fan-Out: Multiple workers read from same channel
input := make(chan int)
outputs := make([]<-chan int, numWorkers)

for i := 0; i < numWorkers; i++ {
    outputs[i] = worker(input)
}

// Fan-In: Combine results from multiple channels
result := merge(outputs...)
```

**Benefits:**
- Parallel processing
- Load distribution
- Result aggregation

**When to use:**
- Independent tasks
- Need to aggregate results
- Maximize parallelism

### Pattern 3: Pipeline

**Use case:** Chain of processing stages

```go
// Stage 1: Generate
numbers := generate(1, 2, 3, 4, 5)

// Stage 2: Transform
squares := square(numbers)

// Stage 3: Filter
evens := filterEven(squares)

// Consume
for n := range evens {
    fmt.Println(n)
}
```

**Benefits:**
- Clear separation of concerns
- Easy to add/remove stages
- Streaming data processing

**When to use:**
- Data transformation pipelines
- Stream processing
- ETL operations

### Pattern 4: Graceful Shutdown

**Use case:** Clean shutdown of concurrent workers

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

var wg sync.WaitGroup

// Start workers
for i := 0; i < numWorkers; i++ {
    wg.Add(1)
    go worker(ctx, &wg)
}

// On shutdown signal
cancel()  // Signal all workers to stop

// Wait for cleanup
wg.Wait()
```

**Benefits:**
- Clean resource cleanup
- No goroutine leaks
- Coordinated shutdown

**When to use:**
- Long-running services
- Need clean shutdown
- Resource cleanup required

### Pattern 5: Retry Logic

**Use case:** Retry failed operations

```go
func retryOperation(op func() error, maxRetries int, delay time.Duration) error {
    for i := 0; i < maxRetries; i++ {
        err := op()
        if err == nil {
            return nil
        }
        
        if i < maxRetries-1 {
            time.Sleep(delay)
        }
    }
    return fmt.Errorf("max retries exceeded")
}
```

**Benefits:**
- Handle transient failures
- Automatic recovery
- Configurable backoff

**When to use:**
- Network operations
- External API calls
- Flaky operations

### Pattern 6: Rate Limiting

**Use case:** Control request frequency

```go
limiter := time.NewTicker(time.Second / 10)  // 10 req/sec
defer limiter.Stop()

for req := range requests {
    <-limiter.C  // Wait for rate limiter
    processRequest(req)
}
```

**Benefits:**
- Prevent resource exhaustion
- Comply with API limits
- Smooth traffic

**When to use:**
- API rate limits
- Resource protection
- Traffic shaping

## Best Practices

### 1. Always Close Channels (Sender's Responsibility)

```go
// ✅ Correct
go func() {
    defer close(ch)
    for _, item := range items {
        ch <- item
    }
}()

// ❌ Wrong - never closes
go func() {
    for _, item := range items {
        ch <- item
    }
}()
```

### 2. Use defer for Cleanup

```go
// ✅ Correct
func worker(wg *sync.WaitGroup) {
    defer wg.Done()  // Always called, even on panic
    // Do work...
}

// ❌ Wrong - might forget to call
func worker(wg *sync.WaitGroup) {
    // Do work...
    wg.Done()  // Easy to forget or skip on error
}
```

### 3. Avoid Goroutine Leaks

```go
// ✅ Correct - goroutine can exit
func search(ctx context.Context) {
    result := make(chan string, 1)  // Buffered!
    go func() {
        result <- doSearch()
    }()
    
    select {
    case r := <-result:
        return r
    case <-ctx.Done():
        return ""  // Goroutine won't leak
    }
}

// ❌ Wrong - goroutine leaks on timeout
func search(ctx context.Context) {
    result := make(chan string)  // Unbuffered!
    go func() {
        result <- doSearch()  // Blocks forever if no receiver
    }()
    
    select {
    case r := <-result:
        return r
    case <-ctx.Done():
        return ""  // Goroutine still blocked on send!
    }
}
```

### 4. Pass Channels as Parameters

```go
// ✅ Correct
func worker(jobs <-chan Job, results chan<- Result) {
    for job := range jobs {
        results <- process(job)
    }
}

// ❌ Wrong - closure captures channel
jobs := make(chan Job)
go func() {
    for job := range jobs {  // Captures jobs from outer scope
        // ...
    }
}()
```

### 5. Use Context for Cancellation

```go
// ✅ Correct
func worker(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            return
        default:
            // Do work
        }
    }
}

// ❌ Wrong - no way to stop
func worker() {
    for {
        // Do work - runs forever!
    }
}
```

### 6. Handle Panics in Goroutines

```go
// ✅ Correct
go func() {
    defer func() {
        if r := recover(); r != nil {
            log.Printf("Recovered from panic: %v", r)
        }
    }()
    // Do work that might panic
}()

// ❌ Wrong - panic crashes entire program
go func() {
    // Do work - panic kills everything!
}()
```

### 7. Don't Start Goroutines in Libraries

```go
// ✅ Correct - let caller control concurrency
func ProcessData(data []Item) <-chan Result {
    results := make(chan Result)
    go func() {
        defer close(results)
        for _, item := range data {
            results <- process(item)
        }
    }()
    return results
}

// Caller controls concurrency
results := ProcessData(data)
for r := range results {
    // Process
}

// ❌ Wrong - library controls concurrency
func ProcessData(data []Item) []Result {
    var results []Result
    for _, item := range data {
        go func(i Item) {  // Hidden goroutines!
            results = append(results, process(i))  // Race condition!
        }(item)
    }
    return results
}
```

## Common Pitfalls

### Pitfall 1: Loop Variable Capture

```go
// ❌ Wrong
for i := 0; i < 5; i++ {
    go func() {
        fmt.Println(i)  // All print 5!
    }()
}

// ✅ Correct - pass as parameter
for i := 0; i < 5; i++ {
    go func(id int) {
        fmt.Println(id)  // Prints 0, 1, 2, 3, 4
    }(i)
}

// ✅ Correct - create local copy
for i := 0; i < 5; i++ {
    i := i  // Shadow variable
    go func() {
        fmt.Println(i)
    }()
}
```

### Pitfall 2: Sending to Closed Channel

```go
// ❌ Wrong - panics!
close(ch)
ch <- value  // panic: send on closed channel

// ✅ Correct - check before send
select {
case ch <- value:
    // Sent successfully
case <-ctx.Done():
    // Context cancelled
}
```

### Pitfall 3: Race Conditions

```go
// ❌ Wrong - race condition
var counter int
for i := 0; i < 100; i++ {
    go func() {
        counter++  // Not atomic!
    }()
}

// ✅ Correct - use mutex
var (
    counter int
    mu      sync.Mutex
)
for i := 0; i < 100; i++ {
    go func() {
        mu.Lock()
        counter++
        mu.Unlock()
    }()
}

// ✅ Better - use atomic
var counter int64
for i := 0; i < 100; i++ {
    go func() {
        atomic.AddInt64(&counter, 1)
    }()
}
```

## Running the Example

```bash
cd example11-goroutines
go run main.go
```

## Performance Tips

### 1. Limit Goroutine Count

```go
// Use worker pool instead of unlimited goroutines
const maxWorkers = 10
sem := make(chan struct{}, maxWorkers)

for _, task := range tasks {
    sem <- struct{}{}  // Acquire
    go func(t Task) {
        defer func() { <-sem }()  // Release
        process(t)
    }(task)
}
```

### 2. Use Buffered Channels Wisely

```go
// Good for known capacity
results := make(chan Result, len(jobs))

// Avoid huge buffers
ch := make(chan int, 1000000)  // Wastes memory
```

### 3. Reuse Goroutines (Worker Pool)

```go
// Better than creating goroutine per task
for w := 0; w < numWorkers; w++ {
    go worker(jobs)
}
```

## Real-World Use Cases

### Use Case 1: Parallel API Calls

```go
func fetchMultipleAPIs(urls []string) []Response {
    results := make(chan Response, len(urls))
    
    for _, url := range urls {
        go func(u string) {
            results <- fetchAPI(u)
        }(url)
    }
    
    var responses []Response
    for i := 0; i < len(urls); i++ {
        responses = append(responses, <-results)
    }
    return responses
}
```

### Use Case 2: Background Job Processing

```go
func startJobProcessor(ctx context.Context) {
    jobs := make(chan Job, 100)
    
    for w := 0; w < 5; w++ {
        go worker(ctx, jobs)
    }
    
    go func() {
        for {
            select {
            case <-ctx.Done():
                close(jobs)
                return
            case job := <-jobQueue:
                jobs <- job
            }
        }
    }()
}
```

### Use Case 3: Real-time Data Processing

```go
func processStream(ctx context.Context, input <-chan Data) <-chan Result {
    output := make(chan Result)
    
    go func() {
        defer close(output)
        for {
            select {
            case <-ctx.Done():
                return
            case data, ok := <-input:
                if !ok {
                    return
                }
                output <- process(data)
            }
        }
    }()
    
    return output
}
```

## Key Takeaways

- 🔀 **Goroutines** = Lightweight concurrent execution
- 📡 **Channels** = Communication between goroutines
- 🔄 **WaitGroup** = Wait for multiple goroutines
- 🏭 **Worker Pool** = Control concurrency level
- 🌊 **Pipeline** = Chain of processing stages
- 🎯 **Fan-Out Fan-In** = Parallel processing + aggregation
- 🛑 **Graceful Shutdown** = Clean resource cleanup
- 🔁 **Retry Logic** = Handle transient failures
- ⏱️ **Rate Limiting** = Control request frequency
- 📝 **Always close channels** = Sender's responsibility
- 🧹 **Use defer** = Guaranteed cleanup
- 🚫 **Avoid leaks** = Ensure goroutines can exit
- 🎛️ **Use context** = Cancellation and timeouts

## Additional Resources

- [Go Concurrency Patterns](https://go.dev/blog/pipelines)
- [Advanced Go Concurrency Patterns](https://go.dev/blog/io2013-talk-concurrency)
- [Share Memory By Communicating](https://go.dev/blog/codelab-share)
- [harryosmar/go-routine-patterns](https://github.com/harryosmar/go-routine-patterns) - Visual sequence diagrams

## Next Steps

- Practice building a concurrent web scraper
- Implement a job queue with worker pool
- Build a real-time data processing pipeline
- Create a graceful shutdown for HTTP server
- Experiment with different buffer sizes

---

**Master goroutines and channels to build fast, concurrent Go applications!** Remember: "Don't communicate by sharing memory; share memory by communicating."
