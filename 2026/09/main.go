// Advent Of Code 2026 - Puzzle 9
// https://adventofcode.com/2026/day/9
// Tom Dalby - https://github.com/thomasjackdalby
// Date: 2026-12-09 07:25:36.722793

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const (
	BrokenTrace    = '.'
	RightDownTrace = 'F'
	LeftDownTrace  = '7'
	RightUpTrace   = 'L'
	LeftUpTrace    = 'J'
	Blocked        = '#'
	UpDownTrace    = '|'
	LeftRight      = '-'
)

type Direction int

type ConnectionState int

const (
	Left Direction = iota
	Right
	Up
	Down
)

type Position struct {
	x int
	y int
}

const (
	STATE_CONNECTED    ConnectionState = 1
	STATE_UNKNOWN      ConnectionState = 0
	STATE_DISCONNECTED ConnectionState = -1
)

const reset = "\x1b[0m"

var palette = []string{
	"\x1b[31m", // Red
	"\x1b[33m", // Yellow
	"\x1b[32m", // Green
	"\x1b[36m", // Cyan
	"\x1b[34m", // Blue
	"\x1b[35m", // Magenta
}

const (
	BLUE string = "\x1b[34m"
)

func blocked(direction Direction, tile rune) bool {
	switch direction {
	case Left:
		switch tile {
		case BrokenTrace, RightDownTrace, RightUpTrace, LeftRight:
			return false
		case Blocked, LeftDownTrace, LeftUpTrace, UpDownTrace:
			return true
		}
	case Right:
		switch tile {
		case BrokenTrace, LeftDownTrace, LeftUpTrace, LeftRight:
			return false
		case Blocked, RightDownTrace, RightUpTrace, UpDownTrace:
			return true
		}
	case Up:
		switch tile {
		case BrokenTrace, UpDownTrace, LeftDownTrace, RightDownTrace:
			return false
		case Blocked, LeftRight, LeftUpTrace, RightUpTrace:
			return true
		}
	case Down:
		switch tile {
		case BrokenTrace, UpDownTrace, LeftUpTrace, RightUpTrace:
			return false
		case Blocked, LeftRight, LeftDownTrace, RightDownTrace:
			return true
		}
	}
	panic("bang")
}

func classify(direction Direction, tile rune) ConnectionState {
	if tile == BrokenTrace {
		return STATE_UNKNOWN
	}

	switch direction {
	case Left:
		switch tile {
		case RightDownTrace, RightUpTrace, LeftRight:
			return STATE_CONNECTED
		default:
			return STATE_DISCONNECTED
		}
	case Right:
		switch tile {
		case LeftDownTrace, LeftUpTrace, LeftRight:
			return STATE_CONNECTED
		default:
			return STATE_DISCONNECTED
		}
	case Up:
		switch tile {
		case UpDownTrace, LeftDownTrace, RightDownTrace:
			return STATE_CONNECTED
		default:
			return STATE_DISCONNECTED
		}
	case Down:
		switch tile {
		case UpDownTrace, LeftUpTrace, RightUpTrace:
			return STATE_CONNECTED
		default:
			return STATE_DISCONNECTED
		}
	}
	panic("bang")
}

func main() {
	filePath := os.Args[1]
	lines := load(filePath)

	part1 := part1(lines)
	part2 := part2(lines)

	fmt.Printf("part 1 %d\n", part1)
	fmt.Printf("part 2 %d\n", part2)
}

// load does a thing
func load(filePath string) [][]rune {
	data, _ := os.ReadFile(filePath)
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	content = strings.TrimSuffix(content, "\n")
	lines := strings.Split(content, "\n")
	tiles := make([][]rune, len(lines))
	for i, s := range lines {
		tiles[i] = []rune(s)
	}
	return tiles
}

func tileCost(tile rune) int {
	switch tile {
	case UpDownTrace:
		return 2
	case LeftRight:
		return 3
	case RightDownTrace:
		return 5
	case LeftDownTrace:
		return 7
	case RightUpTrace:
		return 11
	case LeftUpTrace:
		return 13
	default:
		return 0
	}
}

func cost(tiles [][]rune) int {
	var total int
	for y, row := range tiles {
		for x, tile := range row {
			factor := 1 + y + 1000*x
			tc := tileCost(tile)
			total += tc * factor
		}
	}
	return total
}

func next(queue map[Position]struct{}) Position {
	for key := range queue {
		return key
	}
	panic("no more keys")
}

func count[T comparable](flags []T, value T) int {
	count := 0
	for _, flag := range flags {
		if flag == value {
			count++
		}
	}
	return count
}

func resolve(connectable []bool) rune {
	if connectable[Left] {
		if connectable[Right] {
			return LeftRight
		}
		if connectable[Up] {
			return LeftUpTrace
		}
		if connectable[Down] {
			return LeftDownTrace
		}
	}
	if connectable[Right] {
		if connectable[Up] {
			return RightUpTrace
		}
		if connectable[Down] {
			return RightDownTrace
		}
	}
	if connectable[Up] {
		if connectable[Down] {
			return UpDownTrace
		}
	}
	panic("Unsupported combo of blocked..!!")
}

// var reader
var reader = bufio.NewReader(os.Stdin)

func input() {
	reader.ReadString('\n')
}

func part1(tiles [][]rune) int {

	height := len(tiles)
	width := len(tiles[0])
	fmt.Printf("width: %d height: %d\n", width, height)

	queue := make(map[Position]struct{})
	// add all broken traces to the queue
	for y, line := range tiles {
		for x, tile := range line {
			if tile == BrokenTrace {
				queue[Position{x: x, y: y}] = struct{}{}
			}
		}
	}

	fmt.Printf("Found %d broken traces.\n", len(queue))

	for len(queue) > 0 {
		//input()
		p := next(queue)
		delete(queue, p)

		// fmt.Println("=======================")
		// fmt.Printf("considering (%d, %d)\n", p.x, p.y)

		if tiles[p.y][p.x] != BrokenTrace {
			continue
		}

		connect := []ConnectionState{STATE_DISCONNECTED, STATE_DISCONNECTED, STATE_DISCONNECTED, STATE_DISCONNECTED}
		if p.x > 0 {
			connect[Left] = classify(Left, rune(tiles[p.y][p.x-1]))
		}
		if p.x < width-1 {
			connect[Right] = classify(Right, rune(tiles[p.y][p.x+1]))
		}
		if p.y > 0 {
			connect[Up] = classify(Up, rune(tiles[p.y-1][p.x]))
		}
		if p.y < height-1 {
			connect[Down] = classify(Down, rune(tiles[p.y+1][p.x]))
		}
		nConnected := count(connect, STATE_CONNECTED)
		nUnknown := count(connect, STATE_UNKNOWN)

		// fmt.Printf("nConnected: %d, nUnknown: %d\n", nConnected, nUnknown)

		temp := []bool{false, false, false, false}
		if nConnected == 2 {
			for i, v := range connect {
				temp[i] = v == STATE_CONNECTED
			}
		} else if nConnected == 1 && nUnknown == 1 {
			for i, v := range connect {
				temp[i] = v == STATE_CONNECTED || v == STATE_UNKNOWN
			}
		} else if nUnknown == 2 && nConnected == 0 {
			for i, v := range connect {
				temp[i] = v == STATE_UNKNOWN
			}
		} else {
			continue
		}

		tiles[p.y][p.x] = resolve(temp)

		// for y, line := range tiles {
		// 	for x, tile := range line {
		// 		if x == p.x && y == p.y {
		// 			fmt.Printf("%s%c%s", BLUE, tile, reset)
		// 		} else {
		// 			fmt.Printf("%c", tile)
		// 		}
		// 	}
		// 	fmt.Println()
		// }
		// fmt.Println("-----------------------")
		//fmt.Printf("(%d, %d) resolved to %c\n", p.x, p.y, tiles[p.y][p.x])

		consider := func(x int, y int) {
			if x >= 0 && y >= 0 && x < width && y < height {
				if tiles[y][x] == BrokenTrace {
					//fmt.Printf("adding (%d, %d) to queue.\n", x, y)
					queue[Position{x: x, y: y}] = struct{}{}
				}
			}
		}
		consider(p.x-1, p.y)
		consider(p.x+1, p.y)
		consider(p.x, p.y-1)
		consider(p.x, p.y+1)
	}

	for _, line := range tiles {
		fmt.Printf("%s\n", string(line))
	}

	return cost(tiles)
}

func part2(lines [][]rune) int {


	// could we wave collapse, or depth first search for a valid solution?
	// the circuit has to make one complete loop so have to exclude branches that lead to impossible circuits






	return -1
}


type Board struct {
	width int
	height int
	tiles [][]rune
}


// returns the length of a path
func pathLength(x int, y int, tiles [][]string) int {

	// if we reached 

	for {
		if x < 

		tile = tiles[y][x]

		// get next tile

	}

}