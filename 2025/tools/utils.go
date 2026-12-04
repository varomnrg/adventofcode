package tools

import (
	"bufio"
	"fmt"
	"os"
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

func InputScanner(day int, part int) (*bufio.Scanner, func()) {
	path := fmt.Sprintf("day%d/part%d.txt", day, part)
	f, _ := os.Open(path)
	return bufio.NewScanner(f), func() { f.Close() }
}
