# File Line Reader - Go Learning Project

[![Go Version](https://img.shields.io/badge/Go-1.16+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![GitHub](https://img.shields.io/badge/GitHub-gomathishankar37-181717?style=flat&logo=github)](https://github.com/gomathishankar37)

## 📚 Project Overview

A simple command-line application to read text files line-by-line and display each line with its line number. This project is designed to help you learn fundamental Go concepts including file I/O, error handling, loops, and resource management.

## 🎯 Learning Objectives

By completing this project, you will understand:

- **File I/O Operations**: How to open and read files in Go
- **Error Handling**: Proper error checking and handling patterns
- **Resource Management**: Using `defer` to ensure files are properly closed
- **Buffered Reading**: Using `bufio.Scanner` for efficient line-by-line reading
- **Loops**: Implementing `for` loops for iteration
- **Command-line Arguments**: Accepting user input via command-line

## 🔧 Core Go Concepts Covered

### 1. `os.Open`
- Opens a file for reading
- Returns a file pointer and an error
- Used to access file system resources

### 2. `defer`
- Schedules a function call to be executed when the surrounding function returns
- Ensures resources (like open files) are properly cleaned up
- Executes in LIFO (Last In, First Out) order

### 3. `bufio.Scanner`
- Provides a convenient interface for reading data
- Reads line-by-line efficiently
- Built-in tokenization (splitting by lines)

### 4. `for` Loop
- Iterating through lines of a file
- Conditional loops with boolean expressions
- Infinite loops with break conditions

### 5. Error Handling
- Checking errors after operations that can fail
- Returning errors from functions
- Proper error messages for debugging

## 📋 Requirements

### Functional Requirements

1. **Accept File Path**
   - Program should accept a file path as a command-line argument
   - Display usage message if no file path is provided

2. **Read File Line-by-Line**
   - Open the specified file
   - Read content line-by-line (not all at once)
   - Handle large files efficiently

3. **Display Output**
   - Print each line with its line number
   - Format: `Line X: <content>`
   - Line numbers should start from 1

4. **Error Handling**
   - Handle file not found errors
   - Handle file permission errors
   - Handle reading errors
   - Display clear error messages to the user

5. **Resource Management**
   - Properly close file after reading
   - Use `defer` to ensure cleanup happens

### Non-Functional Requirements

- Clean, readable code with comments
- Proper Go formatting (use `go fmt`)
- No external dependencies (use standard library only)
- Cross-platform compatibility (Windows, macOS, Linux)

## 🏗️ Project Structure

```
file_reader_go/
├── README.md           # Project documentation
├── main.go             # CLI entry point
├── reader.go           # Core file reading logic
├── main_test.go        # Integration tests
├── reader_test.go      # Unit tests
├── sample.txt          # Sample test file
├── Makefile            # Build automation
├── go.mod              # Go module definition
├── LICENSE             # MIT License
├── CONTRIBUTING.md     # Contribution guidelines
└── .gitignore          # Git ignore rules
```

## 💻 Technical Specifications

### Input
- Command-line argument: file path (string)
- Example: `./filereader sample.txt`

### Output Format
```
Line 1: First line of the file
Line 2: Second line of the file
Line 3: Third line of the file
...
```

### Error Cases to Handle
1. No file path provided → Show usage message
2. File does not exist → "Error: file not found"
3. Permission denied → "Error: permission denied"
4. Error during reading → Display specific error

## 🚀 Getting Started

### Prerequisites
- Go 1.16 or higher installed on your system
- Basic understanding of command-line interfaces
- A text editor or IDE (VS Code recommended)

### Installation

```bash
# Clone and build
git clone https://github.com/gomathishankar37/file-line-reader.git
cd file-line-reader
make build

# Run
./filereader sample.txt

# Or run directly
make run
```

### Quick Start

```bash
# Using Makefile (recommended)
make run                    # Run with sample.txt
make run FILE=myfile.txt   # Run with custom file
make build                 # Build binary
make test                  # Run all tests
make test-debug            # Run tests with debug output
make coverage              # Generate coverage report
make clean                 # Clean build artifacts

# Direct Go commands
go run . sample.txt        # Run directly
go build -o filereader .   # Build binary
go test -v                 # Run tests
```

### Usage

```
./filereader <filename>
```

**Example Output:**
```
1. Hello, Go!
2. This is line two.
3. Learning file I/O is fun.
Total number of lines: 3
```

## ⚙️ Makefile Commands

| Command | Description |
|---------|-------------|
| `make help` | Show all available commands |
| `make build` | Build the binary |
| `make run` | Run with sample.txt |
| `make run FILE=<path>` | Run with custom file |
| `make test` | Run all tests |
| `make test-debug` | Run tests with debug logging |
| `make coverage` | Generate coverage report |
| `make clean` | Remove build artifacts |
| `make fmt` | Format code |
| `make all` | Build and run |

## 📝 Implementation Overview

### Architecture
- **`main.go`**: CLI argument parsing and error handling
- **`reader.go`**: Core file reading logic using `bufio.Scanner`
- **`*_test.go`**: Comprehensive test coverage (unit + integration)

### Key Functions
```go
// Core reading logic - accepts any io.Reader
func ReadAndPrintLines(reader io.Reader) (int, error)
```

### Design Benefits
✅ Separation of concerns (CLI vs logic)  
✅ Testable with unit tests  
✅ Reusable `io.Reader` interface  
✅ 89% code coverage

## 🧪 Testing

### Run Tests
```bash
make test              # Run all tests
make test-debug        # Run with verbose debug output
make coverage          # Generate coverage report
open coverage.html     # View coverage report
```

### Test Coverage
- **Unit Tests** (`reader_test.go`): Test core logic - **89% coverage**
- **Integration Tests** (`main_test.go`): End-to-end CLI testing

### Test Cases Covered
✅ Normal file with content  
✅ Empty file  
✅ File with no read permissions  
✅ Non-existent file  
✅ No command-line arguments  
✅ Special characters (Unicode, emojis)  
✅ Files with empty lines

## 🎓 Learning Checkpoints

After completing this project, you should be able to answer:

- ✅ How do you open a file in Go?
- ✅ What does `defer` do and why is it important?
- ✅ How do you read a file line-by-line efficiently?
- ✅ What is the proper pattern for error handling in Go?
- ✅ How do you access command-line arguments?
- ✅ Why use `bufio.Scanner` instead of reading the entire file?

## 🔨 Enhancement Ideas

Once you complete the basic version, try these enhancements:

1. **Add line filtering**: Show only lines containing a specific word
2. **Add line numbering options**: Skip empty lines, start from different number
3. **Multiple files**: Accept and process multiple file paths
4. **Statistics**: Display total line count, word count
5. **Color output**: Use ANSI colors to highlight line numbers
6. **Reverse reading**: Read file from bottom to top
7. **Search functionality**: Highlight search terms in output

## 📚 Resources

### Official Go Documentation
- [A Tour of Go](https://go.dev/tour/)
- [Effective Go](https://go.dev/doc/effective_go)
- [os package](https://pkg.go.dev/os)
- [bufio package](https://pkg.go.dev/bufio)

### Tutorials
- [Go by Example - Reading Files](https://gobyexample.com/reading-files)
- [Go by Example - Defer](https://gobyexample.com/defer)

## 🤝 Best Practices

1. **Always handle errors** - Never ignore error return values
2. **Use defer for cleanup** - Ensures resources are released
3. **Keep functions small** - Each function should do one thing well
4. **Write comments** - Explain why, not what
5. **Format your code** - Run `go fmt` before committing
6. **Test edge cases** - Empty files, large files, permission issues

## 📄 License

This is a learning project. Feel free to modify and experiment!

---

**Happy Coding! 🚀**

Start with the basic implementation, test thoroughly, and then add enhancements. Remember: learning is a journey, not a destination!
