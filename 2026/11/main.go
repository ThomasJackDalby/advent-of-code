// Advent Of Code 2026 - Puzzle 11
// https://adventofcode.com/2026/day/11
// Tom Dalby - https://github.com/thomasjackdalby
// Date: 2026-12-11 22:22:19.788193

package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Condition int
type Mode bool

const (
	NONE Condition = iota
	GREATER_THAN
	LESS_THAN
)

const (
	MODE_ADD      Mode = true
	MODE_SUBTRACT Mode = false
)

type Command struct {
	value      int
	mode       Mode
	condition  Condition
	comparitor int
}

type Span struct {
	min int
	max int
}

func main() {
	filePath := os.Args[1]
	commands := load(filePath)

	fmt.Printf("=========\n")
	fmt.Printf("part 1: %d\n", part1(commands))
	fmt.Printf("part 2: %d\n", part2(commands))
}

func load(filePath string) []Command {
	data, _ := os.ReadFile(filePath)
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	content = strings.TrimSuffix(content, "\n")
	lines := strings.Split(content, "\n")

	commands := make([]Command, len(lines))

	for i, line := range lines {
		parts := strings.Split(line, " ")

		command := Command{}
		switch parts[3] {
		case "+":
			value, _ := strconv.Atoi(parts[4])
			command.value = value
			command.mode = MODE_ADD
		case "-":
			value, _ := strconv.Atoi(parts[2])
			command.value = value
			command.mode = MODE_SUBTRACT
		}

		if len(parts) > 5 {
			comparitor, _ := strconv.Atoi(parts[8])
			command.comparitor = comparitor
			switch parts[7] {
			case ">":
				command.condition = GREATER_THAN
			case "<":
				command.condition = LESS_THAN
			}
		}
		commands[i] = command
	}

	return commands
}

func part1(commands []Command) int {
	acc := 2026
	for _, command := range commands {
		if (command.condition == GREATER_THAN && acc <= command.comparitor) ||
			(command.condition == LESS_THAN && acc >= command.comparitor) {
			continue
		}

		switch command.mode {
		case MODE_ADD:
			acc += command.value
		case MODE_SUBTRACT:
			acc = command.value - acc
		}
	}
	return acc
}

func part2(commands []Command) int {
	current := []Span{{min: 2026, max: 2026}}
	for i := len(commands) - 1; i >= 0; i-- {
		command := commands[i]
		previous := make([]Span, 0, len(current))
		for _, aC := range current {
			var aP Span
			switch command.mode {
			case MODE_ADD:
				aP.max = aC.max - command.value
				aP.min = aC.min - command.value

			case MODE_SUBTRACT:
				aP.max = command.value - aC.min
				aP.min = command.value - aC.max
			}

			if command.condition == NONE ||
				(command.condition == GREATER_THAN && aP.min > command.comparitor) ||
				(command.condition == LESS_THAN && aP.max < command.comparitor) {
				previous = append(previous, aP)
			} else if command.condition == GREATER_THAN && aP.max > command.comparitor {
				previous = append(previous, Span{min: command.comparitor + 1, max: aP.max})
			} else if command.condition == LESS_THAN && aP.min < command.comparitor {
				previous = append(previous, Span{min: aP.min, max: command.comparitor - 1})
			}

			if (command.condition == GREATER_THAN && aC.max <= command.comparitor) ||
				(command.condition == LESS_THAN && aC.min >= command.comparitor) {
				previous = append(previous, aC)
			} else if command.condition == GREATER_THAN && aC.min <= command.comparitor {
				previous = append(previous, Span{min: aC.min, max: command.comparitor})
			} else if command.condition == LESS_THAN && aC.max >= command.comparitor {
				previous = append(previous, Span{min: command.comparitor, max: aC.max})
			}
		}
		current = merge(previous)
	}

	return sum(current)
}

func merge(spans []Span) []Span {
	slices.SortFunc(spans, func(a Span, b Span) int { return cmp.Compare(a.min, b.min) })
	c := spans[0]
	result := make([]Span, 0, len(spans))
	result = append(result, c)
	for _, span := range spans[1:] {
		if span.min > c.max+1 {
			c = span
			result = append(result, c)
		} else if span.max > c.max {
			result[len(result)-1].max = span.max
		}
	}
	return result
}

func sum(spans []Span) int {
	total := 0
	for _, span := range spans {
		total += span.max - span.min + 1
	}
	return total
}
