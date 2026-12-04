package main

import (
	"2026/tools"
	"fmt"
	"math"
	"strconv"
)

func main() {
	tools.Run(1, tools.Lines, part1, part2)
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
