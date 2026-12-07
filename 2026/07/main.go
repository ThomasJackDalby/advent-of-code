// Advent Of Code 2026 - Puzzle 7
// https://adventofcode.com/2026/day/7
// Tom Dalby - https://github.com/thomasjackdalby
// Date: 2026/12/07 12:55

package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type InstructionType int

const (
	Absolute InstructionType = iota
	Relative
	Between
)

type Instruction interface {
	Type() InstructionType
	String() string
	Resolve()
	Dependencies()
}

type BaseInstruction struct {
	id         string
	x          int
	y          int
	dependents []string
	resolved   bool
}

type AbsoluteInstruction struct {
	BaseInstruction
}

type RelativeInstruction struct {
	BaseInstruction
	dx  int
	dy  int
	aId string
}

type BetweenInstruction struct {
	BaseInstruction
	aId string
	bId string
}

func (instr AbsoluteInstruction) Dependencies() []string {
	return []string{}
}

func (instr RelativeInstruction) Dependencies() []string {
	return []string{
		instr.aId,
	}
}

func (instr BetweenInstruction) Dependencies() []string {
	return Between
}

func (instr AbsoluteInstruction) Type() InstructionType {
	return Absolute
}

func (instr RelativeInstruction) Type() InstructionType {
	return Relative
}

func (instr BetweenInstruction) Type() InstructionType {
	return Between
}

func (instr AbsoluteInstruction) Resolve() {
}

func (instr RelativeInstruction) Resolve() {

}

func (instr BetweenInstruction) Resolve(instructions map[string]Instruction) {
	// get x and y of each source and split
	a := instructions[instr.aId]
	b := instructions[instr.bId]

	instr.x = (a.x + b.x) / 2
	instr.y = (a.y + b.y) / 2
}

func (instr AbsoluteInstruction) String() string {
	return fmt.Sprintf("[%s] ABS (%d, %d)", instr.id, instr.x, instr.y)
}

func (instr RelativeInstruction) String() string {
	return fmt.Sprintf("[%s] REL [%s]->(%d, %d)", instr.id, instr.a, instr.dx, instr.dy)
}

func (instr BetweenInstruction) String() string {
	return fmt.Sprintf("[%s] BET [%s] [%s]", instr.id, instr.a, instr.b)
}

func main() {
	filePath := os.Args[1]
	instructions := load(filePath)

	for _, instr := range instructions {
		fmt.Println(instr.String())
	}

	part1 := part1(instructions)
	part2 := part2()

	fmt.Printf("part 1=%d\n", part1)
	fmt.Printf("part 2=%d\n", part2)
}

func load(filePath string) map[string]Instruction {
	data, _ := os.ReadFile(filePath)
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	content = strings.TrimSuffix(content, "\n")
	lines := strings.Split(content, "\n")

	instructions := map[string]Instruction{}
	for _, line := range lines {
		parts := strings.Split(line, " ")
		id := parts[0]
		if parts[2] == "at" { // parse absolute
			coords := strings.Split(parts[3], ",")
			x, _ := strconv.Atoi(coords[0])
			y, _ := strconv.Atoi(coords[1])
			instructions[id] = AbsoluteInstruction{
				id: id, x: x, y: y,
			}
		} else if parts[2] == "between" {
			instructions[id] = BetweenInstruction{
				id: id, a: parts[3], b: parts[5],
			}
		} else if parts[3] == "from" { // relative
			coords := strings.Split(parts[2], ",")
			dx, _ := strconv.Atoi(strings.TrimLeft(coords[0], "+"))
			dy, _ := strconv.Atoi(strings.TrimLeft(coords[1], "+"))
			instructions[id] = RelativeInstruction{
				id: id, dx: dx, dy: dy, a: parts[4],
			}
		} else {
			panic("Unknown instruction type")
		}
	}

	return instructions
}

type Queue[T any] struct {
	items []T
}

func (queue Queue[T]) Enqueue(item T) {
	queue.items = append(queue.items, item)
}
func (queue Queue[T]) Dequeue() T {
	item := queue.items[len(queue.items)]
	queue.items = queue.items[:len(queue.items)]
	return item
}

func solve(instructions map[string]Instruction) {

	queue := Queue[Instruction]{}

	// load all absolute instructions into the queue
	for id := range instructions {
		instruction := instructions[id]
		if instruction.Type() == Absolute {
			queue.Enqueue(instruction)
		}
	}

	// loop over queue adding dependents when instructions are resolved
	for len(queue.items) > 0 {
		item := queue.Dequeue()
		// resolve it
		item.Resolve()

		// add dependents
		for depId := range item.dependents {
			// if they're ready
			dep := instructions[depId]
			for dependency := range dep.dependencies {

			}
		}
	}
}

func part1(instructions map[string]Instruction) int {
	solve(instructions)

	return -1
}

func part2() int {
	return 0
}
