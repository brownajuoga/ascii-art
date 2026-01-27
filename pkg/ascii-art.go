// Package pkg
package pkg

import (
	"strings"
)

func Ascii_art(word string, filecontent []string) string {
	var lines strings.Builder
	if word == "" {
		return "\n"
	}

	for i := range 8 {
		for _, v := range word {
			lines.WriteString((filecontent[((int(v)-32)*9)+1+i]))
		}
		lines.WriteString("\n")
	}
	return lines.String()
}

func Parsenewline(input string) []string {
	words := strings.Split(input, "\\n")
	return words
}
