package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type LinkType string

const (
	BETWEEN  LinkType = "BET" // N (min 3) nodes
	SPACED            = "SPA" // N (min 3) nodes with dx, dy
	RELATIVE          = "REL" // 2 nodes with dx, dy
	ABSOLUTE          = "ABS" // 1 node with x, y
	EQUAL             = "EQU" // 2 nodes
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
	nodes []*Node
	resolved bool
}

// A --> B <-- C
// D --> B <-- C
// D == A (without knowing B & C)
// a line of N nodes can be resolved by any two nodes having a known position
// or, any one node and a relative link for any two of the nodes
// A --> B <-- C
//       B --> C < -- D

func main() {
	filePath := os.Args[1]
	nodes := load(filePath)

	resolve(nodes)

	fmt.Printf("part1=%s\n", part1(nodes))
	fmt.Printf("part2=%s\n", part2(nodes))
}

func unresolved(nodes []*Node) bool {
	for _, node := range nodes {
		if !node.resolved {
			return true
		}
	}
	return false
}

func next(links map[int]*Link) (int, *Link) {
	for key, value := range links {
		return key, value
	}
	panic("map is empty")
}

func resolve(nodes map[string]*Node) {
	stack := make(map[int]*Link)

	enqueue := func(node *Node, log bool) {
		if node.resolved {
			for _, link := range node.links {
				if !link.resolved {
					stack[link.id] = link
				}
			}
		} else if log {
			fmt.Printf("Cannot add links of [%s] as not resolved.\n", node.id)
		}
	}

	for _, node := range nodes {
		enqueue(node, false)
	}

	for len(stack) > 0 {
		// get the next link out the stack
		_, link := next(stack)

		// if all nodes in the link are resolve we can skip
		if unresolved(link.nodes) {
			continue
		}

		switch link.linkType {
		case EQUAL:
			if len(link.nodes) != 2 {
				panic("EQUAL nodes require two nodes")
			}

			update := func(source *Node, target *Node) {
				target.x = source.x
				target.y = source.y
				target.resolved = true
				link.resolved = true
				enqueue(stack, target, true) // need the stack
			}
			
			// work out which of the two nodes are resolved
			if link.nodes[0].resolved {
				update(link.nodes[0], link.nodes[1])
			} else if link.nodes[1].resolved {
				update(link.nodes[1], link.nodes[0])
			}
		case RELATIVE:
			if len(link.nodes) != 2 {
				panic("RELATIVE nodes require two nodes")
			}

			update := func(source *Node, target *Node, factor int) {
				target.x = source.x + factor * link.dx
				target.y = source.y + factor * link.dy
				link.resolved = true
				target.resolved = true
				enqueue(target, true)
			}

			if link.nodes[0].resolved {
				update(link.nodes[0], link.nodes[1], -1)
			} else if link.nodes[1].resolved {
				update(link.nodes[1], link.nodes[0], 1)
			}
		case BETWEEN:
			if len(link.nodes) < 3 {
				panic("BETWEEN links require at least three nodes")
			}

			// get at least two resolved nodes
			resolved := []int
			for i, node := range link.nodes {
				if node.resolved {
					resolved = append(resolved, i)
				}
				if len(resolved) >= 2 {
					break
				}
			}
			if len(resolved != 2) {
				continue // cannot resolve without at least two resolved nodes
			}

			// need to work out the spread between the nodes.
			di := resolved[1] - resolved[0]
			dx := (resolved[1].x - resolved[0].x) / di
			dy := (resolved[1].y - resolved[0].y) / di

			// now apply that delta to all nodes in the spread
			si := resolved[0]
			source := nodes[si]
			for i, node := range link.nodes {
				if si == i {
					continue
				}

				node.x = source.x + dx * (i - si)
				node.y = source.y + dy * (i - si)
				enqueue(node, true)
			}
			link.resolved = true
		case SPACED:
			if len(link.nodes) < 3 {
				panic("SPACED links require at least three nodes")
			}

			// get at least one resolved nodes
			resolved := []int
			for i, node := range link.nodes {
				if node.resolved {
					resolved = append(resolved, i)
				}
				if len(resolved) >= 1 {
					break
				}
			}
			if len(resolved != 1) {
				continue // cannot resolve without at least one resolved node
			}

			// now apply that delta to all nodes in the spread
			si := resolved[0]
			source := nodes[si]
			for i, node := range link.nodes {
				if si == i {
					continue
				}

				node.x = source.x + dx * (i - si)
				node.y = source.y + dy * (i - si)
				enqueue(node, true)
			}
			link.resolved = true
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
