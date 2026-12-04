package main

import (
	"2025/tools"
	"log"
)

func main() {
	debug := true
	day := 1
	part := 1

	tools.SetDebug(debug)
	scanner, done := tools.InputScanner(day, part)
	defer done()

	for scanner.Scan() {

		text := scanner.Text()

		tools.D("input", text)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}
