// Advent Of Code 2026 - Puzzle 5
// https://adventofcode.com/2026/day/5
// Tom Dalby - https://github.com/thomasjackdalby
// Date: 2026/12/05 08:34

package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Node struct {
	id    int
	links []Node
}

func format(node Node) string {
	var b strings.Builder
	b.WriteString(strconv.Itoa(node.links[0].id))
	for _, link := range node.links[1:] {
		b.WriteString(",")
		b.WriteString(strconv.Itoa(link.id))
	}
	return fmt.Sprintf("[%d] => %s (%d)", node.id, b.String(), len(node.links))
}

func count(nodes map[int]Node) {
	// count the corners and edges
	totals := make([]int, 5)
	for _, node := range nodes {
		totals[len(node.links)] += 1
	}

	for i, v := range totals {
		fmt.Printf("%d = %d\n", i, v)
	}
}

func main() {
	nodes := load(os.Args[1])

	// format loaded nodes
	for nodeId := range nodes {
		node := nodes[nodeId]
		fmt.Println(format(node))
	}

	part1 := part1(nodes)
	part2 := part2()

	fmt.Printf("part 1=%d\n", part1)
	fmt.Printf("part 2=%d\n", part2)
}

func load(filePath string) map[int]Node {
	data, _ := os.ReadFile(filePath)
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	content = strings.TrimSuffix(content, "\n")
	lines := strings.Split(content, "\n")

	nodes := map[int]Node{}
	for _, line := range lines {

		getNode := func(nodes map[int]Node, id int) Node {
			if _, ok := nodes[id]; !ok {
				nodes[id] = Node{id: id, links: []Node{}}
			}
			return nodes[id]
		}

		parts := strings.Split(line, "-")
		id, _ := strconv.Atoi(parts[0])
		links := strings.Split(parts[1], ",")

		node := getNode(nodes, id)
		for _, linkT := range links {
			link, _ := strconv.Atoi(linkT)
			other := getNode(nodes, link)
			node.links = append(node.links, other)
			other.links = append(other.links, node)

			slices.SortFunc(other.links, func(a, b Node) int {
				return cmp.Compare(a.id, b.id)
			})
			nodes[other.id] = other
		}
		slices.SortFunc(node.links, func(a, b Node) int {
			return cmp.Compare(a.id, b.id)
		})

		nodes[node.id] = node
	}
	return nodes
}

func part1(nodes map[int]Node) int {
	// find a corner (doesn't matter which)
	var start Node
	for _, node := range nodes {
		if len(node.links) == 2 {
			start = node
			break
		}
	}

	// loop to the middle joining the edges

	return 0
}

func part2() int {
	return 0
}
