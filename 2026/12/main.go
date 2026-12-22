// Advent Of Code 2026 - Puzzle 12
// https://adventofcode.com/2026/day/12
// Tom Dalby - https://github.com/thomasjackdalby
// Date: 2026-12-20 06:46:01.884267

package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	filePath := os.Args[1]
	rooms := load(filePath)

	fmt.Printf("part 1: %d\n", part1(rooms, "T", 8))
}

// any empty space in the left, to any empty space in the right
func part1(rooms map[string]Room, start string, level int) int {
	distances := make(map[Key]int)
	size := len(rooms[start].normal)

	minDistance := -1
	for sy := range 5 {
		for ey := range 5 {
			distance := distance(rooms, distances, start, level, 0, sy, size, ey)
			if distance < minDistance {
				minDistance = distance
			}
		}
	}
	return minDistance
}

type Room struct {
	id        string
	size      int
	normal    [][]rune
	recursive [][]rune
}

const (
	WALL_TILE  rune = '#'
	FLOOR_TILE rune = '.'
)

func load(filePath string) map[string]Room {
	data, _ := os.ReadFile(filePath)
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	content = strings.TrimSuffix(content, "\n")
	lines := strings.Split(content, "\n")

	index := 0
	rooms := make(map[string]Room)
	loadId := func() (string, string) {
		parts := strings.Split(lines[index], " ")
		if len(parts) != 2 || parts[0] != "Room" {
			fmt.Printf("error! [%s] %d\n", lines[index], index)
			return "", "error"
		}
		id := strings.TrimSuffix(parts[1], "\":")
		id = strings.TrimPrefix(id, "\"")
		index += 2
		return id, ""
	}

	loadRoom := func() ([][]rune, string) {
		size := len(lines[index])
		tiles := make([][]rune, size)
		for y := range size {
			tiles[y] = []rune(lines[index])
			index += 1
		}
		index += 1
		return tiles, ""
	}

	for index < len(lines) {
		id, _ := loadId()
		normal, _ := loadRoom()
		recursive, _ := loadRoom()
		index += 1
		room := Room{id: id, size: len(normal), normal: normal, recursive: recursive}
		rooms[id] = room
	}
	return rooms
}

type Node struct {
	id        string
	nodes     []*Node
	distances []int
}

type Coord struct {
	x int
	y int
}

type DIRECTION int

const (
	UP = iota
	DOWN
	LEFT
	RIGHT
)

type Key struct {
	id    string
	level int
	sx    int
	sy    int
	ex    int
	ey    int
}

func calculate(room Room) int {

	// build a node graph
	nodes := map[Coord]*Node{}

	// for each x, y position, link up the nodes
	for x := range room.size {
		for y := range room.size {
			tile := room.normal[y][x]
			if tile == WALL_TILE {
				continue // don't add links from wall tiles
			}

			if x == 0 {
				// add the link to the left
				

			}


		}
	}

}

func distance(rooms map[string]Room, distances map[Key]int, id string, level int, sx int, sy int, ex int, ey int) int {
	// return the distance across a room at the current recursive level
	key := Key{id: id, level: level, sx: sx, sy: sy, ex: ex, ey: ey}
	if _, ok := distances[key]; !ok {
		// calculate the distance and store it

	}
	return distances[key]
}
