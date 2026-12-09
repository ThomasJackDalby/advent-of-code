// Advent Of Code 2026 - Puzzle 8
// https://adventofcode.com/2026/day/8
// Tom Dalby - https://github.com/thomasjackdalby
// Date: 2026/12/08 12:27

package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	filePath := os.Args[1]
	data, _ := os.ReadFile(filePath)
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	content = strings.TrimSuffix(content, "\n")
	lines := strings.Split(content, "\n")

	seed := lines[0][6:]
	start, _ := strconv.Atoi(lines[1][16:])
	length, _ := strconv.Atoi(lines[2][17:])
	start -= 1

	part1 := generate(seed, start, length)
	part2 := generate(seed, start+100000000000000, length)

	fmt.Printf("part 1=%s\n", part1)
	fmt.Printf("part 2=%s\n", part2)
}

func generate(seed string, start int, length int) string {
	password := make([]byte, length)
	for i := range length {
		password[i] = get(seed, start+i)
	}
	return string(password)
}

func get(seed string, index int) byte {
	if index < len(seed) {
		return seed[index]
	}

	offset := index - len(seed)
	chunk := 1
	for {
		if offset < chunk {
			nextIndex := 2*chunk - offset - 2
			return get(seed, nextIndex)
		}
		offset -= chunk
		chunk++
	}
}
