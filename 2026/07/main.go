package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type LinkType string

const (
	BETWEEN  LinkType = "BET"
	RELATIVE          = "REL"
	ABSOLUTE          = "ABS"
	EQUAL             = "EQU"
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

// A --> B <-- C
// D --> B <-- C
// D == A (without knowing B & C)

// A --> B <-- C
//       B --> C < -- D
// A --> B
// A --> C
// D --> B
// D --> C

func main() {
	filePath := os.Args[1]
	nodes := load(filePath)

	resolve(nodes)

	fmt.Printf("part1=%s\n", part1(nodes))
	fmt.Printf("part2=%s\n", part2(nodes))
}

func resolve(nodes map[string]*Node) {
	stack := make(map[int]*Link)

	addLinks := func(node *Node, log bool) {
		if node.resolved {
			for _, link := range node.links {
				//fmt.Printf("Adding link [%d]\n", link.id)
				if !link.resolved {
					stack[link.id] = link
				}
			}
		} else if log {
			fmt.Printf("Cannot add links of [%s] as not resolved.\n", node.id)
		}
	}

	for _, node := range nodes {
		addLinks(node, false)
	}

	for len(stack) > 0 {
		var link *Link
		for _, link = range stack {
			break
		}

		//fmt.Printf("link: [%d:%s] (%d remain)\n", link.id, link.linkType, len(stack))

		switch link.linkType {
		case EQUAL:
			if link.a.resolved {
				link.b.x = link.a.x
				link.b.y = link.a.y
				link.resolved = true
				link.b.resolved = true
				addLinks(link.b, true)
			} else if link.b.resolved {
				link.a.x = link.b.x
				link.a.y = link.b.y
				link.resolved = true
				link.a.resolved = true
				addLinks(link.a, true)
			}
		case RELATIVE:
			if link.a.resolved { // b.x = a.x - dx
				link.b.x = link.a.x - link.dx
				link.b.y = link.a.y - link.dy
				link.resolved = true
				link.b.resolved = true
				addLinks(link.b, true)
			} else if link.b.resolved { // a.x = b.x + dx
				link.a.x = link.b.x + link.dx
				link.a.y = link.b.y + link.dy
				link.resolved = true
				link.a.resolved = true
				addLinks(link.a, true)
			}
		case BETWEEN:
			if link.a.resolved && link.b.resolved { // c = 2a - b
				link.c.x = 2*link.a.x - link.b.x
				link.c.y = 2*link.a.y - link.b.y
				link.resolved = true
				link.c.resolved = true
				addLinks(link.c, true)
			} else if link.a.resolved && link.c.resolved { // b = 2a - c
				link.b.x = 2*link.a.x - link.c.x
				link.b.y = 2*link.a.y - link.c.y
				link.resolved = true
				link.b.resolved = true
				addLinks(link.b, true)
			} else if link.b.resolved && link.c.resolved { // a = 2b - c
				link.a.x = (link.b.x + link.c.x) / 2
				link.a.y = (link.b.y + link.c.y) / 2
				link.resolved = true
				link.a.resolved = true
				addLinks(link.a, true)
			}
		}
		delete(stack, link.id)
	}

	var totalResolved int
	for _, node := range nodes {
		if node.resolved {
			totalResolved += 1
		}
	}

	fmt.Printf("Total nodes: %d\n", len(nodes))
	fmt.Printf("Resolved nodes: %d\n", totalResolved)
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

	var linkId int
	for _, line := range lines {
		parts := strings.Split(line, " ")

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

	// for all links, if there are two links where two nodes are the same, create an equal link for the 3rd

	return nodes
}

func getLinks(nodes map[string]*Node) []*Link {
	var links []*Link
	for _, node := range nodes {
		for _, link := range node.links {
			links = append(links, link)
		}
	}
	return links
}

func addSplitLinks(nodes map[string]*Node, linkId int) {
	// for all between links, find any relative links between two of the pairs
	links := getLinks(nodes)

	for _, bLink := range links {
		if bLink.linkType == BETWEEN {
			for _, rLink := range links {
				if rLink.linkType == RELATIVE {
					// ra == ba && rb == bb
					// ra == ba && rb == bb
					// ra == ba && rb == bb
					
					if rLink.a.id == bLink.a.id && 



				}
			}
		}
	}
}

func addEqualLinks(nodes map[string]*Node, linkId int) {
	var links []*Link
	for _, node := range nodes {
		for _, link := range node.links {
			links = append(links, link)
		}
	}
	startI := linkId
	for i, iLink := range links {
		if iLink.linkType != BETWEEN {
			continue
		}
		for _, jLink := range links[i+1:] {
			if jLink.linkType != BETWEEN {
				continue
			}
			if iLink.a.id == jLink.a.id && iLink.b.id == jLink.b.id {
				link := &Link{id: linkId, linkType: EQUAL}
				linkId += 1
				link.a = iLink.c
				link.b = jLink.c
				link.a.links = append(link.a.links, link)
				link.b.links = append(link.b.links, link)
			} else if iLink.a.id == jLink.a.id && iLink.c.id == jLink.c.id {
				link := &Link{id: linkId, linkType: EQUAL}
				linkId += 1
				link.a = iLink.b
				link.b = jLink.b
				link.a.links = append(link.a.links, link)
				link.b.links = append(link.b.links, link)
			} else if iLink.b.id == jLink.b.id && iLink.c.id == jLink.c.id {
				link := &Link{id: linkId, linkType: EQUAL}
				linkId += 1
				link.a = iLink.a
				link.b = jLink.a
				link.a.links = append(link.a.links, link)
				link.b.links = append(link.b.links, link)
			}
		}
	}
	fmt.Printf("Added %d EQU links\n", linkId-startI)
}

func part1(nodes map[string]*Node) string {
	node := nodes["SHOVEL"]
	return fmt.Sprintf("%d,%d", node.x, node.y)
}

func part2(nodes map[string]*Node) string {
	node := nodes["GHRCRD"]
	return fmt.Sprintf("%d,%d", node.x, node.y)
}
