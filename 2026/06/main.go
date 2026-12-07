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

type Position struct {
	x int
	y int
}

type Node struct {
	id    int
	links []*Node
	Position
}

func format(node *Node) string {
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

	part1 := part1(nodes)
	part2 := part2(nodes)

	fmt.Printf("part 1=%d\n", part1)
	fmt.Printf("part 2=%d\n", part2)
}

func load(filePath string) map[int]*Node {
	data, _ := os.ReadFile(filePath)
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	content = strings.TrimSuffix(content, "\n")
	lines := strings.Split(content, "\n")

	nodes := map[int]*Node{}
	for _, line := range lines {

		getNode := func(nodes map[int]*Node, id int) *Node {
			if _, ok := nodes[id]; !ok {
				nodes[id] = &Node{id: id, links: []*Node{}, Position: Position{x: -1, y: -1}}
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

			// TODO: Pull these into a common function
			slices.SortFunc(other.links, func(a, b *Node) int {
				return cmp.Compare(a.id, b.id)
			})
			nodes[other.id] = other
		}
		slices.SortFunc(node.links, func(a, b *Node) int {
			return cmp.Compare(a.id, b.id)
		})

		nodes[node.id] = node
	}
	fmt.Printf("Loaded %d nodes.\n", len(nodes))
	return nodes
}

func part1(nodes map[int]*Node) int {
	var width int
	var height int
	coords := map[Position]*Node{}

	set := func(node *Node, x int, y int) {
		node.x = x
		node.y = y
		coords[node.Position] = node
	}

	// find a corner (doesn't matter which)
	var start *Node
	for _, node := range nodes {
		if len(node.links) == 2 {
			start = node
			set(start, 0, 0)
			break
		}
	}

	fmt.Println("Setting up the edges.")
	// set up the edges
	var edgeCount int
	for _, link := range start.links {
		switch len(link.links) {
		case 3: // edge
			if edgeCount == 0 {
				set(link, 1, 0)
			} else if edgeCount == 1 {
				set(link, 0, 1)
			}
			edgeCount++
		case 4: // middle
			continue
		}
	}

	// first row is different. we're starting at (0, 0) and stitching in the next edge, assigning it incrementing values of x
	// we don't know the max we'll get to, until we get to the end.
	fmt.Println("First row.")
	previous := coords[Position{x: 1, y: 0}]
	for x := 2; true; x++ {
		// this node is the only connection which is an edge (apart from the first case as there are two edges there, just pick one.)
		// also need to deal with finding a corner as that is the end.
		var current *Node
		var end bool

		for _, link := range previous.links {
			if link.x != -1 && link.y != -1 {
				continue
			}
			switch len(link.links) {
			case 2: // corner
				fmt.Printf("Its a corner!! %d\n", link.id)
				current = link
				end = true
			case 3: // edge
				current = link
			case 4: // middle
				continue
			}
		}
		set(current, x, 0)
		previous = current
		if end {
			width = x // we now know the width of all the nodes
			break     // break out the top row loop
		}
	}

	// need to loop down the first column to work out the height
	fmt.Println("First column.")
	previous = coords[Position{x: 0, y: 1}]
	for y := 2; true; y++ {
		var current *Node
		var end bool

		for _, link := range previous.links {
			if link.x != -1 && link.y != -1 {
				continue
			}
			switch len(link.links) {
			case 2: // corner
				current = link
				end = true
			case 3: // edge
				current = link
			case 4: // middle
				continue
			}
		}
		set(current, 0, y)
		previous = current
		if end {
			height = y
			break
		}
	}

	fmt.Printf("width=%d height=%d\n", width, height)

	for y := 1; y <= height; y++ {
		for x := 1; x <= width; x++ {
			above := coords[Position{x: x, y: y - 1}]
			left := coords[Position{x: x - 1, y: y}]

			// looking for a node which appears in both lists, but does not have a coordinate yet
			for _, link := range above.links {
				if slices.Contains(left.links, link) && link.x == -1 && link.y == -1 {
					set(link, x, y)
					break
				}
			}
		}
	}
	return coords[Position{x: width / 2, y: height / 2}].id
}

func part2(nodes map[int]*Node) int {

	t1 := Position{x: 47, y: 30}
	t2 := Position{x: 29, y: 59}
	t3 := Position{x: 56, y: 35}

	// set light id 1 to 47, 30
	// rotate to get light 2 to match

	n1 := nodes[1]
	n2 := nodes[2]
	n3 := nodes[3]

	fmt.Printf("n1 (%d, %d)\n", n1.x, n1.y)
	fmt.Printf("n2 (%d, %d)\n", n2.x, n2.y)

	// tx := t1.x - n1.x
	// ty := t1.y - n1.y

	translate := func(p Position, t Position) Position {
		return Position{x: p.x + t.x, y: p.y + t.y}
	}

	rotate := func(p Position, amount int) Position {
		for range amount {
			p = Position{x: -p.y, y: p.x}
		}
		return p
	}

	hflip := func(p Position) Position {
		return Position{x: -p.x, y: p.y}
	}

	// make n2 relative to n1. this makes n1 the origina
	n2t := translate(n2.Position, Position{x: -n1.x, y: -n1.y})
	fmt.Printf("n2t %d %d\n", n2t.x, n2t.y)

	// make the target for n2 relative to n1
	t2rt1 := Position{x: t2.x - t1.x, y: t2.y - t1.y}
	t3rt1 := Position{x: t3.x - t1.x, y: t3.y - t1.y}
	fmt.Printf("relative n2 target %d %d\n", t2rt1.x, t2rt1.y)

	for amount := range 4 {
		n2t2 := rotate(n2t, amount)
		fmt.Printf("rot %d %d\n", n2t2.x, n2t2.y)
		if n2t2 != t2rt1 {
			n2t2f := hflip(n2t2)
			if n2t2f == t2rt1 {
				fmt.Printf("found flipped!!\n")
				n3t := translate(n3.Position, Position{x: -n1.x, y: -n1.y})
				n3t2 := rotate(n3t, amount)
				n3t2f := hflip(n3t2)
				if n3t2f == t3rt1 {
					fmt.Printf("found it baby!!!!\n")

					n1rf := hflip(rotate(n1.Position, amount))
					t := Position{x: t1.x - n1rf.x, y: t1.y - n1rf.y}

					n2026 := nodes[2026]
					n2026rft := translate(hflip(rotate(n2026.Position, amount)), t)

					fmt.Printf("RESULT: %d %d\n", n2026rft.x, n2026rft.y)

					break
				}
			}
		}
	}

	fmt.Printf("hmmmm\n")

	return 0
}
