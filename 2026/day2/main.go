package main

import (
	"2026/tools"
	"flag"
	"fmt"
	"math"
	"strings"
)

const day = 2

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
	// The map keys in part1 are uppercase but the input is lowercase.
	chars := tools.Chars(lines)
	for i, c := range chars {
		chars[i] = strings.ToUpper(c)
	}

	if *part == 1 {
		fmt.Println(part1(chars))
	} else {
		fmt.Println(part2(chars))
	}
}

func part1(lines []string) int {
	result := 0

	maps := map[string]int{
		"R": 0,
		"O": 1,
		"Y": 2,
		"G": 3,
		"B": 4,
		"V": 5,
	}
	last := "R"

	for _, line := range lines {
		tools.D("line", line)

		lastInt, _ := maps[last]
		lineInt, _ := maps[line]

		added := math.MinInt

		tools.D("last :", lastInt)
		tools.D("line :", lineInt)

		if lastInt < lineInt {
			added = lineInt - lastInt
		} else if lastInt == lineInt {
			added = len(maps)
		} else if lastInt > lineInt {
			added = len(maps) - lastInt + lineInt
		}

		result += added
		tools.D("added :", added)
		tools.D("result :", result)

		last = line
	}

	tools.D("final result :", result)

	return result
}

func part2(lines []string) int {
	result := 0

	colours := map[string]int{"R": 0, "O": 1, "Y": 2, "G": 3, "B": 4, "V": 5}

	var counts [6]int
	left := 0
	for _, line := range lines {
		c, ok := colours[line]
		if !ok {
			continue
		}
		counts[c]++
		left++
	}

	pos := 0
	for left > 0 {
		for k := 0; k < 6; k++ {
			c := (pos - k + 6) % 6
			if counts[c] == 0 {
				continue
			}
			result += 6 - k
			result += (counts[c] - 1) * 6
			left -= counts[c]
			counts[c] = 0
			pos = c
			break
		}
	}

	return result
}
