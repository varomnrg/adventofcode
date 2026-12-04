package main

import (
	"2026/tools"
	"flag"
	"fmt"
	"math"
	"strconv"
)

const day = 1

func main() {
	part := flag.Int("part", 1, "puzzle part (1 or 2)")
	input := flag.String("input", "input.txt", "input file inside the day folder (.txt optional)")
	example := flag.Bool("example", false, "shorthand for -input example.txt")
	debug := flag.Bool("debug", false, "print debug output")
	flag.Parse()

	if *example {
		*input = "example.txt"
	}

	tools.SetDebug(*debug)
	lines := tools.Lines(day, *input)

	if *part == 1 {
		fmt.Println(part1(lines))
	} else {
		fmt.Println(part2(lines))
	}
}

func part1(lines []string) int {
	counts := make(map[int]int)

	for _, line := range lines {
		tools.D("line", line)

		nums, err := strconv.Atoi(line)
		if err != nil {
			fmt.Println("failed to parse")
			continue
		}
		counts[nums]++
	}

	var one, two, three int
	var idone, idtwo, idthree int

	for id, c := range counts {
		if c > one {
			three = two
			idthree = idtwo
			two = one
			idtwo = idone
			one = c
			idone = id
		} else if c > two {
			three = two
			idthree = idtwo
			two = c
			idtwo = id
		} else if c > three {
			three = c
			idthree = id
		}
	}

	return idone * idtwo * idthree
}

func part2(lines []string) int {
	counts := make(map[int]int)

	for _, line := range lines {
		tools.D("line", line)
		fmt.Printf("%s - %s\n", "test:", line)
		nums, err := strconv.Atoi(line)
		if err != nil {
			fmt.Println("failed to parse")
			continue
		}
		counts[nums]++
	}

	var one, two, three int = math.MaxInt - 2, math.MaxInt - 1, math.MaxInt
	var idone, idtwo, idthree int

	for id, c := range counts {
		if c < one {
			three = two
			idthree = idtwo
			two = one
			idtwo = idone
			one = c
			idone = id
		} else if c < two {
			three = two
			idthree = idtwo
			two = c
			idtwo = id
		} else if c < three {
			three = c
			idthree = id
		}
	}

	return idone * idtwo * idthree
}
