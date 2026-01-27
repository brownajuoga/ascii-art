package pkg

import (
	"os"
	"strings"
	"testing"
)

func TestAscii_art(t *testing.T) {
	file, err := os.ReadFile("./standard.txt")
	if err != nil {
		t.Error(err.Error())
		return
	}
	tolines := strings.Split(string(file), "\n")

	got := Ascii_art("Hello", tolines)
	want := ` _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  
                                
                                
`
	if got != want {
		t.Errorf("Ascii_art(hello, tolines) failed.\nExpected:\n%s\ngot\n%s", want, got)
	}
}

func TestParsenewline(t *testing.T) {
	result := Parsenewline("Hello\\nWorld")
	expected := []string{"Hello", "World"}

	if result[0] != expected[0] || result[1] != expected[1] {
		t.Errorf("Parsenewline('Hello\\nWorld', tolines) failed. Expected: %v\ngot: %s", expected, result)
	}
}
