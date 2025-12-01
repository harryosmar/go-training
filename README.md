# Go Training for Beginners 🚀

Welcome to Go Training! This repository is designed to help beginners learn Go programming from scratch with clear, easy-to-follow examples.

## 📋 Table of Contents

- [Installation](#installation)
- [Getting Started](#getting-started)
- [Examples Menu](#examples-menu)
- [How to Use This Guide](#how-to-use-this-guide)
- [Additional Resources](#additional-resources)

## 🔧 Installation

### Step 1: Install Go

#### macOS
```bash
# Using Homebrew
brew install go

# Or download from official website
# Visit: https://go.dev/dl/
```

#### Linux
```bash
# Download and install
wget https://go.dev/dl/go1.21.5.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.5.linux-amd64.tar.gz

# Add to PATH (add to ~/.bashrc or ~/.zshrc)
export PATH=$PATH:/usr/local/go/bin
```

#### Windows
1. Download the installer from [https://go.dev/dl/](https://go.dev/dl/)
2. Run the MSI installer
3. Follow the installation wizard

### Step 2: Verify Installation

```bash
go version
```

You should see output like: `go version go1.21.5 darwin/amd64`

### Step 3: Set Up Your Workspace

```bash
# Check your GOPATH
go env GOPATH

# Create a workspace directory (if needed)
mkdir -p ~/go/src
```

## 🚀 Getting Started

### Running Your First Program

1. Navigate to any example folder
2. Run the program:
   ```bash
   go run main.go
   ```

3. Build an executable:
   ```bash
   go build main.go
   ./main
   ```

## 📚 Examples Menu

### Basic Concepts

1. **[example1-hello-world](./example1-hello-world/)** - Your First Go Program
   - Basic program structure
   - Package declaration
   - Import statements
   - Main function
   - Print to console

2. **[example2-variables-types](./example2-variables-types/)** - Variables and Data Types
   - Variable declaration
   - Basic data types (int, string, bool, float)
   - Type inference
   - Constants
   - Zero values

3. **[example3-control-flow](./example3-control-flow/)** - Control Flow
   - If/else statements
   - Switch statements
   - For loops
   - Break and continue

4. **[example4-functions](./example4-functions/)** - Functions
   - Function declaration
   - Parameters and return values
   - Multiple return values
   - Named return values
   - Variadic functions

5. **[example5-arrays-slices](./example5-arrays-slices/)** - Arrays and Slices
   - Array declaration and usage
   - Slice basics
   - Slice operations (append, copy)
   - Slice iteration

6. **[example6-maps](./example6-maps/)** - Maps (Hash Tables)
   - Map declaration
   - Adding and retrieving values
   - Checking key existence
   - Iterating over maps
   - Deleting keys

7. **[example7-structs](./example7-structs/)** - Structs
   - Struct definition
   - Creating struct instances
   - Struct fields
   - Struct methods
   - Embedded structs

8. **[example8-pointers](./example8-pointers/)** - Pointers
   - Pointer basics
   - Address operator (&)
   - Dereference operator (*)
   - Pointers with functions
   - Pointers with structs

### Advanced Concepts

9. **[example9-context](./example9-context/)** - Context Package
   - What is context and why it matters
   - Context cancellation
   - Context with timeout
   - Context with deadline
   - Passing values through context
   - Real-world use cases (HTTP, database, goroutines)
   - Best practices and patterns

10. **[example10-clean-architecture](./example10-clean-architecture/)** - Clean Architecture
   - Production-ready REST API
   - Entity, DTO, Repository, UseCase, Handler layers
   - Dependency injection
   - Interface-based design
   - Unit testing with mocks
   - Idiomatic Go patterns

11. **[example11-goroutines](./example11-goroutines/)** - Advanced Goroutines & Concurrency
   - Goroutines and concurrent execution
   - WaitGroup synchronization
   - Channels (buffered vs unbuffered)
   - Worker Pool pattern
   - Fan-Out Fan-In pattern
   - Pipeline pattern
   - Graceful shutdown
   - Retry logic and rate limiting
   - Reference: [go-routine-patterns](https://github.com/harryosmar/go-routine-patterns)

## 📖 How to Use This Guide

1. **Start from example1** and work your way through sequentially
2. **Read the README** in each example folder for detailed explanations
3. **Run the code** to see it in action
4. **Modify the code** to experiment and learn
5. **Complete the exercises** (if provided) to reinforce learning

### Tips for Learning

- 💡 **Type the code yourself** instead of copy-pasting
- 🔍 **Experiment** by changing values and seeing what happens
- 📝 **Take notes** on concepts that are new to you
- 🐛 **Debug errors** - they're great learning opportunities
- 🔄 **Review** previous examples if you get stuck

## 🎯 Learning Path

```
Start Here
    ↓
example1: Hello World (Basics)
    ↓
example2: Variables & Types (Data)
    ↓
example3: Control Flow (Logic)
    ↓
example4: Functions (Organization)
    ↓
example5: Arrays & Slices (Collections)
    ↓
example6: Maps (Key-Value Storage)
    ↓
example7: Structs (Custom Types)
    ↓
example8: Pointers (Memory)
    ↓
example9: Context (Cancellation & Timeouts)
    ↓
example10: Clean Architecture (Production Patterns)
    ↓
example11: Goroutines (Concurrency Patterns)
    ↓
Keep Learning! 🎓
```

## 📚 Additional Resources

### Official Documentation
- [Go Official Website](https://go.dev/)
- [Go Documentation](https://go.dev/doc/)
- [Go Tour](https://go.dev/tour/) - Interactive tutorial
- [Effective Go](https://go.dev/doc/effective_go) - Best practices

### Community
- [Go Forum](https://forum.golangbridge.org/)
- [Go Subreddit](https://www.reddit.com/r/golang/)
- [Go Discord](https://discord.gg/golang)

### Practice
- [Go by Example](https://gobyexample.com/)
- [Exercism Go Track](https://exercism.org/tracks/go)
- [LeetCode](https://leetcode.com/) - Practice algorithms

## 🤝 Contributing

Found a bug or have a suggestion? Feel free to open an issue or submit a pull request!

## 📄 License

This project is open source and available for educational purposes.

---

**Happy Learning! 🎉**

Remember: Everyone starts as a beginner. Take your time, practice regularly, and don't be afraid to make mistakes!
