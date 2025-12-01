package main

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	fmt.Println("=== Advanced Go Routines Patterns ===\n")

	// Example 1: Basic goroutines
	example1BasicGoroutines()

	// Example 2: WaitGroup for synchronization
	example2WaitGroup()

	// Example 3: Channels for communication
	example3Channels()

	// Example 4: Buffered vs Unbuffered channels
	example4BufferedChannels()

	// Example 5: Worker Pool pattern
	example5WorkerPool()

	// Example 6: Fan-Out Fan-In pattern
	example6FanOutFanIn()

	// Example 7: Pipeline pattern
	example7Pipeline()

	// Example 8: Graceful shutdown with context
	example8GracefulShutdown()

	// Example 9: Retry logic with goroutines
	example9RetryLogic()

	// Example 10: Rate limiting
	example10RateLimiting()

	// Example 11: Signal handling for clean exits
	example11SignalHandling()
}

// Example 1: Basic goroutines
func example1BasicGoroutines() {
	fmt.Println("--- Example 1: Basic Goroutines ---")

	// Sequential execution
	fmt.Println("Sequential:")
	task("A")
	task("B")
	task("C")

	fmt.Println("\nConcurrent:")
	// Concurrent execution with goroutines
	go task("A")
	go task("B")
	go task("C")

	// Wait for goroutines to complete
	time.Sleep(2 * time.Second)
	fmt.Println()
}

func task(name string) {
	for i := 1; i <= 3; i++ {
		fmt.Printf("  Task %s: step %d\n", name, i)
		time.Sleep(500 * time.Millisecond)
	}
}

// Example 2: WaitGroup for synchronization
func example2WaitGroup() {
	fmt.Println("--- Example 2: WaitGroup ---")

	var wg sync.WaitGroup

	// Start 3 goroutines
	for i := 1; i <= 3; i++ {
		wg.Add(1) // Increment counter
		go func(id int) {
			defer wg.Done() // Decrement counter when done
			fmt.Printf("  Worker %d: Starting\n", id)
			time.Sleep(time.Duration(rand.Intn(1000)) * time.Millisecond)
			fmt.Printf("  Worker %d: Done\n", id)
		}(i)
	}

	fmt.Println("  Main: Waiting for workers...")
	wg.Wait() // Block until counter is 0
	fmt.Println("  Main: All workers completed\n")
}

// Example 3: Channels for communication
func example3Channels() {
	fmt.Println("--- Example 3: Channels ---")

	// Create a channel
	messages := make(chan string)

	// Send message in goroutine
	go func() {
		messages <- "Hello from goroutine!"
	}()

	// Receive message
	msg := <-messages
	fmt.Printf("  Received: %s\n", msg)

	// Channel with multiple messages
	go func() {
		messages <- "Message 1"
		messages <- "Message 2"
		messages <- "Message 3"
		close(messages) // Close channel when done
	}()

	// Receive all messages
	for msg := range messages {
		fmt.Printf("  Received: %s\n", msg)
	}
	fmt.Println()
}

// Example 4: Buffered vs Unbuffered channels
func example4BufferedChannels() {
	fmt.Println("--- Example 4: Buffered Channels ---")

	// Unbuffered channel (blocks until receiver is ready)
	unbuffered := make(chan int)
	go func() {
		fmt.Println("  Sending to unbuffered channel...")
		unbuffered <- 1 // Blocks until received
		fmt.Println("  Sent to unbuffered channel")
	}()
	time.Sleep(100 * time.Millisecond)
	fmt.Printf("  Received from unbuffered: %d\n", <-unbuffered)

	// Buffered channel (doesn't block until buffer is full)
	buffered := make(chan int, 3)
	buffered <- 1
	buffered <- 2
	buffered <- 3
	fmt.Println("  Sent 3 values to buffered channel (no blocking)")
	fmt.Printf("  Received: %d, %d, %d\n", <-buffered, <-buffered, <-buffered)
	fmt.Println()
}

// Example 5: Worker Pool pattern
func example5WorkerPool() {
	fmt.Println("--- Example 5: Worker Pool ---")

	const numWorkers = 3
	const numJobs = 10

	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	// Start workers
	var wg sync.WaitGroup
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go worker(w, jobs, results, &wg)
	}

	// Send jobs
	fmt.Printf("  Sending %d jobs to %d workers...\n", numJobs, numWorkers)
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs)

	// Wait for all workers to finish
	wg.Wait()
	close(results)

	// Collect results
	fmt.Println("  Results:")
	for result := range results {
		fmt.Printf("    Job result: %d\n", result)
	}
	fmt.Println()
}

func worker(id int, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		fmt.Printf("  Worker %d: Processing job %d\n", id, job)
		time.Sleep(time.Duration(rand.Intn(500)) * time.Millisecond)
		results <- job * 2
	}
}

// Example 6: Fan-Out Fan-In pattern
func example6FanOutFanIn() {
	fmt.Println("--- Example 6: Fan-Out Fan-In ---")

	// Input channel
	input := make(chan int, 5)
	
	// Fan-out: Multiple workers process from same input
	const numWorkers = 3
	outputs := make([]<-chan int, numWorkers)
	
	for i := 0; i < numWorkers; i++ {
		outputs[i] = fanOutWorker(i+1, input)
	}

	// Send work
	go func() {
		for i := 1; i <= 5; i++ {
			input <- i
		}
		close(input)
	}()

	// Fan-in: Combine results from multiple workers
	result := fanIn(outputs...)
	
	fmt.Println("  Combined results:")
	for val := range result {
		fmt.Printf("    %d\n", val)
	}
	fmt.Println()
}

func fanOutWorker(id int, input <-chan int) <-chan int {
	output := make(chan int)
	go func() {
		defer close(output)
		for val := range input {
			fmt.Printf("  Worker %d: Processing %d\n", id, val)
			time.Sleep(time.Duration(rand.Intn(300)) * time.Millisecond)
			output <- val * val
		}
	}()
	return output
}

func fanIn(channels ...<-chan int) <-chan int {
	var wg sync.WaitGroup
	output := make(chan int)

	// Start goroutine for each input channel
	for _, ch := range channels {
		wg.Add(1)
		go func(c <-chan int) {
			defer wg.Done()
			for val := range c {
				output <- val
			}
		}(ch)
	}

	// Close output when all inputs are done
	go func() {
		wg.Wait()
		close(output)
	}()

	return output
}

// Example 7: Pipeline pattern
func example7Pipeline() {
	fmt.Println("--- Example 7: Pipeline ---")

	// Stage 1: Generate numbers
	numbers := generate(1, 2, 3, 4, 5)

	// Stage 2: Square numbers
	squares := square(numbers)

	// Stage 3: Filter even numbers
	evens := filterEven(squares)

	// Consume results
	fmt.Println("  Pipeline results (squared evens):")
	for val := range evens {
		fmt.Printf("    %d\n", val)
	}
	fmt.Println()
}

func generate(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			out <- n
		}
	}()
	return out
}

func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			out <- n * n
		}
	}()
	return out
}

func filterEven(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			if n%2 == 0 {
				out <- n
			}
		}
	}()
	return out
}

// Example 8: Graceful shutdown with context
func example8GracefulShutdown() {
	fmt.Println("--- Example 8: Graceful Shutdown ---")

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var wg sync.WaitGroup

	// Start workers
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go gracefulWorker(ctx, i, &wg)
	}

	// Wait for timeout or completion
	wg.Wait()
	fmt.Println("  All workers shut down gracefully\n")
}

func gracefulWorker(ctx context.Context, id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("  Worker %d: Started\n", id)

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("  Worker %d: Shutting down (%v)\n", id, ctx.Err())
			return
		case <-ticker.C:
			fmt.Printf("  Worker %d: Working...\n", id)
		}
	}
}

// Example 9: Retry logic with goroutines
func example9RetryLogic() {
	fmt.Println("--- Example 9: Retry Logic ---")

	result := retryOperation(func() error {
		// Simulate operation that might fail
		if rand.Float32() < 0.7 {
			return fmt.Errorf("operation failed")
		}
		return nil
	}, 5, 500*time.Millisecond)

	if result == nil {
		fmt.Println("  ✓ Operation succeeded")
	} else {
		fmt.Printf("  ✗ Operation failed after retries: %v\n", result)
	}
	fmt.Println()
}

func retryOperation(operation func() error, maxRetries int, delay time.Duration) error {
	for i := 0; i < maxRetries; i++ {
		fmt.Printf("  Attempt %d/%d...\n", i+1, maxRetries)
		
		err := operation()
		if err == nil {
			return nil
		}

		fmt.Printf("  Failed: %v\n", err)
		
		if i < maxRetries-1 {
			fmt.Printf("  Retrying in %v...\n", delay)
			time.Sleep(delay)
		}
	}
	return fmt.Errorf("max retries exceeded")
}

// Example 10: Rate limiting
func example10RateLimiting() {
	fmt.Println("--- Example 10: Rate Limiting ---")

	// Allow 2 requests per second
	limiter := time.NewTicker(500 * time.Millisecond)
	defer limiter.Stop()

	requests := make(chan int, 5)
	for i := 1; i <= 5; i++ {
		requests <- i
	}
	close(requests)

	fmt.Println("  Processing requests with rate limiting...")
	for req := range requests {
		<-limiter.C // Wait for rate limiter
		fmt.Printf("  Processing request %d at %s\n", req, time.Now().Format("15:04:05.000"))
	}
	fmt.Println()
}

// Example 11: Signal handling for clean exits
func example11SignalHandling() {
	fmt.Println("--- Example 11: Signal Handling ---")
	fmt.Println("  (Simulated - press Ctrl+C in real scenario)")

	// Create context that cancels on interrupt signal
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Simulate work
	done := make(chan bool)
	go func() {
		fmt.Println("  Worker: Running... (will stop after 2 seconds)")
		time.Sleep(2 * time.Second)
		done <- true
	}()

	select {
	case <-ctx.Done():
		fmt.Println("  Received interrupt signal, shutting down...")
		stop()
	case <-done:
		fmt.Println("  Worker: Completed normally")
	}

	fmt.Println("  Cleanup completed\n")
}

/*
KEY PATTERNS DEMONSTRATED:

1. Basic Goroutines
   - Concurrent execution with 'go' keyword
   - Non-blocking parallel tasks

2. WaitGroup
   - Synchronization primitive
   - Wait for multiple goroutines to complete

3. Channels
   - Communication between goroutines
   - Unbuffered vs buffered channels
   - Channel closing and range

4. Worker Pool
   - Fixed number of workers processing jobs
   - Job distribution and result collection

5. Fan-Out Fan-In
   - Multiple workers process same input (fan-out)
   - Combine results from multiple workers (fan-in)

6. Pipeline
   - Chain of processing stages
   - Each stage is a goroutine

7. Graceful Shutdown
   - Context-based cancellation
   - Clean resource cleanup

8. Retry Logic
   - Automatic retry with backoff
   - Error handling

9. Rate Limiting
   - Control request frequency
   - Prevent resource exhaustion

10. Signal Handling
    - OS signal interception
    - Graceful application shutdown

BEST PRACTICES:
- Always close channels when done sending
- Use defer for cleanup (wg.Done(), close(), etc.)
- Pass channels as parameters, not through closures
- Use context for cancellation
- Avoid goroutine leaks
- Handle panics in goroutines
*/
