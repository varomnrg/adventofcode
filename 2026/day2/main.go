package main

import (
	"2026/tools"
	"math"
	"strings"
)

func main() {
	tools.Run(2, parse, part1, part2,
		tools.WithPartInput(1, "input1"),
		tools.WithPartInput(2, "input2"),
	)
}

// part1 and part2 key their colour maps by uppercase letters; the input is lowercase.
func parse(raw string) []string {
	return tools.Map(tools.Chars(raw), strings.ToUpper)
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
