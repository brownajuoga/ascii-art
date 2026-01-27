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

if strings.TrimSpace(got) != strings.TrimSpace(want) {
			t.Errorf("Ascii_art(Hello) failed.\nExpected:\n%s\nGot:\n%s", want, got)
	}
}

func TestParsenewline(t *testing.T) {
	input := "Hello\\nWorld"
	expected := []string{"Hello", "World"}

	result := Parsenewline(input)

	if len(result) != len(expected) {
		t.Fatalf("expected %d words, got %d", len(expected), len(result))
	}

	for i := range expected {
		if result[i] != expected[i] {
			t.Errorf("expected %q, got %q", expected[i], result[i])
		}
	}
}

