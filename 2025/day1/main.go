package main

import (
	"2025/tools"
	"fmt"
	"log"
	"strconv"
)

func main() {
	debug := true
	day := 1
	part := 1

	tools.SetDebug(debug)
	scanner, done := tools.InputScanner(day, part)
	defer done()

	dial := 50
	count := 0

	for scanner.Scan() {

		text := scanner.Text()

		prefix := text[0]
		num, err := strconv.Atoi(text[1:])
		if err != nil {
			log.Fatalf("Failed to parse number: %v", err)
		}

		// PART 1
		// if prefix == 'L' {
		// 	num *= -1
		// }

		// dial = dial + num

		// if dial < 0 {
		// 	dial *= -1
		// 	dial = 100 - (dial % 100)
		// }

		// if dial >= 100 {
		// 	dial = dial % 100
		// }

		// if dial == 0 {
		// 	count++
		// }

		// PART 2
		if prefix == 'R' {
			first := (100 - dial) % 100
			if first == 0 {
				first = 100
			}
			if num >= first {
				count += 1 + (num-first)/100
			}

			dial = (dial + num) % 100
		} else {
			first := dial
			if first == 0 {
				first = 100
			}
			if num >= first {
				count += 1 + (num-first)/100
			}

			dial = (dial - num) % 100
			if dial < 0 {
				dial += 100
			}
		}

		tools.D("input", text, "dial=", dial, "count=", count)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Println(count)
}
