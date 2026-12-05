// Advent Of Code 2026 - Puzzle 5
// https://adventofcode.com/2026/day/5
// Tom Dalby - https://github.com/thomasjackdalby
// Date: 2026/12/05 08:34

package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

type ButtonType int

const (
	Append ButtonType = iota
	Multiply
	Divide
	Replace
	Octal
	Backspace
)

type Button struct {
	text       string
	buttonType ButtonType
	a          int
	b          int // only used for replace
}

type Result struct {
	value   int
	buttons []Button
}

func main() {
	filePath := os.Args[1]
	buttons := load(filePath)
	fmt.Printf("%s\n", formatButtons(buttons))

	part1 := part1(buttons)
	part2 := part2(buttons)

	fmt.Printf("part 1=%d\n", part1)
	fmt.Printf("part 2=%d\n", part2)
}

func part1(buttons []Button) int {
	results := map[int]Result{
		0: Result{value: 0, buttons: []Button{}},
	}
	find(buttons, []Button{}, 0, 3, results)
	return sumResults(results)
}

func part2(buttons []Button) int {
	results := map[int]Result{
		0: Result{value: 0, buttons: []Button{}},
	}
	find(buttons, []Button{}, 0, -1, results)
	return sumResults(results)
}

func sumResults(results map[int]Result) int {
	values := slices.Collect(maps.Keys(results))
	total := 0
	for _, value := range values {
		total += value
	}
	return total
}

func formatButtons(buttons []Button) string {
	var b strings.Builder
	for _, button := range buttons {
		b.WriteString(button.text)
		b.WriteString(" ")
	}
	return b.String()
}

func load(filePath string) []Button {
	data, _ := os.ReadFile(filePath)
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	content = strings.TrimSuffix(content, "\n")
	parts := strings.Split(content, " ")

	var buttons []Button
	for _, part := range parts {
		buttons = append(buttons, parse(part))
	}
	return buttons
}

func find(buttons []Button, pressed []Button, value int, numberOfPresses int, results map[int]Result) {
	// comment this out for performance
	// fmt.Printf("%sfind %d = %s\n", strings.Repeat("  ", len(pressed)), value, formatButtons(pressed))
	if numberOfPresses == 0 {
		return
	}

	for _, button := range buttons {
		nextValue := apply(button, value)
		nextPressed := append(pressed, button)
		if _, ok := results[nextValue]; ok {
			// we have already found this number. only replace if we've done it better
			if len(nextPressed) > len(results[nextValue].buttons) {
				continue
			}
		}
		results[nextValue] = Result{
			value: nextValue, buttons: nextPressed,
		}
		find(buttons, nextPressed, nextValue, numberOfPresses-1, results)
	}
}

func parseInt(text string) int {
	value, _ := strconv.Atoi(text)
	return value
}

func parse(input string) Button {
	text := strings.TrimPrefix(input, "[")
	text = strings.TrimSuffix(text, "]")

	if text[0] == '*' {
		return Button{text: input, buttonType: Multiply, a: parseInt(strings.TrimPrefix(text, "*"))}
	} else if text[0] == '/' {
		return Button{text: input, buttonType: Divide, a: parseInt(strings.TrimPrefix(text, "/"))}
	} else if text == "oct" {
		return Button{text: input, buttonType: Octal}
	} else if text == "bksp" {
		return Button{text: input, buttonType: Backspace}
	} else {
		parts := strings.Split(text, "->")
		if len(parts) == 2 {
			return Button{text: input, buttonType: Replace, a: parseInt(parts[0]), b: parseInt(parts[1])}
		} else {
			return Button{text: input, buttonType: Append, a: parseInt(text)}
		}
	}
}

func apply(button Button, value int) int {
	var result int
	switch button.buttonType {
	case Append:
		result = value*10 + button.a
	case Multiply:
		result = value * button.a
	case Divide:
		result = value / button.a
	case Backspace:
		text := strconv.Itoa(value)
		result, _ = strconv.Atoi(text[:len(text)-1])
	case Octal:
		result, _ = strconv.Atoi(strconv.FormatInt(int64(value), 8))
	case Replace:
		result, _ = strconv.Atoi(strings.ReplaceAll(strconv.Itoa(value), strconv.Itoa(button.a), strconv.Itoa(button.b)))
	}

	if result > 9999 {
		return value
	}
	return result
}
