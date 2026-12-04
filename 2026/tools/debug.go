package tools

import "fmt"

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
