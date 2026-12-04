package tools

import (
	"strings"
	"unicode"
)

// Lines splits raw input into lines, dropping trailing newlines and CRLF endings.
func Lines(raw string) []string {
	raw = strings.TrimRight(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	if raw == "" {
		return nil
	}
	return strings.Split(raw, "\n")
}

// Chars splits raw input into one-character strings, skipping all whitespace.
func Chars(raw string) []string {
	var chars []string
	for _, r := range raw {
		if !unicode.IsSpace(r) {
			chars = append(chars, string(r))
		}
	}
	return chars
}
