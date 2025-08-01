# JSON Pretty Printer

A simple command-line tool written in Go to format and prettify JSON data.

## Features

- Pretty-print JSON with customizable indentation
- Read from files or stdin
- Write to files or stdout
- Fast and lightweight
- Simple command-line interface

## Installation

```bash
git clone <your-repo-url>
cd jsonpretty
go build
```

## Usage

### Basic Usage

```bash
# Pretty-print JSON from stdin
echo '{"name":"John","age":30}' | ./jsonpretty

# Pretty-print JSON from a file
./jsonpretty -input data.json

# Save pretty-printed JSON to a file
./jsonpretty -input data.json -output pretty.json

# Custom indentation
./jsonpretty -input data.json -indent 4
```

### Command-line Options

- `-input <file>`: Input JSON file (reads from stdin if not provided)
- `-output <file>`: Output file (writes to stdout if not provided)  
- `-indent <number>`: Number of spaces for indentation (default: 2)

## Examples

### Basic formatting
```bash
echo '{"users":[{"id":1,"name":"Alice"},{"id":2,"name":"Bob"}]}' | ./jsonpretty
```

Output:
```json
{
  "users": [
    {
      "id": 1,
      "name": "Alice"
    },
    {
      "id": 2,
      "name": "Bob"
    }
  ]
}
```

### File processing
```bash
./jsonpretty -input config.json -output config-pretty.json
```

## Building

```bash
# Build for current platform
go build

# Build for different platforms
GOOS=linux GOARCH=amd64 go build -o jsonpretty-linux
GOOS=windows GOARCH=amd64 go build -o jsonpretty.exe
GOOS=darwin GOARCH=amd64 go build -o jsonpretty-mac
```

## Testing

```bash
go test
```
