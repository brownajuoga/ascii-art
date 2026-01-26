package main

import (
	"fmt"
	"os"
)

func main() {
	file, err := os.ReadFile("../../pkg/standard.txt")
	if err != nil {
		fmt.Println("Couldn't read file!")
		os.Exit(1)
		return
	}
}
