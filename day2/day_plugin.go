package day2

import (
	"fmt"
	"strconv"
	"strings"

	"aoc2026/plugin"
)

const id = 2

func init() {
	if err := plugin.Register(id, Run); err != nil {
		panic(fmt.Errorf("failed to register plugin: %w", err))
	}
}

// ---

func Run(part int, input string) (output string, err error) {

	input = strings.TrimSpace(input)

	colors := make(map[rune]int, 6)
	colorLetters := "roygbv"
	for i, r := range colorLetters {
		colors[r] = i
	}

	colorMap := make(map[rune]int, 6)
	for _, r := range input {
		colorMap[r]++
	}

	var distance int
	if part != 2 {
		position := rune(colorLetters[0])
		for i := 0; i < len(input)-1; i++ {
			nextPosition := rune(input[i])
			c1 := colors[position]
			c2 := colors[nextPosition]
			if c2 > c1 {
				distance += c2 - c1
			} else {
				distance += 6 + c2 - c1
			}
			position = nextPosition
		}
	} else {
		colorLetters = "rvbgyo"
		distance = 1
		for _, l := range colorLetters {
			distance += 6*colorMap[l] - 1
		}
	}

	return strconv.Itoa(distance), nil
}
