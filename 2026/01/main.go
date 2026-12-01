package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func keys(scores map[int]int) []int {
	keys := make([]int, 0, len(scores))
	for key, _ := range scores {
		keys = append(keys, key)
	}
	return keys
}

func main() {
	data, _ := os.ReadFile("input.txt")

	// read input contents
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	content = strings.TrimSuffix(content, "\n")
	lines := strings.Split(content, "\n")

	// sum occurances of ids
	scores := make(map[int]int)
	for _, line := range lines {
		n, _ := strconv.Atoi(line)
		scores[n] += 1
	}

	keys := keys(scores)
	slices.SortFunc(keys, func(a, b int) int {
		if c := cmp.Compare(scores[a], scores[b]); c != 0 {
			return c
		}
		return cmp.Compare(a, b)
	})
	part2 := keys[0] * keys[1] * keys[2]
	slices.Reverse(keys)
	part1 := keys[0] * keys[1] * keys[2]

	fmt.Printf("part 1 %d\n", part1)
	fmt.Printf("part 2 %d\n", part2)
}
