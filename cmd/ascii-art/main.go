package main

import (
	"fmt"
	"os"
	"strings"

	"ascii-art/pkg"
)

func main() {
	file, err := os.ReadFile("../../pkg/standard.txt")
	if err != nil {
		fmt.Println("Couldn't read file!")
		os.Exit(1)
		return
	}
	tolines := strings.Split(string(file), "\n")

	input0 := os.Args
	if len(input0) != 2 {
		fmt.Println("Usage: <go run program> <input>")
		os.Exit(1)
		return
	}
	input := os.Args[1]
	if input == "" {
		return
	}
	if input == "\\n" {
		fmt.Println()
		return
	}

	words := pkg.Parsenewline(input)
	for i := 0; i < len(words); i++ {
		pkg.Ascii_art(words[i], tolines)
	}
}
