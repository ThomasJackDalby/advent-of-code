// Advent Of Code 2026 - Puzzle 10
// https://adventofcode.com/2026/day/10
// Tom Dalby - https://github.com/thomasjackdalby
// Date: 2026-12-11 22:22:26.792736

package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	filePath := os.Args[1]
	areas := load(filePath)

	for i, area := range areas {
		fmt.Printf("[%d] %d %d\n", i, area.width, area.height)
	}

	fmt.Printf("part 1 %d\n", part1(areas))
	// fmt.Printf("part 2 %d\n", part2)
}

type Tile rune

const (
	WALL_TILE    rune = '#'
	ROBOT_TILE   rune = '@'
	SHELTER_TILE rune = 'S'
)

type Area struct {
	tiles  [][]rune
	width  int
	height int
}

func load(filePath string) []Area {
	data, _ := os.ReadFile(filePath)
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	content = strings.TrimSuffix(content, "\n")
	lines := strings.Split(content, "\n")

	areas := []Area{}
	tiles := [][]rune{}

	add := func() {
		areas = append(areas, Area{tiles: tiles, width: len(tiles[0]), height: len(tiles)})
		tiles = [][]rune{}
	}

	for _, line := range lines {
		if len(line) == 0 {
			add()
		} else {
			tiles = append(tiles, []rune(line))
		}
	}
	add()
	return areas
}

type Coord struct {
	x int
	y int
}

func find(area Area, target rune) []Coord {
	tiles := []Coord{}
	for y, line := range area.tiles {
		for x, tile := range line {
			if tile == target {
				tiles = append(tiles, Coord{x: x, y: y})
			}
		}
	}
	return tiles
}

func allocate(width int, height int, value int) [][]int {
	array := make([][]int, height)
	for y := range array {
		array[y] = make([]int, width)
		for x := range width {
			array[y][x] = value
		}
	}
	return array
}

func solve(area Area, start Coord) int {
	distance := allocate(area.width, area.height, -1)
	distance[start.y][start.x] = 0

	queue := NewQueue[Coord](10)
	queue.Enqueue(start)

	for queue.Len() > 0 {
		coord, _ := queue.Dequeue()
		consider := func(x int, y int) {
			if x < 0 || x >= area.width || y < 0 || y >= area.height {
				return
			}
			if area.tiles[y][x] == WALL_TILE {
				return
			}
			if distance[y][x] >= 0 && distance[y][x] < distance[coord.y][coord.x]+1 {
				return
			}
			distance[y][x] = distance[coord.y][coord.x] + 1
			queue.Enqueue(Coord{x: x, y: y})
		}

		consider(coord.x-1, coord.y)
		consider(coord.x+1, coord.y)
		consider(coord.x, coord.y+1)
		consider(coord.x, coord.y-1)
	}

	for _, shelter := range find(area, SHELTER_TILE) {
		if distance[shelter.y][shelter.x] > -1 {
			return distance[shelter.y][shelter.x]
		}
	}
	panic("")
}

func part1(areas []Area) int {
	total := 1
	for _, area := range areas {
		robots := find(area, ROBOT_TILE)
		areaTotal := 0
		for _, robot := range robots {
			areaTotal += solve(area, robot)
		}
		total *= areaTotal
	}
	return total
}

func part2(lines []string) int {
	return -1
}
