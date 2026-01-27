package main

import (
	"fmt"
	"os"
	"strings"

	"ascii-art/pkg"
)

func main() {
	input0 := os.Args
	format := "standard"
	delimeter := "\n"
	input := os.Args[1]

	if len(input0) != 2 {
		if len(input0) != 3 {
			fmt.Println("Usage: <go run program> [-s| -t] <input>")
			os.Exit(1)
			return
		}
		flag := os.Args[1]
		input = os.Args[2]

		switch flag {
		case "-s":
			format = "shadow"
		case "-t":
			format = "thinkertoy"
			delimeter = "\r\n"
		default:
			fmt.Println("Usage: <go run program> [-s| -t] <input>")
			os.Exit(1)
			return
		}
	}

	if input == "" {
		return
	}
	if input == "\\n" {
		fmt.Println()
		return
	}
	path := "../../pkg/" + format + ".txt"

	file, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("Couldn't read file!")
		os.Exit(1)
		return
	}
	tolines := strings.Split(string(file), delimeter)

	words := pkg.Parsenewline(input)

	onlynewlines := true
	for _, v := range words {
		if v != "" {
			onlynewlines = false
			break
		}
	}
	if onlynewlines {
		for i := 0; i < len(words)-1; i++ {
			fmt.Println()
		}
	} else {
		for _, word := range words {
			fmt.Print(pkg.Ascii_art(word, tolines))
		}
	}
}
