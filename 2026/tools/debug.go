package tools

import "fmt"

var debug = true

// SetDebug turns D and Df on or off; Run calls it with the -debug flag.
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
