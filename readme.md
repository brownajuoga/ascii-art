
# Usage

# Default usage with standard font
go run . "Hello World"

# With different fonts
go run . -s "Hello"    # Shadow font
go run . -t "World"    # Thinkertoy font


# Features
Convert text to ASCII art
Support for three font styles: standard, shadow, thinkertoy
Handles newlines (\n) in input
Command-line flag support for font selection

Font Options
-s : Shadow font

-t : Thinkertoy font

(default) : Standard font

# Run tests:
go test ./pkg


# Project Structure
ascii-art/
├── cmd/ascii-art/main.go    # entry point
├── pkg/
│   ├── ascii-art.go         # ASCII conversion logic
│   ├── ascii-art_test.go    # Unit tests
│   └── *.txt                # Font files
└── go.mod