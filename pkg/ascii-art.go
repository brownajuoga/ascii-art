// Package pkg
package pkg

import (
	"fmt"
	"strings"
)

func Ascii_art(word string, filecontent []string) {
	if word == "" {
		fmt.Println()
		return
	}

	for i := 0; i < 8; i++ {
		for _, v := range word {
			fmt.Print(filecontent[((int(v)-32)*9)+1+i])
		}
		fmt.Println()
	}
}

func Parsenewline(input string) []string {
	words := strings.Split(input, "\\n")
	return words
}
