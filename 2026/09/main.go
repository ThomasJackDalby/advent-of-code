// Advent Of Code 2026 - Puzzle 9
// https://adventofcode.com/2026/day/9
// Tom Dalby - https://github.com/thomasjackdalby
// Date: 2026-12-09 07:25:36.722793

package main

import (
	"fmt"
	"os"
	"strings"
)

const (
	BrokenTrace    byte = '.'
	RightDownTrace      = 'F'
	LeftDownTrace       = '7'
	RightUpTrace        = 'L'
	LeftUpTrace         = 'J'
	Blocked             = '#'
)

type Position struct {
	x int
	y int
}

func main() {
	filePath := os.Args[1]
	lines := load(filePath)

	for _, line := range lines {
		fmt.Printf("[%s]\n", line)
	}

	part1 := part1(lines)
	part2 := part2(lines)

	fmt.Printf("part 1 %d\n", part1)
	fmt.Printf("part 2 %d\n", part2)
}

func load(filePath string) []string {
	data, _ := os.ReadFile(filePath)
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	content = strings.TrimSuffix(content, "\n")
	lines := strings.Split(content, "\n")
	return lines
}

func next(queue map[Position]struct{}) Position {
	for key, _ := range queue {
		return key
	}
	return Position{} // error case
}

func part1(lines []string) int {
	queue := make(map[Position]struct{})
	// add all broken traces to the queue
	for y, line := range lines {
		for x, tile := range line {
			if tile == BrokenTrace {
				queue[Position{x: x, y: y}] = struct{}{}
			}
		}
	}

	fmt.Printf("Found %d broken traces.\n", len(queue))

	for len(queue) > 0 {
		p := next(queue)

		// check if only two connections possible
		// 2 connections
		// 1 connection 2 blockages
		// 0 connection 2 blockages
		// only set the position if possible
		left := false
		if p.x > 0 {
			leftTile := lines[p.y][p.x-1]
			if leftTile == BrokenTrace || leftTile == RightDownTrace || leftTile == RightUpTrace {
				left = true
			}
		}

		delete(queue, p)
	}

	return -1
}

func part2(lines []string) int {
	return -1
}
