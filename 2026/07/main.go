package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type LinkType int

const (
	BETWEEN LinkType = iota
	RELATIVE
	ABSOLUTE
)

type Node struct {
	id       string
	x        int
	y        int
	links    []*Link
	resolved bool
}

type Link struct {
	id       int
	linkType LinkType
	dx       int
	dy       int
	a        *Node
	b        *Node
	c        *Node
	resolved bool
}

func main() {
	filePath := os.Args[1]
	nodes := load(filePath)

	resolve(nodes)

	fmt.Printf("part1=%s\n", part1(nodes))
	fmt.Printf("part2=%s\n", part2(nodes))
}

func resolve(nodes map[string]*Node) {
	stack := []*Link{}

	addLinks := func(node *Node) {
		if !node.resolved {
			panic("cannot add links of node if not resolved.")
		}
		for _, link := range node.links {
			if !link.resolved {
				stack = append(stack, link)
			}
		}
	}

	for _, node := range nodes {
		if node.resolved {
			for _, link := range node.links {
				if !link.resolved {
					stack = append(stack, link)
				}
			}
		}
	}

	for len(stack) > 0 {
		link := stack[len(stack)-1]
		fmt.Printf("link: %d [%d]\n", link.linkType, link.id)

		switch link.linkType {
		case RELATIVE:
			if link.a.resolved { // b.x = a.x - dx
				link.b.x = link.a.x - link.dx
				link.b.y = link.a.y - link.dy
				link.resolved = true
				link.b.resolved = true
				addLinks(link.b)
			} else if link.b.resolved { // a.x = b.x + dx
				link.a.x = link.b.x + link.dx
				link.a.y = link.b.y + link.dy
				link.resolved = true
				link.a.resolved = true
				addLinks(link.a)
			}
		case BETWEEN:
			if link.a.resolved && link.b.resolved { // c = 2a - b
				link.c.x = 2*link.a.x - link.b.x
				link.c.y = 2*link.a.y - link.b.y
				link.resolved = true
				link.c.resolved = true
				addLinks(link.c)
			} else if link.a.resolved && link.c.resolved { // b = 2a - c
				link.b.x = 2*link.a.x - link.c.x
				link.b.y = 2*link.a.y - link.c.y
				link.resolved = true
				link.b.resolved = true
				addLinks(link.b)
			} else if link.b.resolved && link.c.resolved { // a = 2b - c
				link.a.x = (link.b.x + link.c.x) / 2
				link.a.y = (link.b.y + link.c.y) / 2
				link.resolved = true
				link.a.resolved = true
				addLinks(link.a)
			}
		}
		stack = stack[:len(stack)-1] // remove link from the stack
	}
}

func load(filePath string) map[string]*Node {
	data, _ := os.ReadFile(filePath)
	content := strings.Replace(string(data), "\r\n", "\n", -1)
	content = strings.Trim(content, "\n")
	lines := strings.Split(content, "\n")

	nodes := map[string]*Node{}
	get := func(id string) *Node {
		if node, ok := nodes[id]; ok {
			return node
		}
		node := &Node{id: id, links: []*Link{}}
		nodes[id] = node
		return node
	}

	parse := func(text string) (x int, y int) {
		coords := strings.Split(text, ",")
		x, _ = strconv.Atoi(coords[0])
		y, _ = strconv.Atoi(coords[1])
		return x, y
	}

	for _, line := range lines {
		parts := strings.Split(line, " ")

		linkId := 0
		id := parts[0]
		a := get(id)

		if parts[2] == "at" {
			a.x, a.y = parse(parts[3])
			a.resolved = true
		} else {
			link := &Link{id: linkId}
			linkId += 1
			link.a = a
			a.links = append(a.links, link)
			if parts[2] == "between" {
				link.linkType = BETWEEN
				link.b = get(parts[3])
				link.c = get(parts[5])
				link.b.links = append(link.b.links, link)
				link.c.links = append(link.c.links, link)
			} else if parts[3] == "from" {
				link.linkType = RELATIVE
				link.dx, link.dy = parse(parts[2])
				link.b = get(parts[4])
				link.b.links = append(link.b.links, link)
			}
		}
	}
	return nodes
}

func part1(nodes map[string]*Node) string {
	node := nodes["SHOVEL"]
	return fmt.Sprintf("%d,%d", node.x, node.y)
}

func part2(nodes map[string]*Node) string {
	node := nodes["X"]
	return fmt.Sprintf("%d,%d", node.x, node.y)
}
