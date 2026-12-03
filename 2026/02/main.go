// Advent Of Code 2026 - Puzzle 2
// https://adventofcode.com/2026/day/2
// Tom Dalby - https://github.com/thomasjackdalby
// Date: 2026/12/01 19:30

package main

import (
	"fmt"
	"os"
	"strings"
)

var COLOURS = "roygbv"

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: program <filePath>")
		return
	}

	filePath := os.Args[1]
	data, _ := os.ReadFile(filePath)
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	content = strings.TrimSuffix(content, "\n")

	part1 := part1(content)
	part2 := part2(content)

	fmt.Printf("part 1 %d\n", part1)
	fmt.Printf("part 2 %d\n", part2)
}

func part1(content string) int {
	index := 0
	for _, command := range content {
		if rune(COLOURS[index%len(COLOURS)]) == command {
			index = index + 1
		}
		for rune(COLOURS[index%len(COLOURS)]) != command {
			index = index + 1
		}
	}
	return index
}

func next(colour rune, index int) int {
	if rune(COLOURS[index%len(COLOURS)]) == colour {
		index += 1
	}
	for rune(COLOURS[index%len(COLOURS)]) != colour {
		index += 1
	}
	return index
}

func part2(content string) int {
	commands := make(map[rune]int)
	numberOfCommands := len(content)
	for _, command := range content {
		commands[rune(command)] += 1
	}

	var index int
	for numberOfCommands > 0 {
		var maxNextIndex int
		var maxCommand rune
		for command, amount := range commands {
			if amount <= 0 {
				continue
			}

			nextIndex := next(command, index)
			if nextIndex > maxNextIndex {
				maxNextIndex = nextIndex
				maxCommand = command
			}
		}

		index = maxNextIndex
		commands[maxCommand] -= 1
		numberOfCommands -= 1
	}

	return index
}
