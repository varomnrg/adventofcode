package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

var debug = true

func SetDebug(newDebug bool) {
	debug = newDebug
}

func D(a ...any) {
	if debug {
		fmt.Println(a...)
	}
}

func Df(format string, a ...any) {
	if debug {
		fmt.Printf(format, a...)
	}
}

// Chars flattens lines into one-character strings, skipping whitespace.
func Chars(lines []string) []string {
	var chars []string
	for _, line := range lines {
		for _, r := range line {
			if !unicode.IsSpace(r) {
				chars = append(chars, string(r))
			}
		}
	}
	return chars
}

// Lines reads dayN/<name> relative to the 2026 module root; ".txt" is added if name has no extension.
func Lines(day int, name string) []string {
	if filepath.Ext(name) == "" {
		name += ".txt"
	}
	path := filepath.Join(fmt.Sprintf("day%d", day), name)
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read %s: %v\n", path, err)
		os.Exit(1)
	}
	return strings.Split(strings.TrimRight(string(data), "\n"), "\n")
}
