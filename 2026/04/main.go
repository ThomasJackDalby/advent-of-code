// Advent Of Code 2026 - Puzzle 4
// https://adventofcode.com/2026/day/4
// Tom Dalby - https://github.com/thomasjackdalby
// Date: 2026/12/04 06:08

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
	part2 := part2(content)

	fmt.Printf("part 1 %d\n", part1)
	fmt.Printf("part 2 %d\n", part2)
}

func check(barcode string, length int) bool {
	instructions := make([]rune, length)
	for i, colour := range barcode {
		instruction := instructions[i%length]
		if colour == '?' {
			continue
		}
		if instruction != rune(0) && instruction != colour {
			return false
		}
		instructions[i%length] = colour
	}
	return true
}

func find(barcode string) int {
	for i := range len(barcode) {
		if check(barcode, i+1) {
			return i + 1
		}
	}
	panic("not found")
}

func part1(lines []string) int {
	var total int
	for _, barcode := range lines {
		total += find(barcode)
	}
	return total
}

func part2(content string) int {
	barcode := strings.ReplaceAll(content, "\n", "")
	return find(barcode)
}
