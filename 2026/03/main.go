// Advent Of Code 2026 - Puzzle 3
// https://adventofcode.com/2026/day/3
// Tom Dalby - https://github.com/thomasjackdalby
// Date: 2026/12/03 08:18

package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	filePath := os.Args[1]
	data, _ := os.ReadFile(filePath)
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	content = strings.TrimSuffix(content, "\n")
	lines := strings.Split(content, "\n")

	part1 := part1(lines)
	part2 := part2(lines)

	fmt.Printf("part 1 %d\n", part1)
	fmt.Printf("part 2 %d\n", part2)
}

func part1(lines []string) int {
	var numberOfSquares int
	for sy := range len(lines) - 1 {
		for sx := range len(lines[0]) - 1 {
			if lines[sy][sx] != '#' {
				continue
			}

			maxX := len(lines[sy]) - sx - 1
			maxY := len(lines) - sy - 1
			maxV := min(maxX, maxY)

			for dx := range maxV {
				ex := sx + dx + 1
				ey := sy + dx + 1

				if lines[sy][ex] != '#' || lines[ey][sx] != '#' || lines[ey][ex] != '#' {
					continue
				}

				numberOfSquares += 1
			}
		}
	}
	return numberOfSquares
}

func part2(lines []string) int {

	return -1
}
