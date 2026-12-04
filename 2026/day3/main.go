package main

import (
	"2026/tools"
)

func main() {
	tools.Run(3, tools.Lines, part1, part2)
}

func part1(lines []string) int {
	result := 0
	for i, line := range lines {
		tools.Dw("line", "i", i, "text", line)
	}
	return result
}

func part2(lines []string) int {
	result := 0
	for i, line := range lines {
		tools.Dw("line", "i", i, "text", line)
	}
	return result
}
