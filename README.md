# Go Learning Series

Small Go programs for learning the language from the command line. Each directory focuses on one language feature or standard-library package. The examples are intentionally short so they can be read, modified, and run independently.

## Requirements

- Go 1.26.5 or a compatible newer Go release
- A terminal
- VS Code with the official Go extension (recommended)

Verify the installation:

```bash
go version
```

## Getting Started

Clone the repository and enter the project directory:

```bash
git clone https://github.com/anand-gec/Golang-Code-All.git
cd Golang_Series
```

Run the root example:

```bash
go run .
```

Most lessons can be run from the repository root with:

```bash
go run ./<directory>
```

For example:

```bash
go run ./condition
go run ./json
go run ./webreq
```

The `calcu` example imports the reusable code in `function`, so run `calcu` rather than `function`:

```bash
go run ./calcu
```

## Lessons

| Directory | Topic |
| --- | --- |
| `calcu` | Console arithmetic using functions |
| `channels` | Basic channel communication and synchronization |
| `concerency` | Goroutines, channels, and `WaitGroup` concepts |
| `condition` | `if`, `else if`, and logical operators |
| `crud` | Placeholder for future CRUD practice |
| `data-conv` | Numeric and string conversion with `strconv` |
| `defer` | Deferred function execution |
| `errorhnd` | Returning and handling errors |
| `file` | Creating, writing, opening, and reading files |
| `forrange` | `for` loops and `range` iteration |
| `function` | Function definitions, return values, and named returns |
| `gorutins` | Starting goroutines and observing concurrent work |
| `json` | JSON marshaling and unmarshaling |
| `maps` | Map creation, lookup, update, deletion, and iteration |
| `myutil` | Shared `PrintMessage` utility package |
| `pointer` | Pointers, dereferencing, and mutation |
| `Practice` | Structs and nested struct values |
| `print` | Formatted console output |
| `slice` | Slice length, capacity, append, and deletion |
| `string` | Splitting, counting, trimming, and joining strings |
| `struct` | Struct declarations and nested data |
| `switch` | Basic `switch` statements |
| `sync_wtgr` | Coordinating workers with `sync.WaitGroup` |
| `time` | Formatting, parsing, and date arithmetic |
| `url` | Parsing and modifying URLs |
| `userinput` | Reading interactive input with `bufio` |
| `webreq` | Making an HTTP GET request and reading its response |

## Nested Modules

`print` and `userinput` contain their own `go.mod` files. Run them from their respective directories:

```bash
cd print
go run .

cd ../userinput
go run .
```

`userinput` waits for input in the terminal. The `calcu` example also expects interactive input, and `webreq` needs network access.

## Project Layout

```text
Golang_Series/
|-- main.go
|-- go.mod
|-- calcu/
|-- channels/
|-- condition/
|-- data-conv/
|-- file/
|-- function/
|-- gorutins/
|-- json/
|-- maps/
|-- myutil/
|-- pointer/
|-- slice/
|-- string/
|-- struct/
|-- time/
|-- url/
|-- userinput/
|-- webreq/
`-- README.md
```

## Notes

- The examples use the Go standard library; there are currently no external dependencies.
- `file` writes example output to files in its directory. Check the generated files after running it.
- `crud` is currently a placeholder rather than a completed CRUD API.
- Review example URLs and configuration before sharing or deploying this code. Do not commit real credentials or private connection strings.

## Learning Goals

- Build confidence with Go syntax and core data types.
- Practice command-line programs and standard-library APIs.
- Understand functions, errors, files, JSON, URLs, and HTTP requests.
- Learn the basics of goroutines, channels, and synchronization.
- Progress toward larger backend applications through focused examples.

## Author

Anand Kumar

- GitHub: <https://github.com/anand-gec>
