package tools

import (
	"fmt"
	"strconv"
	"strings"
)

var debug = true

// SetDebug turns D, Df and Dw on or off; Run calls it with the -debug flag.
func SetDebug(newDebug bool) {
	debug = newDebug
}

// D prints like fmt.Println, but only when -debug is set.
func D(a ...any) {
	if debug {
		fmt.Println(a...)
	}
}

// Df prints like fmt.Printf, but only when -debug is set; add your own \n.
func Df(format string, a ...any) {
	if debug {
		fmt.Printf(format, a...)
	}
}

// Dw prints zap-style key/value pairs when -debug is set: Dw("step", "last", 3, "added", 5) -> step last=3 added=5.
func Dw(msg string, keysAndValues ...any) {
	if debug {
		fmt.Println(formatKV(msg, keysAndValues))
	}
}

// formatKV renders msg followed by key=value pairs; a trailing key with no value prints as key=<missing>.
func formatKV(msg string, kv []any) string {
	var b strings.Builder
	b.WriteString(msg)
	for i := 0; i < len(kv); i += 2 {
		value := "<missing>"
		if i+1 < len(kv) {
			value = quoteIfNeeded(fmt.Sprint(kv[i+1]))
		}
		fmt.Fprintf(&b, " %v=%s", kv[i], value)
	}
	return b.String()
}

// quoteIfNeeded keeps each pair readable as one token when the value is empty or has spaces.
func quoteIfNeeded(s string) string {
	if s == "" || strings.ContainsAny(s, " \t\n\"=") {
		return strconv.Quote(s)
	}
	return s
}
